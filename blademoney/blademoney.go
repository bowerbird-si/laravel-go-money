package blademoney

import (
	"context"
	"fmt"
	"html"
	"math"
	"strconv"
	"strings"

	"github.com/bowerbird-si/goblade"
	blade "github.com/bowerbird-si/goblade/laravel"

	"github.com/bowerbird-si/laravel-go-money"
	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

// Config configures standalone Goblade rendering when blademoney is used
// without a Laravel for Go application context (or to override application
// settings in LaravelOptions).
type Config struct {
	// Registry overrides the currency table. Defaults to money.DefaultRegistry().
	Registry *money.Registry

	// DefaultCurrency overrides the default currency code (default "USD").
	DefaultCurrency string

	// DefaultConvert overrides the default major-to-minor conversion flag (default false).
	DefaultConvert bool
}

type resolvedConfig struct {
	registry        *money.Registry
	defaultCurrency string
	defaultConvert  bool
}

type configResolver func(context.Context) (resolvedConfig, error)

func standaloneResolver(cfg *Config) configResolver {
	rc := resolvedConfig{
		registry:        money.DefaultRegistry(),
		defaultCurrency: laravelmoney.DefaultCurrencyCode,
		defaultConvert:  laravelmoney.DefaultConvertFlag,
	}
	if cfg != nil {
		if cfg.Registry != nil {
			rc.registry = cfg.Registry
		}
		if strings.TrimSpace(cfg.DefaultCurrency) != "" {
			rc.defaultCurrency = strings.ToUpper(strings.TrimSpace(cfg.DefaultCurrency))
		}
		rc.defaultConvert = cfg.DefaultConvert
	}
	return func(context.Context) (resolvedConfig, error) {
		return rc, nil
	}
}

func laravelResolver(override *Config) configResolver {
	return func(ctx context.Context) (resolvedConfig, error) {
		svc, err := laravelmoney.Lookup(ctx)
		if err != nil {
			return resolvedConfig{}, err
		}
		rc := resolvedConfig{
			registry:        svc.Registry(),
			defaultCurrency: svc.DefaultCurrency(),
			defaultConvert:  svc.DefaultConvert(),
		}
		if override != nil {
			if override.Registry != nil {
				rc.registry = override.Registry
			}
			if strings.TrimSpace(override.DefaultCurrency) != "" {
				rc.defaultCurrency = strings.ToUpper(strings.TrimSpace(override.DefaultCurrency))
			}
			if override.DefaultConvert {
				rc.defaultConvert = true
			}
		}
		return rc, nil
	}
}

// Options returns all Goblade options for @money, @currency, <x-money>,
// <x-currency>, and the shared money() and currency() helpers.
// Passing nil uses default ISO 4217 currencies, USD, and convert=false.
func Options(cfg *Config) []goblade.Option {
	resolve := standaloneResolver(cfg)
	return []goblade.Option{
		moneyDirectiveOption(resolve),
		currencyDirectiveOption(resolve),
		moneyComponentOption(resolve),
		currencyComponentOption(resolve),
		moneyHelperOption(resolve),
		currencyHelperOption(resolve),
	}
}

// MoneyDirectiveOption registers PHP's @money(...) Blade directive.
func MoneyDirectiveOption(cfg *Config) goblade.Option {
	return moneyDirectiveOption(standaloneResolver(cfg))
}

// CurrencyDirectiveOption registers PHP's @currency(...) Blade directive.
func CurrencyDirectiveOption(cfg *Config) goblade.Option {
	return currencyDirectiveOption(standaloneResolver(cfg))
}

// MoneyComponentOption registers PHP's <x-money ... /> Blade component.
func MoneyComponentOption(cfg *Config) goblade.Option {
	return moneyComponentOption(standaloneResolver(cfg))
}

// CurrencyComponentOption registers PHP's <x-currency ... /> Blade component.
func CurrencyComponentOption(cfg *Config) goblade.Option {
	return currencyComponentOption(standaloneResolver(cfg))
}

// HelperOptions registers the shared {{ money(...) }} and {{ currency(...) }}
// template functions.
func HelperOptions(cfg *Config) []goblade.Option {
	resolve := standaloneResolver(cfg)
	return []goblade.Option{
		moneyHelperOption(resolve),
		currencyHelperOption(resolve),
	}
}

// LaravelOptions installs @money, @currency, <x-money>, <x-currency>, and the
// money() / currency() helpers into Goblade's Laravel package, reading defaults
// and custom currencies from the registered laravelmoney.Package.
func LaravelOptions(override *Config) blade.Option {
	resolve := laravelResolver(override)
	return blade.WithExtensions(
		moneyDirectiveOption(resolve),
		currencyDirectiveOption(resolve),
		moneyComponentOption(resolve),
		currencyComponentOption(resolve),
		moneyHelperOption(resolve),
		currencyHelperOption(resolve),
	)
}

func moneyDirectiveOption(resolve configResolver) goblade.Option {
	return goblade.WithDirectiveFunc("money", func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := ctx.ChargeWork(1); err != nil {
			return goblade.HTML{}, err
		}
		if len(ctx.Args) == 0 || len(ctx.Args) > 3 {
			return goblade.HTML{}, fmt.Errorf("%w: @money expects 1 to 3 arguments, got %d", money.ErrUnexpectedAmount, len(ctx.Args))
		}
		rc, err := resolve(ctx.Context)
		if err != nil {
			return goblade.HTML{}, err
		}
		var curArg, convArg any
		if len(ctx.Args) >= 2 {
			curArg = ctx.Args[1].Value
		}
		if len(ctx.Args) >= 3 {
			convArg = ctx.Args[2].Value
		}
		rendered, err := renderMoney(rc, ctx.Args[0].Value, curArg, convArg)
		if err != nil {
			return goblade.HTML{}, err
		}
		escaped := html.EscapeString(rendered)
		if err := ctx.ChargeWork(len(escaped) + 1); err != nil {
			return goblade.HTML{}, err
		}
		return goblade.TrustedHTML(escaped), nil
	})
}

func currencyDirectiveOption(resolve configResolver) goblade.Option {
	return goblade.WithDirectiveFunc("currency", func(ctx *goblade.DirectiveContext) (goblade.HTML, error) {
		if err := ctx.ChargeWork(1); err != nil {
			return goblade.HTML{}, err
		}
		if len(ctx.Args) > 1 {
			return goblade.HTML{}, fmt.Errorf("%w: @currency expects 0 or 1 argument, got %d", money.ErrInvalidCurrency, len(ctx.Args))
		}
		rc, err := resolve(ctx.Context)
		if err != nil {
			return goblade.HTML{}, err
		}
		var codeArg any
		if len(ctx.Args) == 1 {
			codeArg = ctx.Args[0].Value
		}
		rendered, err := renderCurrency(rc, codeArg)
		if err != nil {
			return goblade.HTML{}, err
		}
		escaped := html.EscapeString(rendered)
		if err := ctx.ChargeWork(len(escaped) + 1); err != nil {
			return goblade.HTML{}, err
		}
		return goblade.TrustedHTML(escaped), nil
	})
}

type renderedTextComponent struct {
	text string
}

func (c *renderedTextComponent) ShouldRender() bool { return true }

// Template emits pure HTML-escaped literal text with Blade metacharacters
// ('@', '{', '}') encoded as numeric character references so no prop or named
// slot (including <x-slot:component> or <x-slot:text>) can shadow or inject
// into the rendered price or currency label.
func (c *renderedTextComponent) Template() string {
	return escapeBladeLiteral(html.EscapeString(c.text))
}

var bladeLiteralReplacer = strings.NewReplacer(
	"@", "&#64;",
	"{", "&#123;",
	"}", "&#125;",
)

func escapeBladeLiteral(s string) string {
	return bladeLiteralReplacer.Replace(s)
}

func moneyComponentOption(resolve configResolver) goblade.Option {
	return goblade.WithComponent("money", func(ctx *goblade.ComponentContext) (goblade.Component, error) {
		if ctx.DirectiveContext != nil {
			if err := ctx.ChargeWork(1); err != nil {
				return nil, err
			}
		}
		rc, err := resolve(componentContext(ctx))
		if err != nil {
			return nil, err
		}
		amount, ok := ctx.Props["amount"]
		if !ok {
			return nil, fmt.Errorf("%w: <x-money> requires an amount attribute", money.ErrUnexpectedAmount)
		}
		curArg := ctx.Props["currency"]
		convArg, hasConv := ctx.Props["convert"]
		if hasConv && convArg == "" {
			// Bare boolean attribute (<x-money amount="1000" convert />).
			convArg = true
		}
		rendered, err := renderMoney(rc, amount, curArg, convArg)
		if err != nil {
			return nil, err
		}
		if ctx.DirectiveContext != nil {
			if err := ctx.ChargeWork(len(rendered) + 1); err != nil {
				return nil, err
			}
		}
		return &renderedTextComponent{text: rendered}, nil
	})
}

func currencyComponentOption(resolve configResolver) goblade.Option {
	return goblade.WithComponent("currency", func(ctx *goblade.ComponentContext) (goblade.Component, error) {
		if ctx.DirectiveContext != nil {
			if err := ctx.ChargeWork(1); err != nil {
				return nil, err
			}
		}
		rc, err := resolve(componentContext(ctx))
		if err != nil {
			return nil, err
		}
		rendered, err := renderCurrency(rc, ctx.Props["currency"])
		if err != nil {
			return nil, err
		}
		if ctx.DirectiveContext != nil {
			if err := ctx.ChargeWork(len(rendered) + 1); err != nil {
				return nil, err
			}
		}
		return &renderedTextComponent{text: rendered}, nil
	})
}

func moneyHelperOption(resolve configResolver) goblade.Option {
	return goblade.WithShare("money", func(ctx context.Context, amount any, args ...any) (string, error) {
		if len(args) > 2 {
			return "", fmt.Errorf("%w: money() accepts at most 3 arguments", money.ErrUnexpectedAmount)
		}
		rc, err := resolve(ctx)
		if err != nil {
			return "", err
		}
		var curArg, convArg any
		if len(args) >= 1 {
			curArg = args[0]
		}
		if len(args) >= 2 {
			convArg = args[1]
		}
		return renderMoney(rc, amount, curArg, convArg)
	})
}

func currencyHelperOption(resolve configResolver) goblade.Option {
	return goblade.WithShare("currency", func(ctx context.Context, args ...any) (string, error) {
		if len(args) > 1 {
			return "", fmt.Errorf("%w: currency() accepts at most 1 argument", money.ErrInvalidCurrency)
		}
		rc, err := resolve(ctx)
		if err != nil {
			return "", err
		}
		var codeArg any
		if len(args) == 1 {
			codeArg = args[0]
		}
		return renderCurrency(rc, codeArg)
	})
}

func componentContext(ctx *goblade.ComponentContext) context.Context {
	if ctx != nil && ctx.DirectiveContext != nil && ctx.Context != nil {
		return ctx.Context
	}
	return context.Background()
}

func renderCurrency(rc resolvedConfig, codeArg any) (string, error) {
	code := rc.defaultCurrency
	if codeArg != nil {
		switch v := codeArg.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				code = v
			}
		case money.Currency:
			if !v.Valid() {
				return "", fmt.Errorf("%w: invalid currency value", money.ErrInvalidCurrency)
			}
			return v.Render(), nil
		default:
			return "", fmt.Errorf("%w: currency must be a string, got %T", money.ErrInvalidCurrency, codeArg)
		}
	}
	c, err := rc.registry.Lookup(code)
	if err != nil {
		return "", err
	}
	return c.Render(), nil
}

func renderMoney(rc resolvedConfig, amountArg, currencyArg, convertArg any) (string, error) {
	code := rc.defaultCurrency
	if currencyArg != nil {
		switch v := currencyArg.(type) {
		case string:
			if strings.TrimSpace(v) != "" {
				code = v
			}
		case money.Currency:
			if !v.Valid() {
				return "", fmt.Errorf("%w: invalid currency value", money.ErrInvalidCurrency)
			}
			code = v.Code()
		default:
			return "", fmt.Errorf("%w: currency must be a string, got %T", money.ErrInvalidCurrency, currencyArg)
		}
	}
	c, err := rc.registry.Lookup(code)
	if err != nil {
		return "", err
	}

	convert := rc.defaultConvert
	if convertArg != nil {
		b, err := parseConvertAttr(convertArg)
		if err != nil {
			return "", err
		}
		convert = b
	}

	m, err := buildMoneyValue(amountArg, c, convert)
	if err != nil {
		return "", err
	}
	return m.FormatBounded()
}

func parseConvertAttr(v any) (bool, error) {
	switch x := v.(type) {
	case bool:
		return x, nil
	case string:
		switch strings.ToLower(strings.TrimSpace(x)) {
		case "", "true", "1", "yes", "on", "convert":
			return true, nil
		case "false", "0", "no", "off":
			return false, nil
		default:
			return false, fmt.Errorf("%w: invalid convert attribute %q", money.ErrUnexpectedAmount, x)
		}
	case int:
		return x != 0, nil
	case int64:
		return x != 0, nil
	default:
		return false, fmt.Errorf("%w: invalid convert attribute type %T", money.ErrUnexpectedAmount, v)
	}
}

func buildMoneyValue(amount any, c money.Currency, convert bool) (money.Money, error) {
	switch v := amount.(type) {
	case money.Money:
		return money.FromMoney(v, c, convert)
	case money.Decimal:
		return money.FromDecimal(v, c, convert)
	case int:
		if convert {
			return money.FromMajorInt(int64(v), c)
		}
		return money.FromMinor(int64(v), c)
	case int64:
		if convert {
			return money.FromMajorInt(v, c)
		}
		return money.FromMinor(v, c)
	case int32:
		if convert {
			return money.FromMajorInt(int64(v), c)
		}
		return money.FromMinor(int64(v), c)
	case float64:
		if math.IsNaN(v) || math.IsInf(v, 0) {
			return money.Money{}, fmt.Errorf("%w: non-finite amount", money.ErrUnexpectedAmount)
		}
		d, err := money.ParseDecimal(strconv.FormatFloat(v, 'f', -1, 64))
		if err != nil {
			return money.Money{}, err
		}
		return money.FromDecimal(d, c, convert)
	case string:
		return money.Parse(v, c, convert)
	default:
		return money.Money{}, fmt.Errorf("%w: unsupported amount type %T", money.ErrUnexpectedAmount, amount)
	}
}
