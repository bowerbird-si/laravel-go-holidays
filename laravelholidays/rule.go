package laravelholidays

import (
	"context"
	"strings"
	"time"

	"go.laravel.com/validation"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// WorkingDayRule validates that a date field falls on a working day (neither a
// weekend day nor a public holiday) for the configured or overridden holiday
// provider.
//
// Accepts a [time.Time], [*time.Time], or a date string in "2006-01-02" or
// RFC 3339 format. Unparseable strings, out-of-range years, weekends, and
// holidays fail validation cleanly. Like other non-presence rules in Laravel
// for Go, nil or empty values pass unless paired with rule.Required.
type WorkingDayRule struct {
	country string
	message string
}

// WorkingDay returns a [WorkingDayRule] that uses the application's configured
// holiday provider and message.
func WorkingDay() WorkingDayRule {
	return WorkingDayRule{}
}

// Country overrides the holiday provider (name such as "Belgium" or ISO 3166-2
// code such as "BE") for this field. When set, the rule can also be used
// standalone without registering [Package].
func (r WorkingDayRule) Country(countryOrISO string) WorkingDayRule {
	r.country = countryOrISO
	return r
}

// Message overrides the validation failure message template for this field.
// Supports Laravel placeholders such as :attribute.
func (r WorkingDayRule) Message(text string) WorkingDayRule {
	r.message = text
	return r
}

// Validate implements [validation.Rule].
func (r WorkingDayRule) Validate(ctx context.Context, field validation.Field) error {
	if field.Value == nil {
		return nil
	}

	msg := strings.TrimSpace(r.message)
	country := strings.TrimSpace(r.country)

	if svc, ok := tryFrom(ctx); ok {
		if country == "" {
			country = svc.providerName
		}
		if msg == "" {
			msg = svc.config.WorkingDayMessage
		}
	}
	if msg == "" {
		msg = DefaultWorkingDayMessage
	}
	if country == "" {
		country = DefaultCountry
	}

	date, empty, ok := coerceDate(field.Value)
	if empty {
		return nil
	}
	if !ok {
		return field.Fail(msg)
	}

	name, err := resolveProviderName(country)
	if err != nil {
		return field.Fail(msg)
	}
	p, err := holidays.Create(name, date.Year())
	if err != nil {
		return field.Fail(msg)
	}
	if !p.IsWorkingDay(date) {
		return field.Fail(msg)
	}
	return nil
}

func coerceDate(v any) (date time.Time, empty bool, ok bool) {
	switch val := v.(type) {
	case time.Time:
		if val.IsZero() {
			return time.Time{}, true, false
		}
		return val, false, true
	case *time.Time:
		if val == nil || val.IsZero() {
			return time.Time{}, true, false
		}
		return *val, false, true
	case *holidays.Holiday:
		if val == nil {
			return time.Time{}, true, false
		}
		return val.Date(), false, true
	case string:
		s := strings.TrimSpace(val)
		if s == "" {
			return time.Time{}, true, false
		}
		if d, err := time.Parse("2006-01-02", s); err == nil {
			return d, false, true
		}
		if d, err := time.Parse(time.RFC3339, s); err == nil {
			return d, false, true
		}
		return time.Time{}, false, false
	default:
		return time.Time{}, false, false
	}
}
