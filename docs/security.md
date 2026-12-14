# Security

Trust boundaries, exact decimal guarantees, input bounds, HTML escaping, and vulnerability reporting for `laravel-go-money`.

See [SECURITY.md](../SECURITY.md) for supported versions and how to report a vulnerability privately, and [design/threat-model.md](../design/threat-model.md) for the full threat model.

## What the package enforces

- **Exact decimal arithmetic:** all amounts, exchange rates, rounding, and allocation use `math/big.Int` and `math/big.Rat` so IEEE-754 floating-point drift and 53-bit precision loss cannot alter totals.
- **Conservation of minor units:** `Allocate` and `AllocateDecimal` reject empty or zero-sum ratios with `ErrInvalidRatios` and guarantee that returned parts sum to the exact original amount.
- **Fail-closed currency and arithmetic checks:** zero-value `Currency{}` structs, cross-currency arithmetic, invalid rounding modes, and division by zero return typed sentinel errors rather than panicking or silently coercing.
- **Bounded parsing:** `ParseDecimal`, `Parse`, `DecodeMoneyCast`, and `Allocate` cap input byte length (1024 bytes; 4096 bytes for JSON casts), decimal digits (512), scale (1000), rounding places (100), and ratio counts (100,000), returning `ErrLimitExceeded` above those limits.
- **No callable dispatch on strings:** Go separates `Parse` (strings only) from `NewWithCallable` (explicit function callbacks), so untrusted strings are never invoked.
- **HTML escaping in `blademoney`:** `@money`, `@currency`, `<x-money>`, `<x-currency>`, and shared `money()` / `currency()` helpers HTML-escape their output before writing into templates.
- **Concurrency isolation:** `Money`, `Currency`, `Registry`, and `laravelmoney.Service` are immutable values with no package-level mutable registries or locales.

## Application responsibilities

- Validate and authorize exchange rates, ratios, and currency selections before performing financial conversions or payouts.
- Enforce domain bounds (such as rejecting negative prices, negative allocation ratios, or currencies outside your settlement allowlist) at your application boundary.
- Store `MoneyCast` payloads in columns protected by your normal database integrity checks and transactions.
- Run `go test -fuzz=...` against your custom currency definitions if you accept untrusted formatted amount strings.
