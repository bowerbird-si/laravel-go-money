# Threat model

`laravel-go-money` handles financial amounts, currency definitions, serialized money payloads,
validation inputs, and optional Blade view rendering. Every parser and arithmetic boundary treats
external input as untrusted.

## Assets

- **Monetary precision and conservation of value:** arithmetic, rounding, conversion, and allocation
  must not lose or invent minor units through floating-point drift, integer overflow, or truncation.
- **Process availability:** untrusted amount strings, serialized JSON casts, and allocation ratio
  slices must not trigger panics, out-of-bounds access, or unbounded CPU/memory growth.
- **Output integrity in HTML views:** optional Goblade directives, helpers, and components must not
  inject unescaped HTML or JavaScript from custom currency metadata or caller values.
- **Concurrency isolation:** per-application currency registries, defaults, and locales must not
  leak across concurrent requests or tests through global mutable state.

## Trust boundaries

1. **String amount parsing (`Parse`, `ParseCode`, `ParseDecimal`):** accepts user- or API-supplied
   formatted strings (symbols, grouping separators, decimal marks, signs).
2. **Database/JSON cast decoding (`MoneyCast`, `CurrencyCast`, `UnmarshalJSON`):** accepts JSON
   payloads and currency codes from databases, queues, or external services.
3. **Currency registry construction (`NewRegistry`, `laravelmoney.Config`):** accepts custom
   currency tables from application configuration.
4. **Validation rules (`laravelmoney.CurrencyCodeRule`, `laravelmoney.CurrencyRule`):** validates
   untrusted request fields.
5. **Template rendering (`blademoney`):** renders amounts and currency names into HTML templates.

## Threats and mitigations

| Threat | Mitigation |
| --- | --- |
| Floating-point rounding drift (`0.1 + 0.2 != 0.3`, precision loss above $2^{53}$) | All amounts, rates, and intermediate arithmetic use exact decimal (`Decimal` backed by `math/big.Int` and integer scale) and exact rational arithmetic (`math/big.Rat`) for division and allocation. `float64` is never used for monetary storage or arithmetic. |
| Loss of cents during allocation (`Allocate`, `AllocateDecimal`) | Exact rational floor plus deterministic remainder distribution guarantees `sum(parts) == original` for positive, negative, and fractional amounts; empty or zero-sum ratio lists fail closed with `ErrInvalidRatios`. |
| Division by zero or zero-value `Currency` panic | `Divide` rejects zero divisors with `ErrDivisionByZero`; `Currency` validation rejects `Subunit <= 0` or negative/excessive precision with `ErrInvalidCurrency`, preventing division-by-zero panics on zero-value structs. |
| CPU/memory exhaustion from huge untrusted numeric strings or exponents | `ParseDecimal` and `Parse` enforce strict input byte limits (`maxInputBytes = 1024`), digit count limits (`maxDecimalDigits = 512`), and scale/precision limits (`maxPrecision = 100`, `maxExponent = 1000`). Allocation ratio counts are bounded (`maxAllocationRatios = 100_000`). |
| Arbitrary callable execution on string inputs (PHP `is_callable` pitfall) | Go's type system separates string parsing (`Parse`) from explicit function callbacks (`NewWithCallable`). String inputs are never dispatched as functions. |
| Malformed JSON casts or extra/missing fields | `MoneyCast` and `CurrencyCast` validate types, require both `amount` and `currency` keys, reject trailing JSON tokens and unknown currencies, and parse amounts with exact decimal decoding (`json.Decoder` with `UseNumber`). |
| Cross-currency arithmetic confusion | `Compare`, `Equals`, `GreaterThan`, `LessThan`, `Add`, and `Subtract` require identical ISO 4217 currency codes and return `ErrCurrencyMismatch` otherwise. |
| XSS via custom currency symbols or names in Blade views | `blademoney` HTML-escapes rendered money and currency strings in `@money`, `@currency`, `<x-money>`, `<x-currency>`, and shared helpers. |
| Global state races across concurrent requests | `Registry`, `Money`, and `Currency` are immutable values; `laravelmoney.Package` stores configuration in per-application immutable service state resolved from `context.Context`. |

## Fuzz targets

Every parser of untrusted input has a Go fuzz target in `fuzz_test.go` with committed seed corpora:

- `FuzzParseDecimal`
- `FuzzParseMoney`
- `FuzzMoneyCastUnmarshal`
- `FuzzCurrencyLookup`
