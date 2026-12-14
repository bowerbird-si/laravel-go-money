# Threat model

`laravel-go-money` handles financial amounts, currency definitions, serialized money payloads,
validation inputs, and optional Blade view rendering. Every parser and arithmetic boundary treats
external input as untrusted.

## Assets

- **Monetary precision and conservation of value:** arithmetic, rounding, conversion, and allocation
  must not lose or invent minor units through floating-point drift, integer overflow, or truncation.
- **Process availability:** untrusted amount strings, serialized casts, locale tags, formatting
  options, and allocation ratio slices must not trigger panics, out-of-bounds access, or unbounded
  CPU/memory growth.
- **Output integrity in HTML views:** optional Goblade directives and components must not inject
  unescaped HTML or JavaScript from custom currency metadata or caller props/slots.
- **Concurrency isolation:** per-application currency registries, defaults, and locales must not
  leak across concurrent requests or tests through global mutable state or shared mutable pointers.

## Trust boundaries

1. **String amount parsing (`Parse`, `ParseCode`, `ParseDecimal`, `Decimal.UnmarshalJSON`):**
   accepts user- or API-supplied formatted or canonical numeric strings.
2. **Database/JSON cast decoding (`MoneyCast`, `CurrencyCast`):** `MoneyCast` decodes JSON objects
   (`{"amount":...,"currency":"..."}`); `CurrencyCast` decodes plain ISO 4217 code strings or byte
   slices.
3. **Currency registry construction (`NewRegistry`, `NewCurrencySpec`, `laravelmoney.Config`):**
   accepts custom currency tables, default currency, and ICU locale from application configuration.
4. **Locale and human formatting (`FormatLocale`, `FormatForHumans`):** accepts locale tags and
   formatting overrides (`WithMaxFractionDigits`, `WithMinFractionDigits`, separator overrides).
5. **Validation rules (`laravelmoney.CurrencyCodeRule`, `laravelmoney.CurrencyRule`):** validates
   untrusted request fields of arbitrary dynamic type.
6. **Template rendering (`blademoney`):** renders amounts and currency labels into Blade views.

## Threats and mitigations

| Threat | Mitigation |
| --- | --- |
| Floating-point rounding drift (`0.1 + 0.2 != 0.3`, precision loss above $2^{53}$) | All amounts, rates, and intermediate arithmetic use exact `Decimal` (`math/big.Int` + integer scale) and exact `math/big.Rat` for division and allocation. `float64` is never used for monetary storage or arithmetic. |
| Loss of cents or paying zero-weight recipients during allocation | Exact rational floor plus left-to-right remainder distribution guarantees `sum(parts) == original` while skipping zero-weight recipients; empty or zero-sum ratio lists fail closed with `ErrInvalidRatios`. |
| Division by zero, currency mismatch, or zero-value `Currency{}` panic | `Divide` rejects zero divisors with `ErrDivisionByZero`; comparisons return `(false, ErrCurrencyMismatch)` on currency mismatch; `Currency` validation rejects `Subunit <= 0` or invalid precision with `ErrInvalidCurrency`. |
| Sign reversal in display strings or persisted JSON casts | `Parse` rejects Unicode minus/dash lookalikes (`−`, `‒`, `–`, `—`, `﹣`, `－`) on raw input before stripping display metadata and rejects custom symbols that would consume `+` or `-`; `DecodeMoneyCast` parses quoted and numeric amounts with the strict `Decimal` grammar and preserves exact persisted decimals without silent rounding. |
| Unreadable database writes or oversized cast scans | `EncodeMoneyCast` enforces the exact same 512-digit, 1000-scale, and 4096-byte payload caps as `DecodeMoneyCast`; `DecodeMoneyCast` preserves exact persisted amounts losslessly; `MoneyCast.Scan` (4096 bytes) and `CurrencyCast.Scan` (64 bytes) check `[]byte`/`string` length before converting. |
| CPU/memory exhaustion from huge numeric strings, precision, locales, or custom separators | `ParseDecimal` and `Decimal.UnmarshalJSON` cap raw input at 1024 bytes, 512 digits, and scale ±1000 (with strict EOF check on JSON); `FixedParts`, `FormatLocale`, and `FormatForHumans` bound precision to `[0, 100]` before zero short-circuits; `resolveLocale` caps tags at 64 bytes and 8 subtags; `NewCurrencySpec` and separator overrides cap name (128B), symbol (32B), separators (16B), and formatted output (4096B); `Allocate` caps ratio count at 100,000. |
| Arbitrary callable execution on string inputs (PHP `is_callable` pitfall) | Go separates string parsing (`Parse`) from explicit function callbacks (`NewWithCallable`). String inputs are never dispatched as functions. |
| XSS or component prop/slot shadowing in Blade views | `blademoney` HTML-escapes `@money` and `@currency` directive output, binds `<x-money>` / `<x-currency>` templates to `{{ component.Text() }}` (immune to `text` props/slots), charges work proportional to rendered bytes, and documents that shared `money()` / `currency()` helpers rely on standard `{{ ... }}` escaping. |
| Global state races or singleton pointer replacement | `DefaultRegistry()` and `laravelmoney.Service.Registry()` return fresh `*Registry` headers over immutable backing maps/slices so callers cannot overwrite shared state through a returned pointer. Startup validates both default currency and configured ICU locale. |

## Fuzz targets

Every public parser and locale resolver has a Go fuzz target in `fuzz_test.go` with committed seed corpora:

- `FuzzParseDecimal`
- `FuzzDecimalUnmarshalJSON`
- `FuzzParseMoney`
- `FuzzMoneyCastUnmarshal`
- `FuzzCurrencyCastScan`
- `FuzzCurrencyLookup`
- `FuzzFormatLocale`
