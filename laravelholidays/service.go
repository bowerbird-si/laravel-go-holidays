package laravelholidays

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"time"

	laravel "go.laravel.com"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// Package installs the holiday [Service] and template helpers into a Laravel
// for Go application. Its zero value installs the defaults. Register builds
// fresh immutable state per application, so one Package value can be shared
// across parallel tests.
type Package struct {
	configure []func(cfg *Config)
}

// New returns a [*Package]. Each configure callback runs after HOLIDAYS_*
// environment variables have been read:
//
//	laravel.Options{
//		Packages: []laravel.Package{
//			laravelholidays.New(func(cfg *laravelholidays.Config) {
//				cfg.Country = "BE"
//				cfg.Locale = "nl_BE"
//			}),
//		},
//	}
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs the validated holiday [Service] and view template helpers
// into app. Returns an error on invalid configuration, stopping startup.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelholidays: package is nil; construct it with New")
	}

	cfg := DefaultConfig()
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return fmt.Errorf("laravelholidays: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}

	svc, err := NewService(cfg)
	if err != nil {
		return fmt.Errorf("laravelholidays: %w", err)
	}

	app.Services(svc)
	app.ViewFuncs(svc.viewFuncs)
	return nil
}

// Service provides holiday lookups and working-day navigation using a
// configured default country/sub-region provider and display locale.
// Service is immutable and safe for concurrent use.
type Service struct {
	config       Config
	providerName string
}

// NewService validates cfg and constructs a standalone [*Service].
func NewService(cfg Config) (*Service, error) {
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	name, err := resolveProviderName(cfg.Country)
	if err != nil {
		return nil, err
	}
	cfg.Country = strings.TrimSpace(cfg.Country)
	cfg.Locale = strings.TrimSpace(cfg.Locale)
	cfg.WorkingDayMessage = strings.TrimSpace(cfg.WorkingDayMessage)

	return &Service{
		config:       cfg,
		providerName: name,
	}, nil
}

// Config returns a copy of the validated [Config].
func (s *Service) Config() Config {
	return s.config
}

// ForYear constructs a [*holidays.Provider] for the service's default country
// and locale in year.
func (s *Service) ForYear(year int, opts ...holidays.Option) (*holidays.Provider, error) {
	allOpts := make([]holidays.Option, 0, len(opts)+1)
	allOpts = append(allOpts, holidays.WithLocale(s.config.Locale))
	allOpts = append(allOpts, opts...)
	return holidays.Create(s.providerName, year, allOpts...)
}

// ForCountry constructs a [*holidays.Provider] for any provider name or
// ISO 3166-2 code using the service's default locale unless overridden in opts.
func (s *Service) ForCountry(countryOrISO string, year int, opts ...holidays.Option) (*holidays.Provider, error) {
	name, err := resolveProviderName(countryOrISO)
	if err != nil {
		return nil, err
	}
	allOpts := make([]holidays.Option, 0, len(opts)+1)
	allOpts = append(allOpts, holidays.WithLocale(s.config.Locale))
	allOpts = append(allOpts, opts...)
	return holidays.Create(name, year, allOpts...)
}

// IsHoliday reports whether date is a holiday in the configured country.
func (s *Service) IsHoliday(date time.Time) (bool, error) {
	p, err := s.ForYear(date.Year())
	if err != nil {
		return false, err
	}
	return p.IsHoliday(date), nil
}

// IsWeekendDay reports whether date falls on a weekend day in the configured country.
func (s *Service) IsWeekendDay(date time.Time) (bool, error) {
	p, err := s.ForYear(date.Year())
	if err != nil {
		return false, err
	}
	return p.IsWeekendDay(date), nil
}

// IsWorkingDay reports whether date is a working day (neither holiday nor weekend)
// in the configured country.
func (s *Service) IsWorkingDay(date time.Time) (bool, error) {
	p, err := s.ForYear(date.Year())
	if err != nil {
		return false, err
	}
	return p.IsWorkingDay(date), nil
}

// HolidayName returns the localized name of the first holiday occurring on date
// in the configured country, or ("", false, nil) if date is not a holiday.
func (s *Service) HolidayName(date time.Time, locales ...string) (string, bool, error) {
	p, err := s.ForYear(date.Year())
	if err != nil {
		return "", false, err
	}
	on := p.On(date).Holidays()
	if len(on) == 0 {
		return "", false, nil
	}
	if len(locales) == 0 {
		return on[0].DisplayName(), true, nil
	}
	name, err := on[0].Name(locales...)
	if err != nil {
		return "", false, err
	}
	return name, true, nil
}

// NextWorkingDay advances start by workingDays working days in the configured country.
func (s *Service) NextWorkingDay(start time.Time, workingDays int) (time.Time, error) {
	return holidays.NextWorkingDay(s.providerName, start, workingDays, holidays.WithLocale(s.config.Locale))
}

// PrevWorkingDay steps start backward by workingDays working days in the configured country.
func (s *Service) PrevWorkingDay(start time.Time, workingDays int) (time.Time, error) {
	return holidays.PrevWorkingDay(s.providerName, start, workingDays, holidays.WithLocale(s.config.Locale))
}

// From returns the application's registered [*Service].
//
// Like [laravel.ServicesOf], From panics when ctx carries no application that
// registered [Package].
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

func tryFrom(ctx context.Context) (*Service, bool) {
	if ctx == nil {
		return nil, false
	}
	var svc *Service
	var ok bool
	func() {
		defer func() {
			_ = recover()
		}()
		svc = laravel.ServicesOf[*Service](ctx)
		ok = svc != nil
	}()
	return svc, ok
}

// ConfigFrom returns a copy of the application's validated [Config].
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// ForYear constructs a [*holidays.Provider] for year using the application's
// configured default country and locale.
func ForYear(ctx context.Context, year int, opts ...holidays.Option) (*holidays.Provider, error) {
	return From(ctx).ForYear(year, opts...)
}

// IsHoliday reports whether date is a holiday in the application's configured country.
func IsHoliday(ctx context.Context, date time.Time) (bool, error) {
	return From(ctx).IsHoliday(date)
}

// IsWorkingDay reports whether date is a working day in the application's configured country.
func IsWorkingDay(ctx context.Context, date time.Time) (bool, error) {
	return From(ctx).IsWorkingDay(date)
}

// NextWorkingDay advances start by workingDays working days in the application's
// configured country.
func NextWorkingDay(ctx context.Context, start time.Time, workingDays int) (time.Time, error) {
	return From(ctx).NextWorkingDay(start, workingDays)
}

// PrevWorkingDay steps start backward by workingDays working days in the application's
// configured country.
func PrevWorkingDay(ctx context.Context, start time.Time, workingDays int) (time.Time, error) {
	return From(ctx).PrevWorkingDay(start, workingDays)
}
