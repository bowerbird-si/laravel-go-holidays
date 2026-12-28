# laravel-go-holidays

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-holidays/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-holidays/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-holidays) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-holidays/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20268%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`azuyalabs/yasumi`](https://github.com/azuyalabs/yasumi): public holiday calculation, filters, working-day navigation and translations for Laravel for Go.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-holidays
```

```go
package holidays_test

import (
	"fmt"
	"time"

	holidays "github.com/bowerbird-si/laravel-go-holidays"
)

// The quick start: the README shows this example, and CI runs it.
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

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [azuyalabs/yasumi](https://github.com/azuyalabs/yasumi) 2.13.0 (commit `d2fa2136388e`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 82 | 82 | 0 | 0 | 268 | 2026-12-15 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-holidays/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

All 82 upstream `azuyalabs/yasumi` 2.13.0 abilities have `covered` parity against the PHP fixture suite (0 diverged rows). Go idioms differ in shape:

- Errors are returned as values (`error` with `errors.Is` sentinels such as `ErrProviderNotFound` and `ErrInvalidYear`) instead of thrown exceptions.
- `Create` requires an explicit year (`1000..9999`); use `CreateForCurrentYear` for PHP's `$year = null` default.
- Bundled translations are compiled into Go tables (`translations_gen.go`) with zero runtime file I/O.
- The optional `laravelholidays` subpackage adds Laravel for Go configuration, service helpers, the `WorkingDay()` validation rule, and `html/template` view helpers.

See [Migrating from PHP](docs/migrating-from-php.md) for the full call and error mapping.

## Installation and configuration

Install the module:

```sh
go get github.com/bowerbird-si/laravel-go-holidays
```

Use `github.com/bowerbird-si/laravel-go-holidays` directly for the stdlib-only core, or register `github.com/bowerbird-si/laravel-go-holidays/laravelholidays` in `laravel.Options.Packages` for default country/locale config (`HOLIDAYS_COUNTRY`, `HOLIDAYS_LOCALE`), `WorkingDay()` validation, and template helpers. See the [guide](docs/index.md) and [Laravel adapter docs](docs/laravel-adapter.md).

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-holidays` | `go.laravel.com` v0.4.0 | v0.4.0 | v0.4.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
31 tests · 268 PHP fixtures (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-holidays`](https://github.com/bowerbird-si/laravel-rust-holidays): the Rust version of this package.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [azuyalabs/yasumi](https://github.com/azuyalabs/yasumi). Its licence notice is in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
