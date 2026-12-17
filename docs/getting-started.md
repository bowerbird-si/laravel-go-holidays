# Getting started

Install laravel-go-holidays in a Go 1.27 or newer project, calculate Belgian public holidays with the stdlib-only core, and wire the Laravel for Go adapter.

## Prerequisites

- Go 1.27 or newer.
- Optional: Laravel for Go (`go.laravel.com v0.4.0`) if you use the `laravelholidays` adapter package. The root `holidays` package uses only the Go standard library.

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-holidays
```

## Quick start (core package)

Create a provider for a country and year, look up holidays by key, and step to the next working day:

```go
package holidays_test

import (
	"fmt"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

func Example() {
	be, err := holidays.Create("Belgium", 2026, holidays.WithLocale("nl_BE"))
	if err != nil {
		panic(err)
	}
	fmt.Println(be.Count(), be.Holiday("nationalDay").String(), be.Holiday("nationalDay").DisplayName())

	next, err := holidays.NextWorkingDay("Belgium", time.Date(2026, time.July, 20, 0, 0, 0, 0, time.UTC), 1)
	if err != nil {
		panic(err)
	}
	fmt.Println(next.Format("2006-01-02"))
	// Output:
	// 12 2026-07-21 Nationale feestdag
	// 2026-07-22
}
```

## Framework setup (Laravel for Go)

Register `laravelholidays.New` in `laravel.Options.Packages` to bind the default country/sub-region, locale, `WorkingDay()` validation rule, and template helpers:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelholidays.New(func(cfg *laravelholidays.Config) {
			cfg.Country = "BE"
			cfg.Locale = "nl_BE"
		}),
	},
})
```

You can also configure defaults through environment variables (`HOLIDAYS_COUNTRY`, `HOLIDAYS_LOCALE`, `HOLIDAYS_WORKING_DAY_MESSAGE`).

## Next

- Read [Providers and translations](providers-and-translations.md) for ISO 3166-2 lookup, sub-regions, and locale fallback rules.
- Read [Filters and working days](filters-and-working-days.md) for type filters, date ranges, and country-specific weekends.
- Read [Laravel adapter](laravel-adapter.md) for route validation and `html/template` helpers.
