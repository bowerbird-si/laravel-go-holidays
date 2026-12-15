# Laravel adapter

Configure default country and locale settings in a Laravel for Go application, query holidays from request contexts, validate working-day form inputs, and render holiday data in templates.

## Configuration

Import `github.com/bowerbird-si/laravel-go-holidays/laravelholidays` and register `laravelholidays.New(...)` in `laravel.Options.Packages`.

Environment variables are read first, then any configure callbacks run in order:

| Environment variable | Config field | Default | Meaning |
| --- | --- | --- | --- |
| `HOLIDAYS_COUNTRY` (fallback `HOLIDAYS_PROVIDER`) | `Country` | `"US"` | Default Yasumi provider name (`"Belgium"`, `"Germany/Bavaria"`) or ISO 3166-2 code (`"BE"`, `"DE-BY"`) |
| `HOLIDAYS_LOCALE` | `Locale` | `"en_US"` | Default display locale from `holidays.AvailableLocales()` |
| `HOLIDAYS_WORKING_DAY_MESSAGE` | `WorkingDayMessage` | `"The :attribute field must be a working day."` | Failure message template for `WorkingDay()` |

Invalid configuration (unknown country/ISO code, unknown locale, or blank validation message) fails application startup immediately during `Register`.

## Service and context helpers

Once registered, resolve the immutable `*laravelholidays.Service` or call context helpers directly inside handlers:

```go
p, err := laravelholidays.ForYear(r.Context(), 2026)
isHol, err := laravelholidays.IsHoliday(r.Context(), date)
isWork, err := laravelholidays.IsWorkingDay(r.Context(), date)
next, err := laravelholidays.NextWorkingDay(r.Context(), date, 3)
prev, err := laravelholidays.PrevWorkingDay(r.Context(), date, 1)
svc := laravelholidays.From(r.Context())
```

Use `svc.ForCountry("DE-BY", 2026)` when a handler needs a different country or sub-region than the configured default.

## Working-day validation rule

Attach `laravelholidays.WorkingDay()` to any form field containing a `time.Time`, `*time.Time`, or ISO date string (`"2006-01-02"` or RFC 3339):

```go
type deliveryForm struct {
	ShipDate string `json:"ship_date"`
}

func (f *deliveryForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.ShipDate, rule.Required, laravelholidays.WorkingDay()),
	)
}
```

Override the provider or message per field:

```go
laravelholidays.WorkingDay().Country("BE").Message("Choose a Belgian working day for :attribute.")
```

- Weekends, public holidays, unparseable date strings, and out-of-range years (`< 1000` or `> 9999`) fail validation cleanly (HTTP 422 in JSON routes).
- Empty or nil values pass unless paired with `rule.Required`, matching standard Laravel for Go non-presence rules.
- When `.Country(...)` is set, the rule also works standalone in unit tests without registering `Package`.

## Template helpers

`Package.Register` installs seven `html/template` view functions via `app.ViewFuncs`, and `laravelholidays.FuncMap(svc)` exposes the same map for standalone templates:

| Function | Signature | Notes |
| --- | --- | --- |
| `is_holiday` | `(date, country...) (bool, error)` | Optional country name or ISO 3166-2 override |
| `is_working_day` | `(date, country...) (bool, error)` | Checks both holidays and country weekends |
| `is_weekend_day` | `(date, country...) (bool, error)` | Uses country weekend rule from `WeekendData` |
| `holiday_name` | `(date, country...) (string, error)` | Localized name in configured locale, or `""` when not a holiday |
| `holidays_in_year` | `(year, country...) ([]*holidays.Holiday, error)` | Chronological slice of holidays |
| `next_working_day` | `(date, days...) (time.Time, error)` | Defaults to `days = 1` |
| `prev_working_day` | `(date, days...) (time.Time, error)` | Defaults to `days = 1` |

```html
{{if is_holiday "2026-07-21"}}
  Closed for {{holiday_name "2026-07-21"}}. Next working day: {{(next_working_day "2026-07-21").Format "2006-01-02"}}.
{{end}}
```
