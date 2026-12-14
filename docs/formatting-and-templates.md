# Formatting and templates

Format money with currency metadata, locale-aware ICU patterns from `laravel-go-format`, compact human-readable suffixes, and optional Goblade directives, components, and helpers.

## Currency-metadata formatting

These methods format using the `Currency`'s own symbol, `SymbolFirst`, `DecimalMark`, `ThousandsSeparator`, and `Precision`:

| Method | Example (`USD`, 154848.26 minor) | Notes |
| --- | --- | --- |
| `Format()` / `String()` | `$1,548.48` | Prefix/suffix plus grouped major value; normalizes `-0.00` to `$0.00` |
| `FormatSimple()` | `1,548.48` | Grouped major value without prefix or suffix |
| `FormatWithoutZeroes()` | `$100` (for `10000` minor) | Omits decimal mark when major value is a whole number |

## Locale and human formatting

`FormatLocale` and `FormatForHumans` build on `github.com/bowerbird-si/laravel-go-format/number` (ICU 76 by default; selectable with `WithICU(number.ICU72)` or `WithICU(number.ICU76)`):

- **Default locale:** passing `""` uses `money.DefaultLocale` (`"en_GB"`). Hyphens are normalized to underscores (`"en-US"` -> `"en_US"`).
- **`FormatLocale(locale, opts...)`:** formats using ICU currency patterns (symbol placement, narrow/non-breaking spaces, locale monetary separators) while rounding exact decimals without `float64` loss.
- **`FormatForHumans(locale, opts...)`:** formats compact short amounts (such as `"$1.55K"`, `"€1,55K"`, `"$1.23M"`, `"$1.23B"`) using `laravel-go-format` powers-of-1000 `K/M/B/T/Q` abbreviations with the currency's prefix, suffix, decimal mark, and precision. Unlike PHP's ICU compact-short decimal formatter, it does not switch to myriad (10,000) grouping in East Asian locales such as `zh_CN` or `ja_JP`.

Customize formatting with functional options instead of mutating a formatter callback:

- `money.WithMaxFractionDigits(n)`
- `money.WithMinFractionDigits(n)`
- `money.WithDecimalSeparator(sep)`
- `money.WithGroupingSeparator(sep)`
- `money.WithFormatRoundingMode(mode)`
- `money.WithICU(icu)`

## Optional Goblade adapter (`blademoney`)

Import `github.com/bowerbird-si/laravel-go-money/blademoney` only in projects that render Blade templates with [Goblade](https://oss.bowerbird.si/goblade/).

### Standalone Goblade engine

```go
engine := goblade.New(blademoney.Options(&blademoney.Config{
	DefaultCurrency: "EUR",
})...)
```

### Laravel for Go with Goblade

```go
blade.Package(
	blademoney.LaravelOptions(nil),
)
```

`LaravelOptions(nil)` resolves the currency registry, default currency, and default `convert` flag from the application's registered `laravelmoney.Package`.

### Supported template syntax

```blade
@money(500)
@money(500, "USD")
@money(500, "USD", true)
@currency("USD")

<x-money amount="1000" />
<x-money amount="1000" convert />
<x-money amount="1000" currency="GBP" convert />
<x-currency currency="USD" />

{{ money(500, "USD") }}
{{ currency("EUR") }}
```

Directives (`@money`, `@currency`) and components (`<x-money>`, `<x-currency>`) always HTML-escape their output. Shared `money()` and `currency()` helpers return plain Go strings that Blade escapes in standard `{{ ... }}` echoes; do not use them inside raw `{!! ... !!}` echoes with untrusted currency metadata.

**Exact template amounts:** Blade numeric literals with decimals (for example `100.5`) are evaluated by Goblade as `float64` before `blademoney` converts them to `money.Decimal`. When callers need end-to-end exact decimal input without float literal rounding, pass a `money.Money`, a `money.Decimal`, an integer minor unit, or a quoted string such as `"100.50"`.
