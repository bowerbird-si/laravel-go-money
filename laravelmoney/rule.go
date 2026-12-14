package laravelmoney

import (
	"context"

	"go.laravel.com/validation"

	"github.com/bowerbird-si/laravel-go-money"
)

// CurrencyCodeValidationRule validates that a string field is an exact
// case-sensitive currency code present in the application's configured
// currencies (PHP equivalent: Validator::extend('currency_code', ...)).
//
// For example, "USD" passes while "usd", "XYZ", integers, booleans, and slices
// fail.
type CurrencyCodeValidationRule struct {
	message  string
	registry *money.Registry
}

// CurrencyCodeRule returns a CurrencyCodeValidationRule using the application's
// registered currency registry (falling back to money.DefaultRegistry when used
// outside an application context).
func CurrencyCodeRule() CurrencyCodeValidationRule {
	return CurrencyCodeValidationRule{}
}

// Message overrides the validation failure message template (supports :attribute).
func (r CurrencyCodeValidationRule) Message(message string) CurrencyCodeValidationRule {
	r.message = message
	return r
}

// WithRegistry binds the rule to a specific currency Registry instead of
// reading the application context.
func (r CurrencyCodeValidationRule) WithRegistry(reg *money.Registry) CurrencyCodeValidationRule {
	r.registry = reg
	return r
}

// Validate checks that field.Value is a string matching an exact key in the
// currency registry.
func (r CurrencyCodeValidationRule) Validate(ctx context.Context, field validation.Field) error {
	reg, msg := r.resolve(ctx)
	code, ok := field.Value.(string)
	if !ok || !reg.ContainsExact(code) {
		return field.Fail(msg)
	}
	return nil
}

func (r CurrencyCodeValidationRule) resolve(ctx context.Context) (*money.Registry, string) {
	msg := r.message
	if r.registry != nil {
		if msg == "" {
			msg = DefaultCurrencyCodeMessage
		}
		return r.registry, msg
	}
	if svc, err := Lookup(ctx); err == nil && svc != nil {
		if msg == "" {
			msg = svc.currencyCodeMessage
		}
		return svc.registry, msg
	}
	if msg == "" {
		msg = DefaultCurrencyCodeMessage
	}
	return money.DefaultRegistry(), msg
}

// CurrencyValidationRule validates that a string field matches a configured
// currency code case-insensitively (PHP equivalent:
// Akaunting\Money\Rules\CurrencyRule).
//
// For example, both "USD" and "usd" pass while "rad" and non-strings fail.
type CurrencyValidationRule struct {
	message  string
	registry *money.Registry
}

// CurrencyRule returns a CurrencyValidationRule using the application's
// registered currency registry (falling back to money.DefaultRegistry when used
// outside an application context).
func CurrencyRule() CurrencyValidationRule {
	return CurrencyValidationRule{}
}

// Message overrides the validation failure message template.
func (r CurrencyValidationRule) Message(message string) CurrencyValidationRule {
	r.message = message
	return r
}

// WithRegistry binds the rule to a specific currency Registry.
func (r CurrencyValidationRule) WithRegistry(reg *money.Registry) CurrencyValidationRule {
	r.registry = reg
	return r
}

// Validate checks that field.Value is a string matching a currency code
// case-insensitively.
func (r CurrencyValidationRule) Validate(ctx context.Context, field validation.Field) error {
	reg, msg := r.resolve(ctx)
	code, ok := field.Value.(string)
	if !ok || !reg.Contains(code) {
		return field.Fail(msg)
	}
	return nil
}

func (r CurrencyValidationRule) resolve(ctx context.Context) (*money.Registry, string) {
	msg := r.message
	if r.registry != nil {
		if msg == "" {
			msg = DefaultCurrencyRuleMessage
		}
		return r.registry, msg
	}
	if svc, err := Lookup(ctx); err == nil && svc != nil {
		if msg == "" {
			msg = svc.currencyRuleMessage
		}
		return svc.registry, msg
	}
	if msg == "" {
		msg = DefaultCurrencyRuleMessage
	}
	return money.DefaultRegistry(), msg
}
