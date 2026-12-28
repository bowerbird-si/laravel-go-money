# Getting started

Install `laravel-go-money`, construct exact `Money` values in minor or major units, split totals without losing a cent, and register the Laravel for Go adapter.

## Prerequisites

- Go 1.27 or newer
- For Laravel for Go integration: `go.laravel.com` v0.7.0
- For optional Blade template helpers: `github.com/bowerbird-si/goblade` v0.10.0

## Install

```shellscript
go get github.com/bowerbird-si/laravel-go-money
```

## Minimal standalone example

Import the root package directly in any Go service or CLI without pulling in `go.laravel.com` or `goblade`:

```go
package main

import (
	"fmt"

	"github.com/bowerbird-si/laravel-go-money"
)

func main() {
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

## Register in Laravel for Go

Install `laravelmoney.New()` in `laravel.Options.Packages` to load `MONEY_DEFAULTS_CURRENCY`, `MONEY_DEFAULTS_CONVERT`, and `APP_LOCALE` into immutable per-application state:

```go
app, err := laravel.New(laravel.Options{
	Packages: []laravel.Package{
		laravelmoney.New(func(cfg *laravelmoney.Config) {
			cfg.DefaultCurrency = "USD"
		}),
	},
	Routes: laravel.Routes{
		API: func(route *routing.Router, _ *config.Config) {
			route.Get("/price", func(r *web.Request) *web.Response {
				m, err := laravelmoney.Money(r.Context(), 500)
				if err != nil {
					return web.Fail(err)
				}
				return web.Text(m.Format())
			})
		},
	},
})
```

## Add optional Goblade directives and components

Pass `blademoney.LaravelOptions(nil)` to `blade.Package` (or `blademoney.Options(nil)` to a standalone `goblade.New` engine):

```go
engine := goblade.New(blademoney.Options(nil)...)
out, err := engine.RenderString(`@money(500, "USD") · <x-currency currency="EUR" />`, nil)
// out == "$5.00 · EUR (Euro)"
```

## Next

- [Currencies and arithmetic](currencies-and-arithmetic.md) for custom registries, exact decimals, rounding modes, allocation, and SQL/JSON casts
- [Formatting and templates](formatting-and-templates.md) for `FormatLocale`, `FormatForHumans`, and Goblade options
- [Cookbook](cookbook.md) for end-to-end recipes
