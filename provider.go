// Provenance: factory, provider lifecycle, weekend definitions and working-day
// navigation ported from azuyalabs/yasumi 2.13.0
// (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream files: src/Yasumi/Yasumi.php, src/Yasumi/Provider/AbstractProvider.php.

package holidays

import (
	"iter"
	"maps"
	"slices"
	"strings"
	"sync"
	"time"
)

// WeekendDays lists countries whose weekend deviates from Saturday and Sunday
// (0 = Sunday, 1 = Monday, ..., 6 = Saturday).
//
// PHP equivalent: AbstractProvider::WEEKEND_DATA.
var weekendData = map[string][]time.Weekday{
	// Thursday and Friday
	"AF": {time.Thursday, time.Friday},

	// Friday and Saturday
	"AE": {time.Friday, time.Saturday},
	"BH": {time.Friday, time.Saturday},
	"DZ": {time.Friday, time.Saturday},
	"EG": {time.Friday, time.Saturday},
	"IL": {time.Friday, time.Saturday},
	"IQ": {time.Friday, time.Saturday},
	"JO": {time.Friday, time.Saturday},
	"KW": {time.Friday, time.Saturday},
	"LY": {time.Friday, time.Saturday},
	"MA": {time.Friday, time.Saturday},
	"OM": {time.Friday, time.Saturday},
	"QA": {time.Friday, time.Saturday},
	"SA": {time.Friday, time.Saturday},
	"SD": {time.Friday, time.Saturday},
	"SY": {time.Friday, time.Saturday},
	"TN": {time.Friday, time.Saturday},
	"YE": {time.Friday, time.Saturday},

	// Friday
	"IR": {time.Friday},

	// Sunday
	"IN": {time.Sunday},
}

var defaultWeekend = []time.Weekday{time.Sunday, time.Saturday}

// ProviderInitializer populates holidays on a [Provider] for its configured
// year, timezone, and locale.
type ProviderInitializer func(p *Provider) error

// ProviderDefinition registers a holiday provider with the factory.
type ProviderDefinition struct {
	// ID is the ISO 3166-2 code for this provider (e.g., "BE", "US", "DE-BY").
	ID string
	// Name is the canonical provider name (e.g., "Belgium", "Germany/Bavaria").
	Name string
	// Timezone is the provider's IANA timezone (e.g., "Europe/Brussels").
	Timezone string
	// Sources are reference URLs for the provider's holiday rules.
	Sources []string
	// Init computes and adds the provider's holidays for p.Year().
	Init ProviderInitializer
	// AddHook optionally overrides AddHoliday behaviour (used by providers like
	// SouthKorea and Ukraine that attach custom substitute logic on add).
	AddHook func(p *Provider, h *Holiday) error
}

var (
	registryMu      sync.RWMutex
	builtinRegistry = map[string]*ProviderDefinition{}
	customRegistry  = map[string]*ProviderDefinition{}
	providerAliases = map[string]string{
		"Czechia": "CzechRepublic",
	}
)

func registerBuiltin(def *ProviderDefinition) {
	builtinRegistry[def.Name] = def
}

// RegisterProvider registers a custom holiday provider by name (and optionally
// ISO 3166-2 ID when def.ID is non-empty) so it can be constructed with [Create]
// and [CreateByISO3166_2].
//
// PHP equivalent: passing a custom ProviderInterface class name to Yasumi::create.
func RegisterProvider(def ProviderDefinition) error {
	if def.Name == "" {
		return newError(ErrInvalidArgument, "RegisterProvider", "provider name must not be blank")
	}
	if def.Init == nil {
		return newError(ErrInvalidArgument, "RegisterProvider", "provider Init function must not be nil")
	}
	cp := def
	cp.Sources = slices.Clone(def.Sources)

	registryMu.Lock()
	defer registryMu.Unlock()
	customRegistry[cp.Name] = &cp
	return nil
}

// UnregisterProvider removes a previously registered custom provider. Built-in
// providers cannot be removed.
func UnregisterProvider(name string) {
	registryMu.Lock()
	defer registryMu.Unlock()
	delete(customRegistry, name)
}

func lookupDefinition(name string) (*ProviderDefinition, bool) {
	normalized := normalizeProviderName(name)
	if normalized == "" || normalized == "AbstractProvider" ||
		normalized == "CommonHolidays" || normalized == "ChristianHolidays" ||
		normalized == "DateTimeZoneFactory" {
		return nil, false
	}

	registryMu.RLock()
	defer registryMu.RUnlock()

	if def, ok := customRegistry[normalized]; ok {
		return def, true
	}
	if def, ok := builtinRegistry[normalized]; ok {
		return def, true
	}
	if target, ok := providerAliases[normalized]; ok {
		if def, ok := builtinRegistry[target]; ok {
			return def, true
		}
	}
	return nil, false
}

func normalizeProviderName(name string) string {
	s := strings.TrimSpace(name)
	s = strings.ReplaceAll(s, "\\", "/")
	s = strings.TrimPrefix(s, "/")
	s = strings.TrimPrefix(s, "Yasumi/Provider/")
	return s
}

type createConfig struct {
	locale             string
	globalTranslations TranslationsProvider
}

// Option configures [Create], [CreateByISO3166_2], and working-day helpers.
type Option func(*createConfig)

// WithLocale sets the display locale for the created [Provider] (default [DefaultLocale]).
func WithLocale(locale string) Option {
	return func(c *createConfig) {
		c.locale = locale
	}
}

// WithTranslations overrides the global translations store used by the provider.
func WithTranslations(t TranslationsProvider) Option {
	return func(c *createConfig) {
		c.globalTranslations = t
	}
}

// WeekendData returns a copy of the non-standard country weekend definitions
// (ISO 3166-1 alpha-2 code to slice of weekend weekdays, where 0 = Sunday ..
// 6 = Saturday). Countries not in this map use Saturday and Sunday.
//
// PHP equivalent: AbstractProvider::WEEKEND_DATA.
func WeekendData() map[string][]time.Weekday {
	out := make(map[string][]time.Weekday, len(weekendData))
	for k, v := range weekendData {
		out[k] = slices.Clone(v)
	}
	return out
}

// ResolveProviderName resolves a provider name (such as "Belgium",
// "Germany/Bavaria", "Germany\\Bavaria", "Czechia") or ISO 3166-2 code (such as
// "BE", "DE-BY", "US-NYSE") to its canonical provider name without instantiating
// a calendar.
func ResolveProviderName(nameOrISO string) (string, bool) {
	if def, ok := lookupDefinition(nameOrISO); ok {
		return def.Name, true
	}
	code := strings.TrimSpace(nameOrISO)
	if name, ok := isoProviderMap[code]; ok {
		if def, ok := lookupDefinition(name); ok {
			return def.Name, true
		}
	}
	registryMu.RLock()
	defer registryMu.RUnlock()
	for _, def := range customRegistry {
		if def.ID != "" && def.ID == code {
			return def.Name, true
		}
	}
	return "", false
}

// Providers returns a map of ISO 3166-2 region codes to provider names.
//
// PHP equivalent: Yasumi::getProviders.
func Providers() map[string]string {
	out := make(map[string]string, len(isoProviderMap))
	maps.Copy(out, isoProviderMap)
	return out
}

// Create instantiates a holiday [Provider] by name (e.g., "Belgium",
// "Germany/Bavaria", "USA/NYSE") for the given year.
//
// Year must fall within [[YearLowerBound], [YearUpperBound]] (1000..9999);
// otherwise [ErrInvalidYear] is returned. Unknown providers return
// [ErrProviderNotFound], and invalid locales return [ErrUnknownLocale].
//
// PHP equivalent: Yasumi::create($class, $year, $locale).
func Create(name string, year int, opts ...Option) (*Provider, error) {
	def, ok := lookupDefinition(name)
	if !ok {
		return nil, newError(ErrProviderNotFound, "Create", "unable to find holiday provider %q", name)
	}

	if year < YearLowerBound || year > YearUpperBound {
		return nil, newError(ErrInvalidYear, "Create", "year needs to be between %d and %d (%d given)", YearLowerBound, YearUpperBound, year)
	}

	cfg := createConfig{
		locale:             DefaultLocale,
		globalTranslations: GlobalTranslations(),
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if !IsValidLocale(cfg.locale) {
		return nil, newError(ErrUnknownLocale, "Create", "locale %q is not a valid locale", cfg.locale)
	}

	p := &Provider{
		id:                 def.ID,
		name:               def.Name,
		year:               year,
		timezone:           def.Timezone,
		locale:             cfg.locale,
		sources:            slices.Clone(def.Sources),
		globalTranslations: cfg.globalTranslations,
		addHook:            def.AddHook,
		holidaysByKey:      make(map[string]*Holiday),
	}

	if err := def.Init(p); err != nil {
		return nil, err
	}
	return p, nil
}

// CreateForCurrentYear instantiates a [Provider] for the current calendar year.
//
// PHP equivalent: Yasumi::create($class, null, $locale).
func CreateForCurrentYear(name string, opts ...Option) (*Provider, error) {
	return Create(name, time.Now().Year(), opts...)
}

// CreateByISO3166_2 instantiates a [Provider] by its ISO 3166-2 code
// (e.g., "BE", "DE-BY", "US-NYSE") for the given year.
//
// PHP equivalent: Yasumi::createByISO3166_2($isoCode, $year, $locale).
func CreateByISO3166_2(isoCode string, year int, opts ...Option) (*Provider, error) {
	if name, ok := isoProviderMap[isoCode]; ok {
		return Create(name, year, opts...)
	}

	registryMu.RLock()
	var customName string
	for _, def := range customRegistry {
		if def.ID == isoCode {
			customName = def.Name
			break
		}
	}
	registryMu.RUnlock()
	if customName != "" {
		return Create(customName, year, opts...)
	}

	return nil, newError(ErrProviderNotFound, "CreateByISO3166_2", "unable to find holiday provider by ISO3166-2 %q", isoCode)
}

// CreateByISO3166_2ForCurrentYear instantiates a [Provider] by its ISO 3166-2
// code for the current calendar year.
//
// PHP equivalent: Yasumi::createByISO3166_2($isoCode, null, $locale).
func CreateByISO3166_2ForCurrentYear(isoCode string, opts ...Option) (*Provider, error) {
	return CreateByISO3166_2(isoCode, time.Now().Year(), opts...)
}

// NextWorkingDay advances startDate by workingDays working days according to
// provider, skipping holidays and country-specific weekends across year
// boundaries. When workingDays <= 0, startDate is returned unchanged.
//
// PHP equivalent: Yasumi::nextWorkingDay($class, $startDate, $workingDays).
func NextWorkingDay(provider string, startDate time.Time, workingDays int, opts ...Option) (time.Time, error) {
	return stepWorkingDays(provider, startDate, workingDays, 1, opts...)
}

// PrevWorkingDay steps startDate backward by workingDays working days according
// to provider, skipping holidays and country-specific weekends across year
// boundaries. When workingDays <= 0, startDate is returned unchanged.
//
// PHP equivalent: Yasumi::prevWorkingDay($class, $startDate, $workingDays).
func PrevWorkingDay(provider string, startDate time.Time, workingDays int, opts ...Option) (time.Time, error) {
	return stepWorkingDays(provider, startDate, workingDays, -1, opts...)
}

func stepWorkingDays(provider string, startDate time.Time, workingDays int, step int, opts ...Option) (time.Time, error) {
	date := startDate
	var p *Provider
	remaining := workingDays

	for remaining > 0 {
		prev := date
		delta := step
		for {
			next := wallTimeIn(
				prev.Year(), prev.Month(), prev.Day()+delta,
				prev.Hour(), prev.Minute(), prev.Second(), prev.Nanosecond(),
				prev.Location(),
			)
			// Guard against skipped calendar days (such as Pacific/Apia 2011-12-30
			// when stepping backward from 2011-12-31) where forward-normalizing
			// the skipped day would otherwise return prev and loop forever.
			if (step > 0 && next.After(prev)) || (step < 0 && next.Before(prev)) {
				date = next
				break
			}
			delta += step
		}
		if p == nil || p.Year() != date.Year() {
			var err error
			p, err = Create(provider, date.Year(), opts...)
			if err != nil {
				return time.Time{}, err
			}
		}
		if p.IsWorkingDay(date) {
			remaining--
		}
	}
	return date, nil
}

// Provider holds the holidays of a country or sub-region for a single year.
// Read methods are safe for concurrent use by multiple goroutines.
//
// PHP equivalent: Yasumi\Provider\AbstractProvider / Yasumi\ProviderInterface.
type Provider struct {
	id                 string
	name               string
	year               int
	timezone           string
	locale             string
	sources            []string
	globalTranslations TranslationsProvider
	addHook            func(p *Provider, h *Holiday) error

	mu            sync.RWMutex
	holidaysByKey map[string]*Holiday
	holidayOrder  []*Holiday
	holidayCount  int
}

// ID returns the provider's ISO 3166-2 identifier (for example "BE" or "US-NYSE").
func (p *Provider) ID() string { return p.id }

// Name returns the canonical provider name (for example "Belgium").
func (p *Provider) Name() string { return p.name }

// Year returns the calendar year for this holiday provider.
//
// PHP equivalent: ProviderInterface::getYear.
func (p *Provider) Year() int { return p.year }

// Timezone returns the provider's IANA timezone name.
func (p *Provider) Timezone() string { return p.timezone }

// Locale returns the provider's display locale.
func (p *Provider) Locale() string { return p.locale }

// Sources returns a copy of the reference URLs for this provider.
//
// PHP equivalent: ProviderInterface::getSources.
func (p *Provider) Sources() []string { return slices.Clone(p.sources) }

// AddHoliday adds holiday to the provider, merging global translations and
// replacing any existing holiday with the same key.
//
// PHP equivalent: ProviderInterface::addHoliday.
func (p *Provider) AddHoliday(holiday *Holiday) {
	if p == nil || holiday == nil {
		return
	}
	if p.addHook != nil {
		_ = p.addHook(p, holiday)
		return
	}
	p.addHolidayRaw(holiday)
}

func (p *Provider) addHolidayRaw(holiday *Holiday) {
	if p.globalTranslations != nil {
		holiday.MergeGlobalTranslations(p.globalTranslations)
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	key := holiday.Key()
	if _, exists := p.holidaysByKey[key]; exists {
		for i, existing := range p.holidayOrder {
			if existing.Key() == key {
				p.holidayOrder[i] = holiday
				break
			}
		}
	} else {
		p.holidayOrder = append(p.holidayOrder, holiday)
	}
	p.holidaysByKey[key] = holiday
	slices.SortStableFunc(p.holidayOrder, func(a, b *Holiday) int {
		return a.Date().Compare(b.Date())
	})
	p.holidayCount = countUniqueHolidays(p.holidayOrder)
}

// AddSubstituteHoliday adds a [*SubstituteHoliday] to the provider.
func (p *Provider) AddSubstituteHoliday(sub *SubstituteHoliday) {
	if sub == nil {
		return
	}
	p.AddHoliday(sub.AsHoliday())
}

// RemoveHoliday removes the holiday with the given key. Returns
// [ErrInvalidArgument] when key is blank.
//
// PHP equivalent: ProviderInterface::removeHoliday.
func (p *Provider) RemoveHoliday(key string) error {
	if key == "" {
		return newError(ErrInvalidArgument, "RemoveHoliday", "holiday key can not be blank")
	}
	p.mu.Lock()
	defer p.mu.Unlock()

	if _, exists := p.holidaysByKey[key]; exists {
		delete(p.holidaysByKey, key)
		for i, h := range p.holidayOrder {
			if h.Key() == key {
				p.holidayOrder = slices.Delete(p.holidayOrder, i, i+1)
				break
			}
		}
		p.holidayCount = countUniqueHolidays(p.holidayOrder)
	}
	return nil
}

// Holidays returns all holidays defined by this provider in chronological order.
//
// PHP equivalent: ProviderInterface::getHolidays.
func (p *Provider) Holidays() []*Holiday {
	if p == nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return slices.Clone(p.holidayOrder)
}

// Holiday returns the holiday with the given key, or nil if absent.
//
// PHP equivalent: ProviderInterface::getHoliday.
func (p *Provider) Holiday(key string) *Holiday {
	if p == nil || key == "" {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.holidaysByKey[key]
}

// HolidayNames returns the holiday keys in chronological order.
//
// PHP equivalent: ProviderInterface::getHolidayNames.
func (p *Provider) HolidayNames() []string {
	if p == nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make([]string, len(p.holidayOrder))
	for i, h := range p.holidayOrder {
		out[i] = h.Key()
	}
	return out
}

// HolidayDates returns a map of holiday key to "YYYY-MM-DD" date string.
//
// PHP equivalent: ProviderInterface::getHolidayDates.
func (p *Provider) HolidayDates() map[string]string {
	if p == nil {
		return nil
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	out := make(map[string]string, len(p.holidayOrder))
	for _, h := range p.holidayOrder {
		out[h.Key()] = h.String()
	}
	return out
}

// Count returns the number of unique holidays in this provider. A holiday and
// its substitute are counted once.
//
// PHP equivalent: AbstractProvider::count.
func (p *Provider) Count() int {
	if p == nil {
		return 0
	}
	p.mu.RLock()
	defer p.mu.RUnlock()
	return p.holidayCount
}

// All returns an iterator over (key, holiday) pairs in chronological order.
//
// PHP equivalent: ProviderInterface::getIterator.
func (p *Provider) All() iter.Seq2[string, *Holiday] {
	return func(yield func(string, *Holiday) bool) {
		if p == nil {
			return
		}
		snapshot := p.Holidays()
		for _, h := range snapshot {
			if !yield(h.Key(), h) {
				return
			}
		}
	}
}

// IsHoliday reports whether the calendar date of date matches any holiday in
// this provider.
//
// PHP equivalent: ProviderInterface::isHoliday.
func (p *Provider) IsHoliday(date time.Time) bool {
	if p == nil {
		return false
	}
	target := date.Format("2006-01-02")
	p.mu.RLock()
	defer p.mu.RUnlock()
	for _, h := range p.holidayOrder {
		if h.String() == target {
			return true
		}
	}
	return false
}

// IsWeekendDay reports whether date falls on a weekend day according to this
// provider's country weekend rules (defaulting to Saturday and Sunday).
//
// PHP equivalent: ProviderInterface::isWeekendDay.
func (p *Provider) IsWeekendDay(date time.Time) bool {
	if p == nil {
		return false
	}
	days := defaultWeekend
	if custom, ok := weekendData[p.id]; ok {
		days = custom
	}
	return slices.Contains(days, date.Weekday())
}

// IsWorkingDay reports whether date is neither a holiday nor a weekend day.
//
// PHP equivalent: ProviderInterface::isWorkingDay.
func (p *Provider) IsWorkingDay(date time.Time) bool {
	if p == nil {
		return false
	}
	if p.IsHoliday(date) {
		return false
	}
	return !p.IsWeekendDay(date)
}

func (p *Provider) holidayOrFail(op, key string) (*Holiday, error) {
	if key == "" {
		return nil, newError(ErrInvalidArgument, op, "holiday key can not be blank")
	}
	h := p.Holiday(key)
	if h == nil {
		return nil, newError(ErrHolidayNotFound, op, "holiday %q is not defined for the year %d", key, p.year)
	}
	return h, nil
}

// WhenIs returns the "YYYY-MM-DD" date string of the holiday with key.
// Returns [ErrInvalidArgument] for a blank key and [ErrHolidayNotFound] if key
// is not defined for this provider and year.
//
// PHP equivalent: ProviderInterface::whenIs.
func (p *Provider) WhenIs(key string) (string, error) {
	h, err := p.holidayOrFail("WhenIs", key)
	if err != nil {
		return "", err
	}
	return h.String(), nil
}

// WhatWeekDayIs returns the weekday index (0 = Sunday .. 6 = Saturday) of the
// holiday with key.
//
// PHP equivalent: ProviderInterface::whatWeekDayIs.
func (p *Provider) WhatWeekDayIs(key string) (int, error) {
	h, err := p.holidayOrFail("WhatWeekDayIs", key)
	if err != nil {
		return 0, err
	}
	return int(h.Date().Weekday()), nil
}

// Next returns the holiday with key in the following year (Year()+1), or nil if
// the holiday does not occur in that year.
//
// PHP equivalent: ProviderInterface::next.
func (p *Provider) Next(key string) (*Holiday, error) {
	return p.anotherTime("Next", p.year+1, key)
}

// Previous returns the holiday with key in the preceding year (Year()-1), or
// nil if the holiday does not occur in that year.
//
// PHP equivalent: ProviderInterface::previous.
func (p *Provider) Previous(key string) (*Holiday, error) {
	return p.anotherTime("Previous", p.year-1, key)
}

func (p *Provider) anotherTime(op string, year int, key string) (*Holiday, error) {
	if key == "" {
		return nil, newError(ErrInvalidArgument, op, "holiday key can not be blank")
	}
	other, err := Create(p.name, year, WithLocale(p.locale), WithTranslations(p.globalTranslations))
	if err != nil {
		return nil, err
	}
	return other.Holiday(key), nil
}

// Between returns holidays between startDate and endDate. Returns
// [ErrInvalidArgument] if startDate is after endDate. Boundaries are inclusive
// by default; pass false to exclude startDate and endDate.
//
// PHP equivalent: ProviderInterface::between.
func (p *Provider) Between(startDate, endDate time.Time, equals ...bool) (*HolidayList, error) {
	if startDate.After(endDate) {
		return nil, newError(ErrInvalidArgument, "Between", "start date must be a date before the end date")
	}
	return NewHolidayList(p.Holidays()).Between(startDate, endDate, equals...), nil
}

// On returns all holidays occurring on date.
//
// PHP equivalent: ProviderInterface::on.
func (p *Provider) On(date time.Time) *HolidayList {
	return NewHolidayList(p.Holidays()).On(date)
}

// Official returns all official holidays in this provider.
//
// PHP equivalent: new OfficialHolidaysFilter($provider->getIterator()).
func (p *Provider) Official() *HolidayList {
	return NewHolidayList(p.Holidays()).Official()
}

// Bank returns all bank holidays in this provider.
//
// PHP equivalent: new BankHolidaysFilter($provider->getIterator()).
func (p *Provider) Bank() *HolidayList {
	return NewHolidayList(p.Holidays()).Bank()
}

// Observed returns all observance holidays in this provider.
//
// PHP equivalent: new ObservedHolidaysFilter($provider->getIterator()).
func (p *Provider) Observed() *HolidayList {
	return NewHolidayList(p.Holidays()).Observed()
}

// Seasonal returns all seasonal holidays in this provider.
//
// PHP equivalent: new SeasonalHolidaysFilter($provider->getIterator()).
func (p *Provider) Seasonal() *HolidayList {
	return NewHolidayList(p.Holidays()).Seasonal()
}

// Other returns all other holidays in this provider.
//
// PHP equivalent: new OtherHolidaysFilter($provider->getIterator()).
func (p *Provider) Other() *HolidayList {
	return NewHolidayList(p.Holidays()).Other()
}

// Internal helpers for provider implementations.

func (p *Provider) add(h *Holiday, err error) error {
	if err != nil {
		return err
	}
	if h != nil {
		p.AddHoliday(h)
	}
	return nil
}

func (p *Provider) addFixed(key string, tr map[string]string, month time.Month, day int, t ...Type) error {
	d, err := dateIn(p.year, month, day, p.timezone)
	if err != nil {
		return err
	}
	h, err := NewHoliday(key, tr, d, WithDisplayLocale(p.locale), WithType(firstType(t, TypeOfficial)))
	if err != nil {
		return err
	}
	p.AddHoliday(h)
	return nil
}

func (p *Provider) addDate(key string, tr map[string]string, d time.Time, t ...Type) error {
	h, err := NewHoliday(key, tr, d, WithDisplayLocale(p.locale), WithType(firstType(t, TypeOfficial)))
	if err != nil {
		return err
	}
	p.AddHoliday(h)
	return nil
}

func (p *Provider) addSub(orig *Holiday, tr map[string]string, d time.Time, t ...Type) error {
	sub, err := NewSubstituteHoliday(orig, tr, d, WithDisplayLocale(p.locale), WithType(firstType(t, TypeOfficial)))
	if err != nil {
		return err
	}
	p.AddSubstituteHoliday(sub)
	return nil
}

func (p *Provider) addCommonAndChristian(fns ...func(int, string, string, ...Type) (*Holiday, error)) error {
	for _, fn := range fns {
		h, err := fn(p.year, p.timezone, p.locale)
		if err != nil {
			return err
		}
		p.AddHoliday(h)
	}
	return nil
}
