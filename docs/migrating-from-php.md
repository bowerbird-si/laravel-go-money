# Migrating from PHP

Map `akaunting/laravel-money` 6.1.0 classes, helpers, config keys, casts, validation rules, and Blade helpers to `laravel-go-money` and review every deliberate difference.

## Side-by-side example

PHP (`akaunting/laravel-money` 6.1.0):

```php
use Akaunting\Money\Currency;
use Akaunting\Money\Money;

$price = Money::USD(500);
$parts = $price->allocate([1, 1, 1]);
echo $price->formatLocale('en_US');
```

Go (`laravel-go-money`):

```go
usd := money.MustCurrency("USD")
price, err := money.New(500, usd)
if err != nil {
	return err
}
parts, err := price.Allocate([]int64{1, 1, 1})
if err != nil {
	return err
}
formatted, err := price.FormatLocale("en_US")
```

## API and config mapping

| PHP (`akaunting/laravel-money`) | Go (`laravel-go-money`) |
| --- | --- |
| `new Currency('USD')` / `Currency::USD()` | `money.NewCurrency("USD")` / `money.MustCurrency("USD")` |
| `Currency::setCurrencies($map)` / `getCurrencies()` | `money.NewRegistry(specs)` / `reg.All()` (value-scoped, no global mutation) |
| `new Money(500, $c)` / `Money::USD(500)` | `money.New(500, c)` / `money.FromCode(500, "USD", false)` |
| `new Money(500, $c, true)` | `money.FromMajorInt(500, c)` / `money.FromCode(500, "USD", true)` |
| `new Money('$1,234.56', $c, true)` | `money.Parse("$1,234.56", c, true)` |
| `new Money(fn () => 1, $c)` | `money.NewWithCallable(fn, c, false)` |
| `Money::setLocale($loc)` / `getLocale()` | Pass `locale` to `FormatLocale` / `FormatForHumans` or set `laravelmoney.Config.Locale` |
| `$m->add($other, $mode)` | `m.Add(other)` / `m.AddWithMode(other, mode)` |
| `$m->subtract($other, $mode)` | `m.Subtract(other)` / `m.SubtractWithMode(other, mode)` |
| `$m->multiply($n, $mode)` | `m.Multiply(d)` / `m.MultiplyWithMode(d, mode)` |
| `$m->divide($n, $mode)` | `m.Divide(d)` / `m.DivideWithMode(d, mode)` |
| `$m->convert($c, $ratio, $mode)` | `m.Convert(c, ratio)` / `m.ConvertWithMode(c, ratio, mode)` |
| `$m->allocate($ratios)` | `m.Allocate(ratios)` / `m.AllocateDecimal(ratios)` |
| `$m->format()` / `formatSimple()` / `formatWithoutZeroes()` | `m.Format()` / `m.FormatSimple()` / `m.FormatWithoutZeroes()` |
| `$m->formatLocale($loc, $cb)` | `m.FormatLocale(loc, opts...)` |
| `$m->formatForHumans($loc, $cb)` | `m.FormatForHumans(loc, opts...)` |
| `$m->mutable()` / `immutable()` | `m.Mutable()` (`*money.MutableMoney`) / `mm.Immutable()` |
| `MoneyCast` / `CurrencyCast` | `money.MoneyCast` / `money.CurrencyCast` (`sql.Scanner` + `driver.Valuer`) |
| `money($a, $c, $conv)` / `currency($c)` | `laravelmoney.Money(ctx, ...)` / `laravelmoney.Currency(ctx, ...)` |
| `config('money.defaults.currency')` (`MONEY_DEFAULTS_CURRENCY`) | `laravelmoney.Config.DefaultCurrency` |
| `config('money.defaults.convert')` (`MONEY_DEFAULTS_CONVERT`) | `laravelmoney.Config.DefaultConvert` |
| `currency_code` validator rule | `laravelmoney.CurrencyCodeRule()` (case-sensitive) |
| `Akaunting\Money\Rules\CurrencyRule` | `laravelmoney.CurrencyRule()` (case-insensitive) |
| `@money(...)` / `@currency(...)` | `blademoney.MoneyDirectiveOption` / `CurrencyDirectiveOption` |
| `<x-money />` / `<x-currency />` | `blademoney.MoneyComponentOption` / `CurrencyComponentOption` |

## Deliberate differences from PHP

- **Exact decimal arithmetic instead of `float64`:** all amounts, conversions, rounding, and allocations use exact `Decimal` (`math/big.Int` + scale) and exact rational division so IEEE-754 float drift cannot occur.
- **No global mutable currency or locale state:** custom currencies live in immutable `*money.Registry` instances and per-application `laravelmoney.Package` services; locale is passed explicitly or resolved from `context.Context`.
- **Static typing replaces PHP `Macroable` and magic `__callStatic`:** extend behaviour with normal Go functions or wrapper types; use `NewCurrency("USD")` or `FromCode(500, "USD", false)` instead of dynamic magic static methods (`currency.macroable`, `money.macroable`).
- **Typed Go configuration and rules instead of PHP container strings:** `laravelmoney.New(...)` reads `MONEY_DEFAULTS_*` environment variables and Go option callbacks instead of publishing a PHP `config/money.php` file (`provider.publish_config`), exposes typed `CurrencyCodeRule()` / `CurrencyRule()` structs instead of string validator names or `trans()` keys, and moves Blade registration into the optional `blademoney` package rather than a `money::` view namespace.
- **Compact formatting uses powers of 1,000:** `FormatForHumans` builds on `laravel-go-format` `K/M/B/T/Q` abbreviations rather than ICU compact-short decimal tables, so East Asian myriad (10,000) locales such as `zh_CN` and `ja_JP` differ from PHP (`money.format_for_humans`).
- **Allocation skips zero-weight recipients:** when distributing remainder minor units (for example `1` cent across `[0, 1, 1]`), Go skips zero-weight recipients (`[0, 1, 0]`) instead of paying them by index.
- **HTML escaping in Blade directives and components:** `blademoney` always HTML-escapes output in `@money`, `@currency`, `<x-money>`, and `<x-currency>`; shared `money()` and `currency()` helpers return plain strings escaped by standard `{{ ... }}` echoes.
- **Typed `FormatOption` instead of raw `NumberFormatter` callbacks:** pass `WithMaxFractionDigits`, `WithMinFractionDigits`, `WithDecimalSeparator`, `WithGroupingSeparator`, `WithFormatRoundingMode`, or `WithICU`.
- **Bounded input parsing and strict cast decoding:** numeric strings, decimal precision, locale tags, custom separators, cast payloads, and allocation ratio slices enforce upper bounds and fail closed with `money.ErrLimitExceeded`. `DecodeMoneyCast` parses quoted amounts with the strict `Decimal` grammar rather than the display parser.
