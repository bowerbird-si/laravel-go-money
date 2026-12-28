# laravel-go-money

<!-- kit:badges -->
[![CI](https://img.shields.io/github/actions/workflow/status/bowerbird-si/laravel-go-money/ci.yml?branch=main&style=flat&logo=githubactions&logoColor=white&label=CI)](https://github.com/bowerbird-si/laravel-go-money/actions/workflows/ci.yml) [![status: alpha](https://img.shields.io/badge/status-alpha-orange?style=flat)](#status-and-licence) [![Go reference](https://img.shields.io/badge/pkg.go.dev-reference-blue?style=flat&logo=go)](https://pkg.go.dev/github.com/bowerbird-si/laravel-go-money) [![docs](https://img.shields.io/badge/docs-guide-blue?style=flat&logo=readthedocs)](https://oss.bowerbird.si/go-money/) [![PHP parity: full](https://img.shields.io/badge/parity-full%20%C2%B7%20174%20fixtures-brightgreen?style=flat&logo=php)](#php-parity) [![Go 1.27](https://img.shields.io/badge/Go-1.27-blue?style=flat&logo=go)](#compatibility) [![Licence: MIT](https://img.shields.io/badge/licence-MIT-blue?style=flat)](LICENSE) [![Discord](https://img.shields.io/badge/community-Discord-5865F2?style=flat&logo=discord)](https://bowerbird.si/community)
<!-- /kit:badges -->

Go port of [`akaunting/laravel-money`](https://github.com/akaunting/laravel-money): money value objects, ISO 4217 currencies, exact arithmetic, allocation, formatting, and view helpers. Community package, not affiliated with Laravel.

It aims to produce the same output as the PHP package on Laravel for Go, and is tested against fixtures
that PHP itself generates.

## Quick start

```sh
go get github.com/bowerbird-si/laravel-go-money
```

```go
package money_test

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-money"
)

func Example() {
	usd := money.MustCurrency("USD")

	price, err := money.New(500, usd)
	if err != nil {
		panic(err)
	}
	parts, err := price.Allocate([]int64{1, 1, 1})
	if err != nil {
		panic(err)
	}

	fmt.Println(price.Format())
	fmt.Println(parts[0].Format(), parts[1].Format(), parts[2].Format())
	// Output:
	// $5.00
	// $1.67 $1.67 $1.66
}
```

The same code is in [`example_test.go`](example_test.go); CI compiles it, and runs it when it has an `// Output:` line.

## PHP parity

<!-- kit:parity -->
Follows [akaunting/laravel-money](https://github.com/akaunting/laravel-money) 6.1.0 (commit `2e8a0c025efb`).

| Parity level | Abilities | Covered | Diverged | Planned | PHP fixtures | Last verified |
| --- | --- | --- | --- | --- | --- | --- |
| full | 44 | 40 | 4 | 0 | 174 | 2026-12-14 |

Every ability is listed in [`parity.toml`](https://github.com/bowerbird-si/laravel-go-money/blob/main/parity.toml), with the tests that cover it or the reason it differs.
<!-- /kit:parity -->

## Differences from PHP

- **Exact decimal arithmetic instead of `float64`:** amounts, rates, rounding, and allocation use `Decimal` (`math/big.Int` and integer scale) and exact rationals so IEEE-754 float drift never occurs.
- **No global mutable currency or locale state:** custom currencies live in immutable `*money.Registry` values and per-application `laravelmoney.Package` services; locale is passed explicitly or resolved from `context.Context`.
- **Static typing replaces PHP `Macroable` and magic `__callStatic`:** use `money.NewCurrency("USD")` / `money.FromCode(500, "USD", false)` and ordinary Go functions or wrapper types instead of runtime macros (`currency.macroable`, `money.macroable`).
- **Typed Go configuration and rules instead of PHP container strings:** `laravelmoney.New(...)` reads `MONEY_DEFAULTS_*` environment variables and Go callbacks instead of publishing a PHP `config/money.php` file (`provider.publish_config`), and provides typed validation rules and the optional `blademoney` package rather than string validator names or a `money::` view namespace.
- **Compact formatting uses powers of 1,000:** `FormatForHumans` builds on `laravel-go-format` `K/M/B/T/Q` abbreviations rather than ICU compact-short decimal tables, differing from PHP in East Asian myriad locales such as `zh_CN` and `ja_JP` (`money.format_for_humans`).
- **Allocation skips zero-weight recipients:** remainder minor units are distributed only to non-zero weights so a zero-weight recipient never receives cents.
- **Typed `FormatOption` instead of raw `NumberFormatter` callbacks:** configure `FormatLocale` and `FormatForHumans` with `WithMaxFractionDigits`, `WithMinFractionDigits`, `WithDecimalSeparator`, `WithGroupingSeparator`, `WithFormatRoundingMode`, and `WithICU`.
- **HTML escaping in Blade directives and components:** `blademoney` always HTML-escapes rendered output in `@money`, `@currency`, `<x-money>`, and `<x-currency>`; shared `money()` and `currency()` helpers rely on standard `{{ ... }}` escaping.
- **Bounded input parsing and strict cast decoding:** numeric strings, decimal precision, locale tags, custom separators, cast payloads, and allocation ratio slices enforce upper bounds and fail closed with `ErrLimitExceeded`; `DecodeMoneyCast` uses the strict `Decimal` grammar for quoted amounts.

## Installation and configuration

- Core package (framework-free): `import "github.com/bowerbird-si/laravel-go-money"`
- Laravel for Go adapter (`MONEY_DEFAULTS_CURRENCY`, `MONEY_DEFAULTS_CONVERT`, `APP_LOCALE`, validation rules, helpers): `import "github.com/bowerbird-si/laravel-go-money/laravelmoney"`
- Optional Goblade adapter (`@money`, `@currency`, `<x-money>`, `<x-currency>`, view helpers): `import "github.com/bowerbird-si/laravel-go-money/blademoney"`

See the [guide](https://github.com/bowerbird-si/laravel-go-money/blob/main/docs/index.md) for setup, recipes, and migration notes.

## Compatibility

<!-- kit:compatibility -->
| Module | Framework | Lowest supported | Latest tested | Go |
| --- | --- | --- | --- | --- |
| `github.com/bowerbird-si/laravel-go-money` | `go.laravel.com` v0.7.0 | v0.7.0 | v0.7.0 | 1.27 |
<!-- /kit:compatibility -->

<!-- kit:counts -->
33 tests · 174 PHP fixtures · 7 fuzz targets (counted by `kit readme`)
<!-- /kit:counts -->

<!-- kit:related -->
## Related packages

- [`laravel-rust-money`](https://github.com/bowerbird-si/laravel-rust-money): the Rust version of this package.
- [`laravel-go-format`](https://github.com/bowerbird-si/laravel-go-format) ([docs](https://oss.bowerbird.si/go-format/)): locale and number formatting primitives used by money formatting.
- [`goblade`](https://github.com/bowerbird-si/goblade) ([docs](https://oss.bowerbird.si/goblade/)): render Blade templates with optional money directives and components.
<!-- /kit:related -->

## Contributing

Issues and pull requests are welcome, of any size: bug reports, failing test cases, docs fixes, new
features. Contributions written with AI coding agents are welcome too; please say what you checked. Run
`scripts/kit ci` before opening a pull request, and see [CONTRIBUTING.md](CONTRIBUTING.md). If you aren't
sure, open an issue first.

## Credits

Based on [akaunting/laravel-money](https://github.com/akaunting/laravel-money) (MIT), including its ISO 4217 currency definitions (`currencies_gen.go`). Locale-aware formatting builds on [laravel-go-format](https://github.com/bowerbird-si/laravel-go-format) (MIT / Unicode License v3 ICU/CLDR data), and optional Blade helpers build on [goblade](https://github.com/bowerbird-si/goblade) (MIT). Full third-party notices are in [NOTICE](NOTICE).

## Status and licence

Maintenance status: active.

<!-- kit:licence -->
Licence: [MIT](LICENSE).
<!-- /kit:licence -->

Community package, not affiliated with Laravel.
