package laravelmoney

import (
	"errors"
	"fmt"
	"maps"
	"strconv"
	"strings"

	"go.laravel.com/config"

	"github.com/bowerbird-si/laravel-go-money"
)

const (
	// DefaultCurrencyCode is PHP config('money.defaults.currency') default ("USD").
	DefaultCurrencyCode = "USD"

	// DefaultConvertFlag is PHP config('money.defaults.convert') default (false).
	DefaultConvertFlag = false

	// DefaultCurrencyCodeMessage is the default validation message template for CurrencyCodeRule.
	DefaultCurrencyCodeMessage = "The :attribute must be a valid currency code."

	// DefaultCurrencyRuleMessage is the default validation message for CurrencyRule
	// (PHP: trans('money.invalid-currency')).
	DefaultCurrencyRuleMessage = "money.invalid-currency"
)

// Config holds the Laravel for Go settings for laravel-go-money.
// [New] reads MONEY_DEFAULTS_CURRENCY and MONEY_DEFAULTS_CONVERT from the
// application environment first, then runs configure callbacks in order.
//
// PHP equivalent: config/money.php.
type Config struct {
	// DefaultCurrency is the default ISO 4217 currency code used by Money and
	// Currency helpers when no currency is passed (MONEY_DEFAULTS_CURRENCY,
	// default "USD"). PHP equivalent: config('money.defaults.currency').
	DefaultCurrency string

	// DefaultConvert controls whether numeric inputs to the Money helper are
	// converted from major to minor units by default (MONEY_DEFAULTS_CONVERT,
	// default false). PHP equivalent: config('money.defaults.convert').
	DefaultConvert bool

	// Locale sets the default ICU locale for FormatLocale and FormatForHumans.
	// When empty, Register uses the application locale when non-empty, falling
	// back to money.DefaultLocale ("en_GB").
	Locale string

	// Currencies overrides the currency table. When nil, the built-in 171
	// ISO 4217 currencies from money.DefaultCurrencies() are used. Passing an
	// empty non-nil map creates an empty registry (matching PHP
	// Currency::setCurrencies([])).
	Currencies map[string]money.Currency

	// CurrencySpecs optionally defines custom currencies using CurrencySpec
	// values. When non-nil, it takes precedence over Currencies.
	CurrencySpecs map[string]money.CurrencySpec

	// CurrencyCodeMessage sets the validation failure message template for
	// CurrencyCodeRule (supports :attribute).
	CurrencyCodeMessage string

	// CurrencyRuleMessage sets the validation failure message for CurrencyRule.
	CurrencyRuleMessage string
}

// DefaultConfig returns a Config matching PHP config/money.php defaults.
func DefaultConfig() Config {
	return Config{
		DefaultCurrency:     DefaultCurrencyCode,
		DefaultConvert:      DefaultConvertFlag,
		Locale:              money.DefaultLocale,
		Currencies:          nil,
		CurrencyCodeMessage: DefaultCurrencyCodeMessage,
		CurrencyRuleMessage: DefaultCurrencyRuleMessage,
	}
}

func (c *Config) readFrom(env *config.Env) {
	if env == nil {
		return
	}
	c.DefaultCurrency = env.String("MONEY_DEFAULTS_CURRENCY", c.DefaultCurrency)
	c.DefaultConvert = env.Value("MONEY_DEFAULTS_CONVERT", c.DefaultConvert, parseEnvBool)
}

func parseEnvBool(raw string) (bool, error) {
	switch strings.ToLower(strings.TrimSpace(raw)) {
	case "1", "true", "yes", "on":
		return true, nil
	case "0", "false", "no", "off":
		return false, nil
	default:
		b, err := strconv.ParseBool(strings.TrimSpace(raw))
		if err != nil {
			return false, errors.New("must be a boolean (true/false/1/0)")
		}
		return b, nil
	}
}

func (c Config) buildRegistry() (*money.Registry, error) {
	if c.CurrencySpecs != nil {
		return money.NewRegistry(c.CurrencySpecs)
	}
	if c.Currencies != nil {
		return money.NewRegistryFromCurrencies(c.Currencies)
	}
	return money.DefaultRegistry(), nil
}

func (c Config) clone() Config {
	out := c
	if c.Currencies != nil {
		out.Currencies = maps.Clone(c.Currencies)
	}
	if c.CurrencySpecs != nil {
		out.CurrencySpecs = maps.Clone(c.CurrencySpecs)
	}
	return out
}

func normalizeLocale(raw string) string {
	s := strings.TrimSpace(raw)
	if s == "" {
		return money.DefaultLocale
	}
	return strings.ReplaceAll(s, "-", "_")
}

func (c Config) validate(reg *money.Registry) error {
	if strings.TrimSpace(c.DefaultCurrency) == "" {
		return fmt.Errorf("%w: default currency must not be empty", money.ErrInvalidCurrency)
	}
	if reg.Len() > 0 {
		if _, err := reg.Lookup(c.DefaultCurrency); err != nil {
			return fmt.Errorf("default currency %q is not in configured currencies: %w", c.DefaultCurrency, err)
		}
	}
	if err := money.ValidateLocale(c.Locale); err != nil {
		return fmt.Errorf("invalid configured locale %q: %w", c.Locale, err)
	}
	return nil
}
