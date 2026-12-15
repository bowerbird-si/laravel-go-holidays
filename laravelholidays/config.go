package laravelholidays

import (
	"fmt"
	"log/slog"
	"strings"

	"go.laravel.com/config"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// DefaultWorkingDayMessage is the default validation message used by [WorkingDay].
const DefaultWorkingDayMessage = "The :attribute field must be a working day."

// DefaultCountry is the default holiday provider (matching Yasumi's
// AbstractProvider::ID = 'US').
const DefaultCountry = "US"

// Config holds the Laravel for Go holidays settings. [New] reads HOLIDAYS_*
// environment variables first, then applies each configure callback in order.
type Config struct {
	// Country is the default holiday provider name (for example "Belgium",
	// "Germany/Bavaria") or ISO 3166-2 code (for example "BE", "DE-BY", "US").
	// Read from HOLIDAYS_COUNTRY (or HOLIDAYS_PROVIDER when HOLIDAYS_COUNTRY is unset).
	// Defaults to "US".
	Country string

	// Locale is the default display locale for localized holiday names
	// (HOLIDAYS_LOCALE, default "en_US").
	Locale string

	// WorkingDayMessage is the default failure message template for
	// [WorkingDay] validation rules (HOLIDAYS_WORKING_DAY_MESSAGE).
	WorkingDayMessage string
}

// DefaultConfig returns a [Config] populated with safe defaults.
func DefaultConfig() Config {
	return Config{
		Country:           DefaultCountry,
		Locale:            holidays.DefaultLocale,
		WorkingDayMessage: DefaultWorkingDayMessage,
	}
}

// Validate checks that Country resolves to a known holiday provider, Locale is
// a valid Yasumi locale, and WorkingDayMessage is non-empty.
func (c Config) Validate() error {
	country := strings.TrimSpace(c.Country)
	if country == "" {
		return &holidays.Error{
			Kind:    holidays.ErrProviderNotFound,
			Op:      "config",
			Message: "default country/provider must not be empty",
		}
	}
	if _, err := resolveProviderName(country); err != nil {
		return fmt.Errorf("country %q: %w", country, err)
	}
	locale := strings.TrimSpace(c.Locale)
	if !holidays.IsValidLocale(locale) {
		return &holidays.Error{
			Kind:    holidays.ErrUnknownLocale,
			Op:      "config",
			Message: fmt.Sprintf("locale %q is not a valid locale", locale),
		}
	}
	if strings.TrimSpace(c.WorkingDayMessage) == "" {
		return &holidays.Error{
			Kind:    holidays.ErrInvalidArgument,
			Op:      "config",
			Message: "working day validation message must not be empty",
		}
	}
	return nil
}

// String formats configuration fields for diagnostics.
func (c Config) String() string {
	return fmt.Sprintf("laravelholidays.Config{Country:%q, Locale:%q}", c.Country, c.Locale)
}

// GoString formats configuration fields for %#v formatting.
func (c Config) GoString() string { return c.String() }

// LogValue formats configuration fields for log/slog.
func (c Config) LogValue() slog.Value { return slog.StringValue(c.String()) }

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	if raw, ok := env.Lookup("HOLIDAYS_COUNTRY"); ok {
		c.Country = strings.TrimSpace(raw)
	} else if raw, ok := env.Lookup("HOLIDAYS_PROVIDER"); ok {
		c.Country = strings.TrimSpace(raw)
	}
	if raw, ok := env.Lookup("HOLIDAYS_LOCALE"); ok {
		c.Locale = strings.TrimSpace(raw)
	}
	if raw, ok := env.Lookup("HOLIDAYS_WORKING_DAY_MESSAGE"); ok {
		c.WorkingDayMessage = strings.TrimSpace(raw)
	}
}

// resolveProviderName accepts either a provider name (e.g. "Belgium",
// "Germany/Bavaria", "Czechia") or an ISO 3166-2 code (e.g. "BE", "DE-BY") and
// returns a canonical provider name recognized by holidays.Create.
func resolveProviderName(countryOrISO string) (string, error) {
	key := strings.TrimSpace(countryOrISO)
	if key == "" {
		return "", &holidays.Error{
			Kind:    holidays.ErrProviderNotFound,
			Op:      "resolveProviderName",
			Message: "provider name or ISO 3166-2 code must not be empty",
		}
	}
	if p, err := holidays.Create(key, 2026); err == nil {
		return p.Name(), nil
	}
	if p, err := holidays.CreateByISO3166_2(key, 2026); err == nil {
		return p.Name(), nil
	}
	return "", &holidays.Error{
		Kind:    holidays.ErrProviderNotFound,
		Op:      "resolveProviderName",
		Message: fmt.Sprintf("unable to find holiday provider %q", key),
	}
}
