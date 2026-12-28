# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-holidays v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-holidays@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-holidays v0.3.0
    go.laravel.com v0.7.0
)
```

No package API changes are needed.

## [0.2.0] - 2026-12-17

Requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.4.0 (was v0.3.0).

### Migration from 0.1

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-holidays v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-holidays@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-holidays v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-15

Requires Go 1.27 or newer; the optional `laravelholidays` adapter requires `go.laravel.com` `v0.3.0`.

### Added

- Framework-free Go core port of `azuyalabs/yasumi` 2.13.0 covering all 159 ISO 3166-2 country and sub-region providers plus the `Czechia` alias (160 providers across 51 countries).
- `Holiday`, `SubstituteHoliday`, `Translations`, 97 embedded translation tables across 745 locales, movable-feast and DST helpers, chainable and standalone filters (`Official`, `Bank`, `Observed`, `Seasonal`, `Other`, `Between`, `On`), and working-day navigation (`NextWorkingDay`, `PrevWorkingDay`).
- Full parity suite verified against 268 PHP-generated conformance fixtures (`82/82` abilities covered).
- Laravel for Go adapter (`laravelholidays`) with default country/locale configuration, `Service` and context helpers, `WorkingDay()` validation rule, and seven `html/template` view helpers.
- User documentation in `docs/`, cookbook recipes, PHP migration guide, and troubleshooting reference.
