# Changelog

All notable changes to this package. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/), and versions follow the package standards'
versioning rules: while the version is `0.x`, a minor release may break, a patch never does.

## [Unreleased]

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

