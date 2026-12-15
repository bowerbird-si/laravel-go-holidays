package laravelholidays

import (
	"context"
	"fmt"
	"html/template"
	"strings"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// FuncMap returns the html/template helper functions bound to svc.
// [Package.Register] installs these automatically via [laravel.Registrar.ViewFuncs].
//
// Provided helpers:
//   - is_holiday(date, country...) (bool, error)
//   - is_working_day(date, country...) (bool, error)
//   - is_weekend_day(date, country...) (bool, error)
//   - holiday_name(date, country...) (string, error)
//   - holidays_in_year(year, country...) ([]*holidays.Holiday, error)
//   - next_working_day(date, days...) (time.Time, error)
//   - prev_working_day(date, days...) (time.Time, error)
//
// Date arguments accept time.Time, *time.Time, *holidays.Holiday, or an ISO
// "2006-01-02" / RFC 3339 string. Optional country overrides accept any Yasumi
// provider name or ISO 3166-2 code.
func FuncMap(svc *Service) template.FuncMap {
	return template.FuncMap{
		"is_holiday": func(value any, country ...string) (bool, error) {
			d, err := templateDate(value)
			if err != nil {
				return false, err
			}
			p, err := providerForTemplate(svc, d.Year(), country)
			if err != nil {
				return false, err
			}
			return p.IsHoliday(d), nil
		},
		"is_working_day": func(value any, country ...string) (bool, error) {
			d, err := templateDate(value)
			if err != nil {
				return false, err
			}
			p, err := providerForTemplate(svc, d.Year(), country)
			if err != nil {
				return false, err
			}
			return p.IsWorkingDay(d), nil
		},
		"is_weekend_day": func(value any, country ...string) (bool, error) {
			d, err := templateDate(value)
			if err != nil {
				return false, err
			}
			p, err := providerForTemplate(svc, d.Year(), country)
			if err != nil {
				return false, err
			}
			return p.IsWeekendDay(d), nil
		},
		"holiday_name": func(value any, country ...string) (string, error) {
			d, err := templateDate(value)
			if err != nil {
				return "", err
			}
			p, err := providerForTemplate(svc, d.Year(), country)
			if err != nil {
				return "", err
			}
			on := p.On(d).Holidays()
			if len(on) == 0 {
				return "", nil
			}
			return on[0].DisplayName(), nil
		},
		"holidays_in_year": func(year int, country ...string) ([]*holidays.Holiday, error) {
			p, err := providerForTemplate(svc, year, country)
			if err != nil {
				return nil, err
			}
			return p.Holidays(), nil
		},
		"next_working_day": func(value any, days ...int) (time.Time, error) {
			if svc == nil {
				return time.Time{}, fmt.Errorf("laravelholidays: service is nil")
			}
			d, err := templateDate(value)
			if err != nil {
				return time.Time{}, err
			}
			n, err := templateDays(days)
			if err != nil {
				return time.Time{}, err
			}
			return svc.NextWorkingDay(d, n)
		},
		"prev_working_day": func(value any, days ...int) (time.Time, error) {
			if svc == nil {
				return time.Time{}, fmt.Errorf("laravelholidays: service is nil")
			}
			d, err := templateDate(value)
			if err != nil {
				return time.Time{}, err
			}
			n, err := templateDays(days)
			if err != nil {
				return time.Time{}, err
			}
			return svc.PrevWorkingDay(d, n)
		},
	}
}

func (s *Service) viewFuncs(_ context.Context) template.FuncMap {
	return FuncMap(s)
}

func providerForTemplate(svc *Service, year int, country []string) (*holidays.Provider, error) {
	if svc == nil {
		return nil, fmt.Errorf("laravelholidays: service is nil")
	}
	if len(country) > 1 {
		return nil, fmt.Errorf("laravelholidays: template helper accepts at most one country override")
	}
	if len(country) == 1 && strings.TrimSpace(country[0]) != "" {
		return svc.ForCountry(country[0], year)
	}
	return svc.ForYear(year)
}

func templateDate(v any) (time.Time, error) {
	d, empty, ok := coerceDate(v)
	if empty || !ok {
		return time.Time{}, fmt.Errorf("laravelholidays: expected a time.Time, *holidays.Holiday, or YYYY-MM-DD date string")
	}
	return d, nil
}

func templateDays(days []int) (int, error) {
	if len(days) > 1 {
		return 0, fmt.Errorf("laravelholidays: working-day helper accepts at most one day count")
	}
	if len(days) == 0 {
		return 1, nil
	}
	return days[0], nil
}
