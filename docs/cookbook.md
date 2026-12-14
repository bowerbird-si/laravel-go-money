# Cookbook

End-to-end recipes for splitting invoices, converting checkout currencies, storing money in SQL columns, validating currency fields in Laravel for Go, and rendering prices in Goblade views.

Every recipe below is compiled and tested in `cookbook_test.go`.

## Split an invoice across installments without losing a cent

**Goal:** Divide an invoice total across uneven ratios and verify that the installments sum back to the exact original total.

```go
usd := money.MustCurrency("USD")
total, err := money.Parse("$100.00", usd, true)
if err != nil {
	return err
}

installments, err := total.Allocate([]int64{1, 1, 1})
if err != nil {
	return err
}

sum, err := money.New(0, usd)
if err != nil {
	return err
}
for _, part := range installments {
	sum, err = sum.Add(part)
	if err != nil {
		return err
	}
}
// installments: $33.34, $33.33, $33.33; sum == $100.00
```

**How it works:** `Allocate` floors each share using exact rational arithmetic and assigns the remaining minor units left-to-right. Negative refunds (for example `-$1.00` split `[1, 1, 1]` into `-$0.33`, `-$0.33`, `-$0.34`) preserve the total with the same invariant.

## Convert between currencies with explicit rounding

**Goal:** Convert a USD amount to JPY (0 decimal places) using banker's rounding (`RoundHalfEven`) and format the result for Japanese users.

```go
usd := money.MustCurrency("USD")
jpy := money.MustCurrency("JPY")

charge, err := money.New(100, usd)
if err != nil {
	return err
}
converted, err := charge.ConvertWithMode(jpy, money.MustDecimal("1.555"), money.RoundHalfEven)
if err != nil {
	return err
}
localized, err := converted.FormatLocale("ja_JP")
if err != nil {
	return err
}
// converted.Format() == "¥156", localized == "￥156"
```

**How it works:** `ConvertWithMode` multiplies minor units by the exact `Decimal` ratio and rounds to the target currency's precision (`0` for JPY).

## Persist money and currency columns with SQL casts

**Goal:** Round-trip a `Money` value and a `Currency` value through `database/sql` JSON and code columns.

```go
usd := money.MustCurrency("USD")
price, err := money.New(1200, usd)
if err != nil {
	return err
}

encoded, err := (money.MoneyCast{Money: price}).Value()
if err != nil {
	return err
}
// encoded == `{"amount":1200,"currency":"USD"}`

var loaded money.MoneyCast
if err := loaded.Scan(encoded); err != nil {
	return err
}
// loaded.Money.Format() == "$12.00"
```

**Pitfalls:** `MoneyCast.Scan` fails closed with `money.ErrUnexpectedValue` on non-string values, malformed JSON, missing `amount`/`currency` fields, or trailing tokens. Pass a custom `*money.Registry` on `MoneyCast.Registry` when reading custom currency codes.

## Validate currency codes in a Laravel for Go request

**Goal:** Reject unknown or wrongly cased currency codes in a request struct using `laravelmoney.CurrencyCodeRule()` (exact case) or `laravelmoney.CurrencyRule()` (case-insensitive).

```go
type PayoutForm struct {
	StrictCode string `json:"strict_code"`
	LooseCode  string `json:"loose_code"`
}

func (f *PayoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StrictCode, laravelmoney.CurrencyCodeRule()),
		rule.Field(&f.LooseCode, laravelmoney.CurrencyRule()),
	)
}
```

**How it works:** `CurrencyCodeRule` mirrors PHP's `currency_code` validator extension (`"USD"` passes, `"usd"` fails). `CurrencyRule` mirrors `Akaunting\Money\Rules\CurrencyRule` (`"USD"` and `"usd"` both pass). Both resolve currencies from the request's registered `laravelmoney.Package`.

## Render prices in Goblade views

**Goal:** Display formatted prices and currency labels using `@money`, `@currency`, `<x-money>`, and `<x-currency>` backed by the Laravel application's defaults.

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelmoney.New(func(cfg *laravelmoney.Config) {
			cfg.DefaultCurrency = "EUR"
		}),
		blade.Package(
			blade.WithPrependedLoader(goblade.MemoryLoader(map[string]string{
				"receipt": `@money(500) · <x-money amount="1000" convert /> · <x-currency />`,
			})),
			blademoney.LaravelOptions(nil),
		),
	},
})
// Rendering "receipt" produces: "€5,00 · €1.000,00 · EUR (Euro)"
```

**Security note:** Custom currency symbols and names are HTML-escaped in every directive, component, and helper so untrusted metadata cannot inject markup.
