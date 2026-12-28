# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

## [0.3.0] - 2026-12-28

Requires `go.laravel.com` v0.7.0 (was v0.4.0), `github.com/bowerbird-si/goblade` v0.10.0 (was v0.8.0), and `github.com/bowerbird-si/laravel-go-format` v0.4.0 (was v0.2.0).

### Changed

- **Breaking:** requires `go.laravel.com` v0.7.0 (was v0.4.0).
- Updated `github.com/bowerbird-si/goblade` to v0.10.0 and `github.com/bowerbird-si/laravel-go-format` to v0.4.0.

### Migration from 0.2

Before, your application's `go.mod` listed:

```go
require (
    github.com/bowerbird-si/laravel-go-money v0.2.0
    go.laravel.com v0.4.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.7.0 github.com/bowerbird-si/laravel-go-money@v0.3.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-money v0.3.0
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
    github.com/bowerbird-si/laravel-go-money v0.1.0
    go.laravel.com v0.3.0
)
```

Update both dependencies:

```sh
go get go.laravel.com@v0.4.0 github.com/bowerbird-si/laravel-go-money@v0.2.0
go mod tidy
```

After, your `go.mod` should list:

```go
require (
    github.com/bowerbird-si/laravel-go-money v0.2.0
    go.laravel.com v0.4.0
)
```

No package API changes are needed.

## [0.1.0] - 2026-12-14

### Added

- Exact arbitrary-precision `Decimal` and immutable `Money` value objects (with opt-in `MutableMoney`) using `math/big.Int` and `math/big.Rat` (never `float64`), supporting explicit PHP rounding modes (`RoundHalfUp`, `RoundHalfDown`, `RoundHalfEven`, `RoundHalfOdd`).
- Built-in immutable `Registry` with all 171 ISO 4217 currencies from `akaunting/laravel-money` v6.1.0 (MIT), plus isolated custom registries via `NewRegistry` / `NewCurrencySpec`.
- Exact cent-preserving `Allocate` and `AllocateDecimal` (skipping zero-weight recipients during remainder distribution).
- Formatting (`Format`, `FormatSimple`, `FormatWithoutZeroes`, `FormatLocale`, `FormatForHumans`) built on `github.com/bowerbird-si/laravel-go-format` with typed `FormatOption` controls.
- `MoneyCast` and `CurrencyCast` implementing `database/sql.Scanner` and `database/sql/driver.Valuer` with strict JSON and decimal validation.
- Optional `laravelmoney` adapter for `go.laravel.com` v0.3.0 (`MONEY_DEFAULTS_CURRENCY`, `MONEY_DEFAULTS_CONVERT`, `APP_LOCALE`, helpers, `CurrencyCodeRule`, `CurrencyRule`, and `html/template` functions).
- Optional `blademoney` adapter for `github.com/bowerbird-si/goblade` v0.8.0 (`@money`, `@currency`, `<x-money>`, `<x-currency>`, and shared `money()` / `currency()` helpers).
- Synced 174 PHP 8.5 conformance fixtures (`level = "full"` across 44 shared abilities), 7 fuzz targets, `design/threat-model.md`, and 10 documentation pages in `docs/`.

