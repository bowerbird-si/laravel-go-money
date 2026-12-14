package laravelmoney

import (
	"context"
	"errors"
	"fmt"
	"html/template"
	"slices"
	"strings"

	laravel "go.laravel.com"

	"github.com/bowerbird-si/laravel-go-money"
)

// Package installs Money configuration, registry, helpers, and html/template
// functions into a Laravel for Go application.
//
// PHP equivalent: Akaunting\Money\Provider.
type Package struct {
	configure []func(cfg *Config)
}

var _ laravel.Package = (*Package)(nil)

// New returns a *Package. Each configure callback runs after MONEY_DEFAULTS_*
// environment variables are read.
func New(configure ...func(cfg *Config)) *Package {
	return &Package{configure: slices.Clone(configure)}
}

// Register installs the immutable per-application money service and template
// functions in app. Returns an error on invalid configuration so startup fails
// closed.
func (p *Package) Register(app *laravel.Registrar) error {
	if p == nil {
		return errors.New("laravelmoney: package is nil; construct it with New")
	}

	cfg := DefaultConfig()
	if appLocale := strings.TrimSpace(app.Env().String("APP_LOCALE", "")); appLocale != "" {
		cfg.Locale = normalizeLocale(appLocale)
	}
	cfg.readFrom(app.Env())
	if err := app.Env().Err(); err != nil {
		return fmt.Errorf("laravelmoney: %w", err)
	}
	for _, change := range p.configure {
		if change != nil {
			change(&cfg)
		}
	}
	cfg.Locale = normalizeLocale(cfg.Locale)
	if strings.TrimSpace(cfg.CurrencyCodeMessage) == "" {
		cfg.CurrencyCodeMessage = DefaultCurrencyCodeMessage
	}
	if strings.TrimSpace(cfg.CurrencyRuleMessage) == "" {
		cfg.CurrencyRuleMessage = DefaultCurrencyRuleMessage
	}

	reg, err := cfg.buildRegistry()
	if err != nil {
		return fmt.Errorf("laravelmoney: %w", err)
	}
	if err := cfg.validate(reg); err != nil {
		return fmt.Errorf("laravelmoney: %w", err)
	}

	svc := &Service{
		registry:            reg,
		config:              cfg.clone(),
		defaultCurrency:     strings.ToUpper(strings.TrimSpace(cfg.DefaultCurrency)),
		defaultConvert:      cfg.DefaultConvert,
		locale:              cfg.Locale,
		currencyCodeMessage: cfg.CurrencyCodeMessage,
		currencyRuleMessage: cfg.CurrencyRuleMessage,
	}

	app.Services(svc)
	app.ViewFuncs(func(context.Context) template.FuncMap {
		return template.FuncMap{
			"money": func(amount any, args ...any) (string, error) {
				m, err := svc.MoneyAny(amount, args...)
				if err != nil {
					return "", err
				}
				return m.Format(), nil
			},
			"currency": func(code ...string) (string, error) {
				var codeArg string
				if len(code) > 0 {
					codeArg = code[0]
				}
				c, err := svc.Currency(codeArg)
				if err != nil {
					return "", err
				}
				return c.Render(), nil
			},
		}
	})
	return nil
}

// Service holds immutable per-application money state (registry, defaults, and
// locale). Retrieve it from a request or app context with From or Lookup.
type Service struct {
	registry            *money.Registry
	config              Config
	defaultCurrency     string
	defaultConvert      bool
	locale              string
	currencyCodeMessage string
	currencyRuleMessage string
}

// Registry returns an independent handle over the application's immutable
// currency registry so callers cannot replace the service's pointer target.
func (s *Service) Registry() *money.Registry { return s.registry.Snapshot() }

// Config returns a copy of the validated Config.
func (s *Service) Config() Config { return s.config.clone() }

// DefaultCurrency returns the configured default currency code.
func (s *Service) DefaultCurrency() string { return s.defaultCurrency }

// DefaultConvert returns the configured default convert flag.
func (s *Service) DefaultConvert() bool { return s.defaultConvert }

// Locale returns the configured default ICU locale.
func (s *Service) Locale() string { return s.locale }

// Currency looks up code (or DefaultCurrency when code is empty) in s.Registry().
// PHP equivalent: currency($currency = null).
func (s *Service) Currency(code string) (money.Currency, error) {
	if strings.TrimSpace(code) == "" {
		code = s.defaultCurrency
	}
	return s.registry.Lookup(code)
}

// Money constructs a Money value from integer minor (or major if convert) units
// using s's defaults unless overridden by opts.
// PHP equivalent: money($amount, $currency = null, $convert = null).
func (s *Service) Money(amount int64, opts ...HelperOption) (money.Money, error) {
	o := collectHelperOptions(s.defaultCurrency, s.defaultConvert, opts)
	c, err := s.Currency(o.currency)
	if err != nil {
		return money.Money{}, err
	}
	if o.convert {
		return money.FromMajorInt(amount, c)
	}
	return money.FromMinor(amount, c)
}

// MoneyDecimal constructs a Money value from an exact Decimal using s's defaults.
func (s *Service) MoneyDecimal(amount money.Decimal, opts ...HelperOption) (money.Money, error) {
	o := collectHelperOptions(s.defaultCurrency, s.defaultConvert, opts)
	c, err := s.Currency(o.currency)
	if err != nil {
		return money.Money{}, err
	}
	return money.FromDecimal(amount, c, o.convert)
}

// ParseMoney parses a raw amount string using s's defaults unless overridden by opts.
func (s *Service) ParseMoney(raw string, opts ...HelperOption) (money.Money, error) {
	o := collectHelperOptions(s.defaultCurrency, s.defaultConvert, opts)
	c, err := s.Currency(o.currency)
	if err != nil {
		return money.Money{}, err
	}
	return money.Parse(raw, c, o.convert)
}

// MoneyAny constructs Money from dynamic template arguments (amount, optional
// currency string, optional convert bool) without float64 arithmetic.
func (s *Service) MoneyAny(amount any, args ...any) (money.Money, error) {
	var opts []HelperOption
	if len(args) > 2 {
		return money.Money{}, fmt.Errorf("%w: money helper accepts at most 3 arguments", money.ErrUnexpectedAmount)
	}
	if len(args) >= 1 && args[0] != nil {
		switch cur := args[0].(type) {
		case string:
			if strings.TrimSpace(cur) != "" {
				opts = append(opts, WithCurrency(cur))
			}
		case money.Currency:
			if !cur.Valid() {
				return money.Money{}, fmt.Errorf("%w: invalid currency value", money.ErrInvalidCurrency)
			}
			opts = append(opts, WithCurrency(cur.Code()))
		default:
			return money.Money{}, fmt.Errorf("%w: currency argument must be a string, got %T", money.ErrInvalidCurrency, args[0])
		}
	}
	if len(args) >= 2 && args[1] != nil {
		conv, ok := args[1].(bool)
		if !ok {
			return money.Money{}, fmt.Errorf("%w: convert argument must be a bool, got %T", money.ErrUnexpectedAmount, args[1])
		}
		opts = append(opts, WithConvert(conv))
	}

	o := collectHelperOptions(s.defaultCurrency, s.defaultConvert, opts)
	c, err := s.Currency(o.currency)
	if err != nil {
		return money.Money{}, err
	}

	switch v := amount.(type) {
	case money.Money:
		return money.FromMoney(v, c, o.convert)
	case money.Decimal:
		return money.FromDecimal(v, c, o.convert)
	case int:
		if o.convert {
			return money.FromMajorInt(int64(v), c)
		}
		return money.FromMinor(int64(v), c)
	case int64:
		if o.convert {
			return money.FromMajorInt(v, c)
		}
		return money.FromMinor(v, c)
	case int32:
		if o.convert {
			return money.FromMajorInt(int64(v), c)
		}
		return money.FromMinor(int64(v), c)
	case string:
		return money.Parse(v, c, o.convert)
	default:
		return money.Money{}, fmt.Errorf("%w: unsupported amount type %T", money.ErrUnexpectedAmount, amount)
	}
}

// HelperOption configures Money, MoneyDecimal, and ParseMoney calls.
type HelperOption func(*helperOptions)

type helperOptions struct {
	currency string
	convert  bool
}

func collectHelperOptions(defCurrency string, defConvert bool, opts []HelperOption) helperOptions {
	o := helperOptions{currency: defCurrency, convert: defConvert}
	for _, opt := range opts {
		if opt != nil {
			opt(&o)
		}
	}
	return o
}

// WithCurrency overrides the configured default currency for a helper call.
func WithCurrency(code string) HelperOption {
	return func(o *helperOptions) { o.currency = code }
}

// WithConvert overrides the configured default convert flag for a helper call.
func WithConvert(convert bool) HelperOption {
	return func(o *helperOptions) { o.convert = convert }
}

// From returns the application's registered *Service. Panics if ctx has no
// registered laravelmoney.Package (matching laravel.ServicesOf).
func From(ctx context.Context) *Service {
	return laravel.ServicesOf[*Service](ctx)
}

// Lookup returns the application's registered *Service or an error if
// laravelmoney.Package was not installed in ctx.
func Lookup(ctx context.Context) (svc *Service, err error) {
	defer func() {
		if recover() != nil {
			err = errors.New("laravelmoney: package is not registered in this context")
		}
	}()
	return From(ctx), nil
}

// ConfigFrom returns a copy of the application's validated Config.
func ConfigFrom(ctx context.Context) Config {
	return From(ctx).Config()
}

// RegistryFrom returns the application's immutable currency Registry.
func RegistryFrom(ctx context.Context) *money.Registry {
	return From(ctx).Registry()
}

// LocaleFrom returns the application's configured default ICU locale.
func LocaleFrom(ctx context.Context) string {
	return From(ctx).Locale()
}

// Currency looks up a currency using the application's registry and default
// currency (PHP equivalent: currency($currency = null)).
func Currency(ctx context.Context, code ...string) (money.Currency, error) {
	var c string
	if len(code) > 0 {
		c = code[0]
	}
	return From(ctx).Currency(c)
}

// Money constructs Money from integer minor (or major if convert) units using
// the application's defaults (PHP equivalent: money($amount, $currency, $convert)).
func Money(ctx context.Context, amount int64, opts ...HelperOption) (money.Money, error) {
	return From(ctx).Money(amount, opts...)
}

// MoneyDecimal constructs Money from an exact Decimal using the application's defaults.
func MoneyDecimal(ctx context.Context, amount money.Decimal, opts ...HelperOption) (money.Money, error) {
	return From(ctx).MoneyDecimal(amount, opts...)
}

// ParseMoney parses raw using the application's currency registry and defaults.
func ParseMoney(ctx context.Context, raw string, opts ...HelperOption) (money.Money, error) {
	return From(ctx).ParseMoney(raw, opts...)
}

// FormatLocale formats m using the application's default ICU locale.
func FormatLocale(ctx context.Context, m money.Money, opts ...money.FormatOption) (string, error) {
	return m.FormatLocale(From(ctx).Locale(), opts...)
}

// FormatForHumans formats m in compact notation using the application's default ICU locale.
func FormatForHumans(ctx context.Context, m money.Money, opts ...money.FormatOption) (string, error) {
	return m.FormatForHumans(From(ctx).Locale(), opts...)
}
