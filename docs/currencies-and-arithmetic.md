# Currencies and arithmetic

Use the built-in 171 ISO 4217 currencies or custom registries, perform exact decimal arithmetic with explicit PHP rounding modes, allocate totals without losing minor units, and persist values with SQL/JSON casts.

## Currencies and registries

`money.DefaultRegistry()` ships all 171 ISO 4217 currencies from `akaunting/laravel-money` 6.1.0 (MIT), including zero-decimal currencies (`JPY`, `KRW`), three-decimal currencies (`BHD`, `KWD`, `OMR`), and non-power-of-10 subunits (`MGA`, `MRO`, `MRU` with subunit 5; `JOD` with precision 3 and subunit 100).

Look up currencies by trimmed case-insensitive code:

```go
usd, err := money.NewCurrency("USD")
if err != nil {
	return err
}
fmt.Println(usd.Render()) // USD (US Dollar)
```

To replace or restrict the currency set without global mutable state, build an immutable `Registry`:

```go
reg, err := money.NewRegistry(map[string]money.CurrencySpec{
	"EUR": {
		Name:               "Euro",
		NumericCode:        978,
		Precision:          2,
		Subunit:            100,
		Symbol:             "€",
		SymbolFirst:        true,
		DecimalMark:        ",",
		ThousandsSeparator: ".",
	},
})
```

## Exact decimal representation

`Money` stores amounts as exact arbitrary-precision `Decimal` values backed by `math/big.Int` and an integer scale. Neither storage nor arithmetic ever converts monetary values through `float64`.

- `money.New(500, usd)` / `money.FromMinor(500, usd)`: 500 minor units (`$5.00`)
- `money.FromMajorInt(500, usd)`: 500 major units multiplied by `Subunit()` (`$500.00`)
- `money.FromDecimal(d, usd, convert)`: exact decimal, multiplying by `Subunit()` when `convert` is true and rounding non-integers to `Precision()` using `RoundHalfUp`
- `money.Parse("$1,234.56", usd, true)`: strips currency symbol and thousands separator, normalizes decimal mark, and rejects non-numeric strings with `ErrUnexpectedAmount`

## Explicit rounding modes

Every rounding operation accepts a `RoundingMode` matching PHP's `Money::ROUND_*` constants:

| Constant | PHP constant | Tie rule (e.g. `2.5` / `-2.5`) |
| --- | --- | --- |
| `money.RoundHalfUp` | `Money::ROUND_HALF_UP` (1) | Away from zero (`3` / `-3`) |
| `money.RoundHalfDown` | `Money::ROUND_HALF_DOWN` (2) | Toward zero (`2` / `-2`) |
| `money.RoundHalfEven` | `Money::ROUND_HALF_EVEN` (3) | Nearest even (`2` / `-2`) |
| `money.RoundHalfOdd` | `Money::ROUND_HALF_ODD` (4) | Nearest odd (`3` / `-3`) |

Default methods (`Add`, `Subtract`, `Multiply`, `Divide`, `Convert`) use `RoundHalfUp`. Pass an explicit mode with `AddWithMode`, `SubtractWithMode`, `MultiplyWithMode`, `DivideWithMode`, `ConvertWithMode`, or `Round`.

Cross-currency `Compare`, `Equals`, `GreaterThan`, `LessThan`, `Add`, and `Subtract` return `ErrCurrencyMismatch`. Division by zero returns `ErrDivisionByZero`. Invalid rounding modes return `ErrInvalidRoundingMode`.

## Cent-preserving allocation

`Allocate` and `AllocateDecimal` compute each share with exact rational floor toward negative infinity and distribute the exact remainder left-to-right in increments of at most 1 minor unit:

```go
parts, err := total.Allocate([]int64{1, 1, 1})
// 100 cents -> [34, 33, 33]
// -100 cents -> [-33, -33, -34]
```

The sum of returned amounts always equals the original amount exactly. Empty ratio slices or ratios summing to zero fail with `ErrInvalidRatios`.

## Database and JSON casts

`MoneyCast` and `CurrencyCast` implement `database/sql.Scanner` and `database/sql/driver.Valuer`, matching PHP's `Akaunting\Money\Casts\MoneyCast` (`{"amount":1200,"currency":"USD"}`) and `CurrencyCast` (`"USD"`). Malformed JSON, missing keys, null amounts, trailing tokens, or unknown currencies return `ErrUnexpectedValue` or `ErrInvalidCurrency`.
