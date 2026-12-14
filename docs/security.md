# Security

Trust boundaries, exact decimal guarantees, input bounds, HTML escaping, and vulnerability reporting for `laravel-go-money`.

See [SECURITY.md](../SECURITY.md) for supported versions and how to report a vulnerability privately, and [design/threat-model.md](../design/threat-model.md) for the full threat model.

## What the package enforces

- **Exact decimal arithmetic:** all amounts, exchange rates, rounding, and allocation use `math/big.Int` and `math/big.Rat` so IEEE-754 floating-point drift and 53-bit precision loss cannot alter totals.
- **Conservation of minor units:** `Allocate` and `AllocateDecimal` reject empty or zero-sum ratios with `ErrInvalidRatios`, skip zero-weight recipients during remainder distribution, and guarantee that returned parts sum to the exact original amount.
- **Fail-closed currency and arithmetic checks:** zero-value `Currency{}` structs, cross-currency comparisons (returning `false, ErrCurrencyMismatch`), invalid rounding modes, unsupported startup locales, and division by zero return typed sentinel errors rather than panicking or silently coercing.
- **Strict cast decoding and sign protection:** `DecodeMoneyCast` decodes both numeric and quoted JSON amounts with the strict `Decimal` grammar (never stripping arbitrary characters), `EncodeMoneyCast` enforces the same digit/scale/byte limits before writing, and `Parse` rejects Unicode minus lookalikes (`−`, `–`, `—`, `﹣`, `－`) so visibly negative strings cannot flip positive.
- **Bounded parsing and formatting:** raw inputs cap at 1024 bytes (`ParseDecimal`, `Decimal.UnmarshalJSON`, `Parse`), 4096 bytes (`MoneyCast`), and 64 bytes (`CurrencyCast`, `Registry.Lookup`, locale tags with at most 8 subtags); decimals cap at 512 digits and scale 1000; formatting caps precision at `[0, 100]`, separators at 16 bytes, and output at 4096 bytes; `Allocate` caps ratio slices at 100,000.
- **No callable dispatch on strings:** Go separates `Parse` (strings only) from `NewWithCallable` (explicit function callbacks), so untrusted strings are never invoked.
- **HTML escaping in `blademoney`:** `@money`, `@currency`, `<x-money>`, and `<x-currency>` always HTML-escape their output and bind component output to `component.Text()` so props or slots cannot shadow it. The shared `money()` and `currency()` helpers return plain `string` values that Blade escapes inside `{{ ... }}` echoes; do not emit them inside raw `{!! ... !!}` echoes when custom currency metadata may be untrusted.
- **Concurrency isolation:** `DefaultRegistry()` and `laravelmoney.Service.Registry()` return independent registry handles over immutable backing data, with no shared mutable globals.

## Application responsibilities

- Validate and authorize exchange rates, ratios, and currency selections before performing financial conversions or payouts.
- Enforce domain bounds (such as rejecting negative prices, negative allocation ratios, or currencies outside your settlement allowlist) at your application boundary.
- Use `{{ money(...) }}` / `{{ currency(...) }}` (escaped echo) rather than `{!! ... !!}` when rendering custom currency metadata in Blade templates.
- Store `MoneyCast` payloads in columns protected by your normal database integrity checks and transactions.
- Run `go test -fuzz=...` against your custom currency definitions if you accept untrusted formatted amount strings.
