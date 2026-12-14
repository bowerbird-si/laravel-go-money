# Troubleshooting

Diagnose sentinel errors returned by `money`, `laravelmoney`, and `blademoney` and fix common currency, locale, validation, and cast issues.

## Sentinel errors

Match every failure with `errors.Is`:

| Sentinel | Cause | Fix |
| --- | --- | --- |
| `money.ErrUnexpectedAmount` | Empty, malformed, or non-numeric amount string or unsupported template argument | Validate input format or pass exact `int64` / `money.Decimal` |
| `money.ErrInvalidCurrency` | Unknown currency code, zero-value `money.Currency{}`, or invalid `CurrencySpec` (`Subunit <= 0`) | Construct currencies via `NewCurrency`, `Registry.Lookup`, or `NewCurrencySpec` |
| `money.ErrCurrencyMismatch` | Comparing, adding, or subtracting two `Money` values with different currencies | Call `Convert` explicitly before combining amounts |
| `money.ErrInvalidRoundingMode` | Rounding mode outside `RoundHalfUp`..`RoundHalfOdd` (`1..4`) | Use one of the four exported `RoundingMode` constants |
| `money.ErrDivisionByZero` | Dividing by zero (`Decimal{}`) | Check `!divisor.IsZero()` before calling `Divide` |
| `money.ErrInvalidRatios` | Empty ratio slice or ratios summing to zero in `Allocate` / `AllocateDecimal` | Provide at least one ratio with a non-zero total |
| `money.ErrUnexpectedValue` | Non-string SQL value, invalid JSON, missing `amount`/`currency` keys, or trailing JSON tokens in casts | Store `{"amount":...,"currency":"..."}` via `MoneyCast.Value()` |
| `money.ErrInvalidLocale` | Unknown ICU locale tag in `FormatLocale` or `FormatForHumans` | Pass a valid ICU locale such as `"en_GB"`, `"en_US"`, `"de_DE"`, or `""` for default |
| `money.ErrLimitExceeded` | Input string exceeds 1024 bytes, digits exceed 512, scale exceeds 1000, or ratios exceed 100,000 | Reject oversized external inputs before parsing |

## Common issues

### `"usd"` fails `CurrencyCodeRule()` but passes `CurrencyRule()`

- **Cause:** `CurrencyCodeRule()` matches PHP's `currency_code` validator extension, which checks exact uppercase keys (`USD` passes, `usd` fails). `CurrencyRule()` matches `Akaunting\Money\Rules\CurrencyRule`, which uppercases before lookup.
- **Fix:** Use `laravelmoney.CurrencyRule()` when lowercase input is acceptable, or normalize input to uppercase before validating with `CurrencyCodeRule()`.

### `FormatLocale` ignores currency `DecimalMark` or `ThousandsSeparator`

- **Cause:** Matching PHP 8.4 ICU `NumberFormatter::CURRENCY`, `FormatLocale` uses the locale's own monetary separators (for example `1.548,48` in `de_DE` even for `USD`).
- **Fix:** Pass `money.WithDecimalSeparator(...)` and `money.WithGroupingSeparator(...)` if you want to override the locale's monetary separators.

### `laravelmoney.From(ctx)` panics in a handler or test

- **Cause:** `laravelmoney.New()` was not added to `laravel.Options.Packages`, or `ctx` is not an application request context.
- **Fix:** Register `laravelmoney.New()` in `laravel.Options.Packages`, or use `laravelmoney.Lookup(ctx)` to handle missing registration as an error.
