// Provenance: Holiday and SubstituteHoliday types and locale fallback resolution
// ported from azuyalabs/yasumi 2.13.0
// (commit d2fa2136388e068b9501fb0a55ffcb11293af468), MIT License.
// Upstream files: src/Yasumi/Holiday.php, src/Yasumi/SubstituteHoliday.php.

package holidays

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"time"
)

const (
	// DefaultLocale is the default display and fallback locale ('en_US').
	// PHP equivalent: Yasumi::DEFAULT_LOCALE / Holiday::DEFAULT_LOCALE.
	DefaultLocale = "en_US"

	// LocaleKey is the pseudo-locale representing the holiday key ('_key').
	// PHP equivalent: Holiday::LOCALE_KEY.
	LocaleKey = "_key"

	// YearLowerBound is the minimum supported year (1000).
	// PHP equivalent: Yasumi::YEAR_LOWER_BOUND.
	YearLowerBound = 1000

	// YearUpperBound is the maximum supported year (9999).
	// PHP equivalent: Yasumi::YEAR_UPPER_BOUND.
	YearUpperBound = 9999
)

// Type classifies a holiday.
//
// PHP equivalent: Holiday::TYPE_* constants.
type Type string

const (
	// TypeOfficial is an official (national/federal/regional) public holiday.
	// PHP equivalent: Holiday::TYPE_OFFICIAL.
	TypeOfficial Type = "official"

	// TypeObservance is an observance holiday.
	// PHP equivalent: Holiday::TYPE_OBSERVANCE.
	TypeObservance Type = "observance"

	// TypeSeason is a seasonal holiday.
	// PHP equivalent: Holiday::TYPE_SEASON.
	TypeSeason Type = "season"

	// TypeBank is a bank holiday.
	// PHP equivalent: Holiday::TYPE_BANK.
	TypeBank Type = "bank"

	// TypeOther is any other type of holiday.
	// PHP equivalent: Holiday::TYPE_OTHER.
	TypeOther Type = "other"
)

type holidayConfig struct {
	displayLocale string
	holidayType   Type
}

// HolidayOption configures [NewHoliday] or [NewSubstituteHoliday].
type HolidayOption func(*holidayConfig)

// WithDisplayLocale sets the holiday's display locale (default [DefaultLocale]).
func WithDisplayLocale(locale string) HolidayOption {
	return func(c *holidayConfig) {
		c.displayLocale = locale
	}
}

// WithType sets the holiday's [Type] (default [TypeOfficial]).
func WithType(t Type) HolidayOption {
	return func(c *holidayConfig) {
		c.holidayType = t
	}
}

// Holiday represents a single calendar holiday on a midnight date in its timezone.
//
// PHP equivalent: Yasumi\Holiday.
type Holiday struct {
	key                    string
	translations           map[string]string
	date                   time.Time
	displayLocale          string
	holidayType            Type
	substituted            *Holiday
	substituteTranslations map[string]string
}

// NewHoliday constructs a new [Holiday] normalized to 00:00:00 in date's location.
// Returns [ErrInvalidArgument] if key is blank and [ErrUnknownLocale] if the
// display locale is not valid.
//
// PHP equivalent: new Yasumi\Holiday($key, $translations, $date, $displayLocale, $type).
func NewHoliday(key string, translations map[string]string, date time.Time, opts ...HolidayOption) (*Holiday, error) {
	if key == "" {
		return nil, newError(ErrInvalidArgument, "NewHoliday", "holiday key can not be blank")
	}

	cfg := holidayConfig{
		displayLocale: DefaultLocale,
		holidayType:   TypeOfficial,
	}
	for _, opt := range opts {
		if opt != nil {
			opt(&cfg)
		}
	}

	if !IsValidLocale(cfg.displayLocale) {
		return nil, newError(ErrUnknownLocale, "NewHoliday", "locale %q is not a valid locale", cfg.displayLocale)
	}

	loc := date.Location()
	if loc == nil {
		loc = time.UTC
	}
	normalized := midnightIn(date.Year(), date.Month(), date.Day(), loc)

	tr := make(map[string]string, len(translations))
	maps.Copy(tr, translations)

	return &Holiday{
		key:           key,
		translations:  tr,
		date:          normalized,
		displayLocale: cfg.displayLocale,
		holidayType:   cfg.holidayType,
	}, nil
}

// SubstituteHoliday represents a holiday observed in lieu of another [Holiday].
//
// PHP equivalent: Yasumi\SubstituteHoliday.
type SubstituteHoliday struct {
	*Holiday
}

// NewSubstituteHoliday constructs a [SubstituteHoliday] for substituted on date.
// Its key is "substituteHoliday:" + substituted.Key(). Returns
// [ErrInvalidArgument] if substituted is nil or date falls on the same calendar
// day as substituted.
//
// PHP equivalent: new Yasumi\SubstituteHoliday($substitutedHoliday, $names, $date, $displayLocale, $type).
func NewSubstituteHoliday(substituted *Holiday, names map[string]string, date time.Time, opts ...HolidayOption) (*SubstituteHoliday, error) {
	if substituted == nil {
		return nil, newError(ErrInvalidArgument, "NewSubstituteHoliday", "substituted holiday must not be nil")
	}
	if date.Format("2006-01-02") == substituted.String() {
		return nil, newError(ErrInvalidArgument, "NewSubstituteHoliday", "date must differ from the substituted holiday")
	}

	key := "substituteHoliday:" + substituted.Key()
	base, err := NewHoliday(key, names, date, opts...)
	if err != nil {
		return nil, err
	}
	base.substituted = substituted
	return &SubstituteHoliday{Holiday: base}, nil
}

// AsHoliday returns the underlying [*Holiday] view of this substitute holiday.
func (s *SubstituteHoliday) AsHoliday() *Holiday {
	if s == nil {
		return nil
	}
	return s.Holiday
}

// Key returns the holiday key, such as "newYearsDay" or "substituteHoliday:newYearsDay".
//
// PHP equivalent: Holiday::getKey.
func (h *Holiday) Key() string {
	if h == nil {
		return ""
	}
	return h.key
}

// Type returns the holiday classification ([TypeOfficial], [TypeObservance],
// [TypeSeason], [TypeBank], or [TypeOther]).
//
// PHP equivalent: Holiday::getType.
func (h *Holiday) Type() Type {
	if h == nil {
		return ""
	}
	return h.holidayType
}

// Date returns the holiday's date normalized to midnight in its timezone.
func (h *Holiday) Date() time.Time {
	if h == nil {
		return time.Time{}
	}
	return h.date
}

// String formats the holiday date as "YYYY-MM-DD".
//
// PHP equivalent: Holiday::__toString.
func (h *Holiday) String() string {
	if h == nil {
		return ""
	}
	return h.date.Format("2006-01-02")
}

// DisplayLocale returns the holiday's configured display locale.
func (h *Holiday) DisplayLocale() string {
	if h == nil {
		return ""
	}
	return h.displayLocale
}

// Translations returns a defensive copy of the holiday's translation map.
func (h *Holiday) Translations() map[string]string {
	if h == nil || len(h.translations) == 0 {
		return nil
	}
	cp := make(map[string]string, len(h.translations))
	maps.Copy(cp, h.translations)
	return cp
}

// IsSubstitute reports whether this holiday is a substitute holiday.
func (h *Holiday) IsSubstitute() bool {
	return h != nil && h.substituted != nil
}

// SubstitutedHoliday returns the original holiday when this holiday is a
// substitute holiday, or nil otherwise.
//
// PHP equivalent: SubstituteHoliday::getSubstitutedHoliday.
func (h *Holiday) SubstitutedHoliday() *Holiday {
	if h == nil {
		return nil
	}
	return h.substituted
}

// AsSubstitute returns a [*SubstituteHoliday] wrapper if this holiday is a
// substitute holiday.
func (h *Holiday) AsSubstitute() (*SubstituteHoliday, bool) {
	if !h.IsSubstitute() {
		return nil, false
	}
	return &SubstituteHoliday{Holiday: h}, true
}

// MergeGlobalTranslations merges global translations into this holiday while
// keeping any holiday-specific translations preferred. For substitute holidays,
// it also loads the "substituteHoliday" pattern translations and merges global
// translations into the substituted holiday.
//
// PHP equivalent: Holiday::mergeGlobalTranslations / SubstituteHoliday::mergeGlobalTranslations.
func (h *Holiday) MergeGlobalTranslations(global TranslationsProvider) {
	if h == nil || global == nil {
		return
	}
	if h.substituted != nil {
		h.substituteTranslations = global.Translations("substituteHoliday")
	}

	globalMap := global.Translations(h.key)
	if len(globalMap) > 0 {
		merged := make(map[string]string, len(globalMap)+len(h.translations))
		maps.Copy(merged, globalMap)
		maps.Copy(merged, h.translations)
		h.translations = merged
	}

	if h.substituted != nil {
		h.substituted.MergeGlobalTranslations(global)
	}
}

// Name returns the localized name of the holiday.
//
// When no locales are provided, the search checks the holiday's display locale
// (and its parent locales), then [DefaultLocale] ("en_US"), "en", and finally
// [LocaleKey] ("_key", returning the holiday key).
//
// When explicit locales are provided for a regular holiday, only those locales
// (and their parent locales) are checked; if none match, [ErrMissingTranslation]
// is returned. For a substitute holiday, lookup matches PHP's
// SubstituteHoliday::getName behaviour.
//
// PHP equivalent: Holiday::getName / SubstituteHoliday::getName.
func (h *Holiday) Name(locales ...string) (string, error) {
	if h == nil {
		return "", newError(ErrInvalidArgument, "Name", "holiday is nil")
	}
	if h.substituted != nil {
		return h.substituteName(locales)
	}
	return h.baseName(locales)
}

// DisplayName returns the holiday's localized name using its display locale with
// fallback to [DefaultLocale] and the holiday key. It never fails.
func (h *Holiday) DisplayName() string {
	name, err := h.Name()
	if err != nil {
		return h.Key()
	}
	return name
}

func (h *Holiday) baseName(locales []string) (string, error) {
	expanded := h.expandLocales(locales)
	for _, loc := range expanded {
		if loc == LocaleKey {
			return h.key, nil
		}
		if name, ok := h.translations[loc]; ok {
			return name, nil
		}
	}
	return "", newError(ErrMissingTranslation, "Name", "missing translation for %q in locales %v", h.key, expanded)
}

func (h *Holiday) substituteName(locales []string) (string, error) {
	var lookupLocales []string
	if len(locales) > 0 {
		lookupLocales = make([]string, 0, len(locales)+2)
		lookupLocales = append(lookupLocales, locales...)
		lookupLocales = append(lookupLocales, DefaultLocale, LocaleKey)
	}

	name, err := h.baseName(lookupLocales)
	if err != nil {
		return "", err
	}
	if name != h.key {
		return name, nil
	}

	for _, loc := range h.expandLocales(locales) {
		pattern := h.substituteTranslations[loc]
		if pattern != "" {
			subName, err := h.substituted.Name(lookupLocales...)
			if err != nil {
				return "", err
			}
			return strings.ReplaceAll(pattern, "{0}", subName), nil
		}
	}

	return name, nil
}

// expandLocales matches PHP's Holiday::getLocales(?array $locales).
func (h *Holiday) expandLocales(locales []string) []string {
	var expanded []string
	var source []string

	if len(locales) > 0 {
		source = locales
	} else {
		source = []string{h.displayLocale}
		expanded = []string{LocaleKey, "en", DefaultLocale}
	}

	for i := len(source) - 1; i >= 0; i-- {
		loc := source[i]
		parts := splitNonEmpty(loc, '_')
		if len(parts) == 0 {
			continue
		}
		parent := parts[0]
		for j := 1; j < len(parts); j++ {
			expanded = append(expanded, parent)
			parent += "_" + parts[j]
		}
		expanded = append(expanded, loc)
	}

	slices.Reverse(expanded)
	return expanded
}

func splitNonEmpty(s string, sep byte) []string {
	var out []string
	start := 0
	for i := 0; i <= len(s); i++ {
		if i == len(s) || s[i] == sep {
			if i > start {
				out = append(out, s[start:i])
			}
			start = i + 1
		}
	}
	return out
}

type holidayJSON struct {
	ShortName                     string            `json:"shortName"`
	Translations                  any               `json:"translations"`
	Date                          string            `json:"date"`
	TimezoneType                  int               `json:"timezone_type"`
	Timezone                      string            `json:"timezone"`
	SubstitutedHoliday            *Holiday          `json:"substitutedHoliday,omitempty"`
	SubstituteHolidayTranslations map[string]string `json:"substituteHolidayTranslations,omitempty"`
}

func formatPHPTimezone(d time.Time) (int, string) {
	loc := d.Location()
	if loc == nil {
		return 3, "UTC"
	}
	name := loc.String()
	// Named IANA zones (e.g. "Europe/Brussels", "UTC") use timezone_type 3.
	// Fixed numeric offsets (empty name, "FixedZone", or ±HH:MM) use timezone_type 1.
	if name == "" || isFixedOffsetName(name) {
		_, off := d.Zone()
		sign := "+"
		if off < 0 {
			sign = "-"
			off = -off
		}
		hours := off / 3600
		mins := (off % 3600) / 60
		return 1, fmt.Sprintf("%s%02d:%02d", sign, hours, mins)
	}
	return 3, name
}

func isFixedOffsetName(name string) bool {
	if len(name) < 2 {
		return false
	}
	if name[0] == '+' || name[0] == '-' {
		return true
	}
	return strings.HasPrefix(name, "UTC+") || strings.HasPrefix(name, "UTC-")
}

// MarshalJSON encodes the holiday to JSON using the same field structure as
// PHP's Holiday::jsonSerialize.
//
// PHP equivalent: Holiday::jsonSerialize.
func (h *Holiday) MarshalJSON() ([]byte, error) {
	if h == nil {
		return []byte("null"), nil
	}
	var tr any
	if len(h.translations) == 0 {
		tr = []string{}
	} else {
		tr = h.translations
	}
	tzType, tz := formatPHPTimezone(h.date)
	payload := holidayJSON{
		ShortName:                     h.key,
		Translations:                  tr,
		Date:                          h.date.Format("2006-01-02 15:04:05.000000"),
		TimezoneType:                  tzType,
		Timezone:                      tz,
		SubstitutedHoliday:            h.substituted,
		SubstituteHolidayTranslations: h.substituteTranslations,
	}
	return json.Marshal(payload)
}
