# laravel-go-money

Go port of [`akaunting/laravel-money`](https://github.com/akaunting/laravel-money): exact decimal money value objects, ISO 4217 currencies, allocation, formatting, and Blade helpers.

The root `money` package keeps zero dependencies on `go.laravel.com` or `goblade` and builds locale-aware formatting on [laravel-go-format](https://oss.bowerbird.si/go-format/). Subpackages add Laravel for Go configuration, helpers, and validation rules (`laravelmoney`) plus optional [Goblade](https://oss.bowerbird.si/goblade/) directives, components, and helpers (`blademoney`).

## Start here

| If you want to… | Read |
| --- | --- |
| Install the module, format your first amount, and wire `laravelmoney` | [Getting started](getting-started.md) |
| Work with ISO 4217 currencies, custom registries, exact decimals, rounding, allocation, and casts | [Currencies and arithmetic](currencies-and-arithmetic.md) |
| Format amounts for locales or humans and render them in Goblade templates | [Formatting and templates](formatting-and-templates.md) |
| Copy complete, tested recipes for invoices, checkout, SQL casts, and validation | [Cookbook](cookbook.md) |
| Map `akaunting/laravel-money` 6.1.0 methods, helpers, config, and directives to Go | [Migrating from PHP](migrating-from-php.md) |
| Look up sentinel errors and resolve currency, locale, or cast failures | [Troubleshooting](troubleshooting.md) |
| Review trust boundaries, precision invariants, input limits, and HTML escaping | [Security](security.md) |

See the [README](../README.md#differences-from-php) for every deliberate difference from PHP and [NOTICE](../NOTICE) for third-party licence notices.

Community package, not affiliated with Laravel.
