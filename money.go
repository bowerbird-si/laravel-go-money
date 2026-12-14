package money

import (
	"encoding/json"
	"fmt"
	"strings"
)

// Money is an immutable monetary value combining an exact minor-unit amount
// with a validated ISO 4217 Currency (PHP equivalent: Akaunting\Money\Money).
//
// Amounts are stored using exact Decimal arithmetic (never float64).
type Money struct {
	amount   Decimal
	currency Currency
}

// New creates an immutable Money from integer minor units (convert = false).
// For example, New(500, MustCurrency("USD")) represents $5.00.
// PHP equivalent: new Money($amount, $currency, false).
func New(minorUnits int64, currency Currency) (Money, error) {
	return FromMinor(minorUnits, currency)
}

// FromMinor creates an immutable Money from exact integer minor units.
// PHP equivalent: new Money($amount, $currency, false).
func FromMinor(minorUnits int64, currency Currency) (Money, error) {
	if !currency.Valid() {
		return Money{}, fmt.Errorf("%w: zero or invalid currency", ErrInvalidCurrency)
	}
	return Money{
		amount:   DecimalFromInt(minorUnits),
		currency: currency,
	}, nil
}

// FromMajorInt creates an immutable Money from exact integer major units,
// multiplying by currency.Subunit() (PHP: new Money($amount, $currency, true)).
func FromMajorInt(majorUnits int64, currency Currency) (Money, error) {
	if !currency.Valid() {
		return Money{}, fmt.Errorf("%w: zero or invalid currency", ErrInvalidCurrency)
	}
	minor := DecimalFromInt(majorUnits).Mul(DecimalFromInt(int64(currency.subunit)))
	return Money{
		amount:   minor,
		currency: currency,
	}, nil
}

// FromDecimal creates an immutable Money from an exact Decimal amount.
// When convert is true, amount is multiplied by currency.Subunit().
// Non-integer values (or converted non-integer values) are rounded to
// currency.Precision() using RoundHalfUp, matching PHP Money::parseAmount.
func FromDecimal(amount Decimal, currency Currency, convert bool) (Money, error) {
	if !currency.Valid() {
		return Money{}, fmt.Errorf("%w: zero or invalid currency", ErrInvalidCurrency)
	}
	raw := amount
	if convert {
		raw = raw.Mul(DecimalFromInt(int64(currency.subunit)))
	}
	if !raw.IsInt() {
		var err error
		raw, err = raw.Round(currency.precision, RoundHalfUp)
		if err != nil {
			return Money{}, err
		}
	}
	return Money{
		amount:   raw,
		currency: currency,
	}, nil
}

// FromMoney copies the exact amount of existing into targetCurrency, multiplying
// by targetCurrency.Subunit() when convert is true, matching PHP
// new Money($money, $currency, $convert) without rounding away fractional minor units.
func FromMoney(existing Money, targetCurrency Currency, convert bool) (Money, error) {
	if !existing.currency.Valid() {
		return Money{}, fmt.Errorf("%w: source money has invalid currency", ErrInvalidCurrency)
	}
	if !targetCurrency.Valid() {
		return Money{}, fmt.Errorf("%w: target currency is invalid", ErrInvalidCurrency)
	}
	amt := existing.amount.clone()
	if convert {
		amt = amt.Mul(DecimalFromInt(int64(targetCurrency.subunit)))
	}
	return Money{
		amount:   amt,
		currency: targetCurrency,
	}, nil
}

// FromCode looks up currencyCode in DefaultRegistry and constructs Money from
// integer minor units (when convert is false) or major units (when convert is true).
// PHP equivalent: Money::USD(500) / Money::USD(500, true).
func FromCode(amount int64, currencyCode string, convert bool) (Money, error) {
	c, err := NewCurrency(currencyCode)
	if err != nil {
		return Money{}, err
	}
	if convert {
		return FromMajorInt(amount, c)
	}
	return FromMinor(amount, c)
}

// Parse parses a formatted or plain amount string using currency's symbol,
// thousands separator, and decimal mark, matching PHP Money::parseAmountFromString.
// When convert is true, the parsed value is treated as major units and multiplied
// by currency.Subunit(). String inputs are never dispatched as callables.
func Parse(raw string, currency Currency, convert bool) (Money, error) {
	if !currency.Valid() {
		return Money{}, fmt.Errorf("%w: zero or invalid currency", ErrInvalidCurrency)
	}
	if len(raw) > maxInputBytes {
		return Money{}, fmt.Errorf("%w: amount string exceeds %d bytes", ErrLimitExceeded, maxInputBytes)
	}

	cleaned, isInt, err := parseAmountString(raw, currency)
	if err != nil {
		return Money{}, err
	}
	if convert {
		cleaned = cleaned.Mul(DecimalFromInt(int64(currency.subunit)))
	}
	if !isInt {
		cleaned, err = cleaned.Round(currency.precision, RoundHalfUp)
		if err != nil {
			return Money{}, err
		}
	}
	return Money{
		amount:   cleaned,
		currency: currency,
	}, nil
}

// ParseCode looks up currencyCode in DefaultRegistry and parses raw via Parse.
func ParseCode(raw string, currencyCode string, convert bool) (Money, error) {
	c, err := NewCurrency(currencyCode)
	if err != nil {
		return Money{}, err
	}
	return Parse(raw, c, convert)
}

// NewWithCallable invokes fn to obtain an exact Decimal amount and constructs
// Money with currency and convert (type-safe Go equivalent of PHP Closure amount).
func NewWithCallable(fn func() (Decimal, error), currency Currency, convert bool) (Money, error) {
	if fn == nil {
		return Money{}, fmt.Errorf("%w: nil amount callback", ErrUnexpectedAmount)
	}
	d, err := fn()
	if err != nil {
		return Money{}, err
	}
	return FromDecimal(d, currency, convert)
}

// parseAmountString mirrors PHP Money::parseAmountFromString without regex
// compilation overhead or float64 conversion. Ambiguous Unicode minus/dash
// characters are rejected on the original input before stripping display
// metadata, and stripping a custom symbol must never consume a '+' or '-' sign.
func parseAmountString(raw string, c Currency) (Decimal, bool, error) {
	if strings.ContainsAny(raw, "\u2212\u2012\u2013\u2014\uFE63\uFF0D") {
		return Decimal{}, false, fmt.Errorf("%w: unsupported Unicode minus sign in %q", ErrUnexpectedAmount, truncateDiag(raw))
	}
	s := raw
	if c.symbol != "" {
		origMinus := strings.Count(raw, "-")
		origPlus := strings.Count(raw, "+")
		s = strings.ReplaceAll(s, c.symbol, "")
		if strings.Count(s, "-") != origMinus || strings.Count(s, "+") != origPlus {
			return Decimal{}, false, fmt.Errorf("%w: currency symbol %q conflicts with sign in %q", ErrUnexpectedAmount, truncateDiag(c.symbol), truncateDiag(raw))
		}
	}

	thousands := c.thousandsSeparator
	decimalMark := c.decimalMark

	// Keep only ASCII digits, '+', '-', thousandsSeparator, and decimalMark,
	// matching PHP's preg_replace('/[^\d\<thousands>\<decimal>\-\+]/', '', $amount).
	// Then strip thousandsSeparator and replace decimalMark with '.'.
	var b strings.Builder
	b.Grow(len(s))
	for i := 0; i < len(s); {
		if decimalMark != "" && strings.HasPrefix(s[i:], decimalMark) {
			b.WriteByte('.')
			i += len(decimalMark)
			continue
		}
		if thousands != "" && strings.HasPrefix(s[i:], thousands) {
			// Stripped just like str_replace($thousandsSeparator, '', ...)
			i += len(thousands)
			continue
		}
		ch := s[i]
		if (ch >= '0' && ch <= '9') || ch == '-' || ch == '+' {
			b.WriteByte(ch)
		}
		i++
	}

	normalized := b.String()
	isInt, valid := validateNormalizedNumber(normalized)
	if !valid {
		return Decimal{}, false, fmt.Errorf("%w: invalid amount %q", ErrUnexpectedAmount, raw)
	}
	d, err := ParseDecimal(normalized)
	if err != nil {
		return Decimal{}, false, err
	}
	return d, isInt, nil
}

// validateNormalizedNumber checks ^([+-])?\d+$ or ^([+-])?\d+\.\d+$ matching PHP.
func validateNormalizedNumber(s string) (isInt bool, ok bool) {
	if len(s) == 0 {
		return false, false
	}
	i := 0
	if s[0] == '+' || s[0] == '-' {
		i = 1
	}
	if i >= len(s) {
		return false, false
	}
	intStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == intStart {
		return false, false
	}
	if i == len(s) {
		return true, true
	}
	if s[i] != '.' {
		return false, false
	}
	i++
	fracStart := i
	for i < len(s) && s[i] >= '0' && s[i] <= '9' {
		i++
	}
	if i == fracStart || i != len(s) {
		return false, false
	}
	return false, true
}

// Amount returns the exact stored amount in minor units (PHP: Money::getAmount(false)).
func (m Money) Amount() Decimal {
	return m.amount.clone()
}

// MinorUnits returns the exact integer minor units when Amount() is an integer
// that fits in int64.
func (m Money) MinorUnits() (int64, bool) {
	return m.amount.Int64()
}

// RoundedAmount returns Amount() rounded to Currency().Precision() using RoundHalfUp
// (PHP: Money::getRoundedAmount() / Money::getAmount(true)).
func (m Money) RoundedAmount() (Decimal, error) {
	if err := m.assertValid(); err != nil {
		return Decimal{}, err
	}
	return m.amount.Round(m.currency.precision, RoundHalfUp)
}

// Value returns the exact major-unit value rounded to Currency().Precision()
// using RoundHalfUp: round(amount / subunit, precision) (PHP: Money::getValue()).
func (m Money) Value() (Decimal, error) {
	if err := m.assertValid(); err != nil {
		return Decimal{}, err
	}
	return m.amount.DivRound(DecimalFromInt(int64(m.currency.subunit)), m.currency.precision, RoundHalfUp)
}

// Currency returns the Money's Currency (PHP: Money::getCurrency).
func (m Money) Currency() Currency {
	return m.currency
}

// IsSameCurrency reports whether m and other have the same currency
// (PHP: Money::isSameCurrency).
func (m Money) IsSameCurrency(other Money) bool {
	return m.currency.Equals(other.currency)
}

// IsZero reports whether m's amount equals zero (PHP: Money::isZero).
func (m Money) IsZero() bool { return m.amount.IsZero() }

// IsPositive reports whether m's amount is strictly greater than zero (PHP: Money::isPositive).
func (m Money) IsPositive() bool { return m.amount.IsPositive() }

// IsNegative reports whether m's amount is strictly less than zero (PHP: Money::isNegative).
func (m Money) IsNegative() bool { return m.amount.IsNegative() }

// Compare compares m and other, returning -1, 0, or +1. Returns ErrCurrencyMismatch
// if the currencies differ (PHP: Money::compare).
func (m Money) Compare(other Money) (int, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return 0, err
	}
	return m.amount.Cmp(other.amount), nil
}

// Equals reports whether m and other have the same currency and equal amounts
// (PHP: Money::equals). Returns false and ErrCurrencyMismatch if currencies differ.
func (m Money) Equals(other Money) (bool, error) {
	cmp, err := m.Compare(other)
	if err != nil {
		return false, err
	}
	return cmp == 0, nil
}

// GreaterThan reports whether m > other (PHP: Money::greaterThan).
func (m Money) GreaterThan(other Money) (bool, error) {
	cmp, err := m.Compare(other)
	if err != nil {
		return false, err
	}
	return cmp > 0, nil
}

// GreaterThanOrEqual reports whether m >= other (PHP: Money::greaterThanOrEqual).
func (m Money) GreaterThanOrEqual(other Money) (bool, error) {
	cmp, err := m.Compare(other)
	if err != nil {
		return false, err
	}
	return cmp >= 0, nil
}

// LessThan reports whether m < other (PHP: Money::lessThan).
func (m Money) LessThan(other Money) (bool, error) {
	cmp, err := m.Compare(other)
	if err != nil {
		return false, err
	}
	return cmp < 0, nil
}

// LessThanOrEqual reports whether m <= other (PHP: Money::lessThanOrEqual).
func (m Money) LessThanOrEqual(other Money) (bool, error) {
	cmp, err := m.Compare(other)
	if err != nil {
		return false, err
	}
	return cmp <= 0, nil
}

// Convert converts m to target currency by multiplying m.Amount() by ratio and
// rounding to target.Precision() using RoundHalfUp (PHP: Money::convert).
func (m Money) Convert(target Currency, ratio Decimal) (Money, error) {
	return m.ConvertWithMode(target, ratio, RoundHalfUp)
}

// ConvertWithMode converts m to target currency using an explicit RoundingMode
// (PHP: Money::convert($currency, $ratio, $roundingMode)).
func (m Money) ConvertWithMode(target Currency, ratio Decimal, mode RoundingMode) (Money, error) {
	if err := m.assertValid(); err != nil {
		return Money{}, err
	}
	if !target.Valid() {
		return Money{}, fmt.Errorf("%w: target currency is invalid", ErrInvalidCurrency)
	}
	if !mode.Valid() {
		return Money{}, fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
	}
	prod := m.amount.Mul(ratio)
	rounded, err := prod.Round(target.precision, mode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: rounded, currency: target}, nil
}

// Add adds other to m using RoundHalfUp (PHP: Money::add).
func (m Money) Add(other Money) (Money, error) {
	return m.AddWithMode(other, RoundHalfUp)
}

// AddWithMode adds other to m and rounds to Currency().Precision() using mode.
func (m Money) AddWithMode(other Money, mode RoundingMode) (Money, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return Money{}, err
	}
	return m.AddDecimal(other.amount, mode)
}

// AddDecimal adds a raw minor-unit Decimal delta to m and rounds with mode
// (PHP: Money::add(int|float $addend, int $roundingMode)).
func (m Money) AddDecimal(addend Decimal, mode RoundingMode) (Money, error) {
	if err := m.assertValid(); err != nil {
		return Money{}, err
	}
	sum, err := m.amount.Add(addend).Round(m.currency.precision, mode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: sum, currency: m.currency}, nil
}

// Subtract subtracts other from m using RoundHalfUp (PHP: Money::subtract).
func (m Money) Subtract(other Money) (Money, error) {
	return m.SubtractWithMode(other, RoundHalfUp)
}

// SubtractWithMode subtracts other from m and rounds to Currency().Precision() using mode.
func (m Money) SubtractWithMode(other Money, mode RoundingMode) (Money, error) {
	if err := m.assertSameCurrency(other); err != nil {
		return Money{}, err
	}
	return m.SubtractDecimal(other.amount, mode)
}

// SubtractDecimal subtracts a raw minor-unit Decimal subtrahend from m and rounds with mode
// (PHP: Money::subtract(int|float $subtrahend, int $roundingMode)).
func (m Money) SubtractDecimal(subtrahend Decimal, mode RoundingMode) (Money, error) {
	if err := m.assertValid(); err != nil {
		return Money{}, err
	}
	diff, err := m.amount.Sub(subtrahend).Round(m.currency.precision, mode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: diff, currency: m.currency}, nil
}

// Multiply multiplies m by multiplier using RoundHalfUp (PHP: Money::multiply).
func (m Money) Multiply(multiplier Decimal) (Money, error) {
	return m.MultiplyWithMode(multiplier, RoundHalfUp)
}

// MultiplyWithMode multiplies m by multiplier and rounds to Currency().Precision()
// using mode (PHP: Money::multiply($multiplier, $roundingMode)).
func (m Money) MultiplyWithMode(multiplier Decimal, mode RoundingMode) (Money, error) {
	if err := m.assertValid(); err != nil {
		return Money{}, err
	}
	prod, err := m.amount.Mul(multiplier).Round(m.currency.precision, mode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: prod, currency: m.currency}, nil
}

// Divide divides m by divisor using RoundHalfUp (PHP: Money::divide).
func (m Money) Divide(divisor Decimal) (Money, error) {
	return m.DivideWithMode(divisor, RoundHalfUp)
}

// DivideWithMode divides m by divisor using exact rational division and rounds
// to Currency().Precision() using mode (PHP: Money::divide($divisor, $roundingMode)).
func (m Money) DivideWithMode(divisor Decimal, mode RoundingMode) (Money, error) {
	if err := m.assertValid(); err != nil {
		return Money{}, err
	}
	q, err := m.amount.DivRound(divisor, m.currency.precision, mode)
	if err != nil {
		return Money{}, err
	}
	return Money{amount: q, currency: m.currency}, nil
}

// Round rounds amount to m.Currency().Precision() using mode (PHP: Money::round).
func (m Money) Round(amount Decimal, mode RoundingMode) (Decimal, error) {
	if err := m.assertValid(); err != nil {
		return Decimal{}, err
	}
	return amount.Round(m.currency.precision, mode)
}

// Render formats m with Format() (PHP: Money::render).
func (m Money) Render() string {
	return m.Format()
}

// String implements fmt.Stringer, returning Render() (PHP: Money::__toString).
func (m Money) String() string {
	return m.Render()
}

// MoneyObject is the JSON/map shape returned by ToMap and MarshalJSON,
// matching PHP Money::toArray() / Money::toJson().
type MoneyObject struct {
	Amount   Decimal  `json:"amount"`
	Value    Decimal  `json:"value"`
	Currency Currency `json:"currency"`
}

// ToObject returns the structured representation matching PHP Money::toArray().
func (m Money) ToObject() (MoneyObject, error) {
	val, err := m.Value()
	if err != nil {
		return MoneyObject{}, err
	}
	return MoneyObject{
		Amount:   m.Amount(),
		Value:    val,
		Currency: m.currency,
	}, nil
}

// MarshalJSON encodes m as `{"amount":...,"value":...,"currency":{"CODE":{...}}}`
// matching PHP Money::toJson().
func (m Money) MarshalJSON() ([]byte, error) {
	obj, err := m.ToObject()
	if err != nil {
		return nil, err
	}
	return json.Marshal(obj)
}

// IsImmutable always reports true for immutable Money values (PHP: Money::isImmutable).
func (m Money) IsImmutable() bool { return true }

// IsMutable always reports false for immutable Money values (PHP: Money::isMutable).
func (m Money) IsMutable() bool { return false }

// Mutable returns a *MutableMoney copy whose arithmetic operations update in place
// (PHP: Money::mutable). The original Money value is never modified.
func (m Money) Mutable() *MutableMoney {
	return &MutableMoney{money: m}
}

// MutableMoney provides opt-in in-place arithmetic matching PHP Money::mutable().
// Call Immutable() to obtain an immutable Money snapshot.
type MutableMoney struct {
	money Money
}

// Immutable returns an immutable Money copy of mm's current value (PHP: Money::immutable).
func (mm *MutableMoney) Immutable() Money {
	if mm == nil {
		return Money{}
	}
	return mm.money
}

// IsMutable reports true (PHP: Money::isMutable).
func (mm *MutableMoney) IsMutable() bool { return mm != nil }

// IsImmutable reports false (PHP: Money::isImmutable).
func (mm *MutableMoney) IsImmutable() bool { return mm == nil }

// Add adds other to mm in place using mode (defaults to RoundHalfUp when omitted).
func (mm *MutableMoney) Add(other Money, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.AddWithMode(other, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// AddDecimal adds a raw minor-unit Decimal delta to mm in place using mode
// (defaults to RoundHalfUp when omitted).
func (mm *MutableMoney) AddDecimal(addend Decimal, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.AddDecimal(addend, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// Subtract subtracts other from mm in place using mode (defaults to RoundHalfUp).
func (mm *MutableMoney) Subtract(other Money, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.SubtractWithMode(other, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// SubtractDecimal subtracts a raw minor-unit Decimal delta from mm in place using
// mode (defaults to RoundHalfUp when omitted).
func (mm *MutableMoney) SubtractDecimal(subtrahend Decimal, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.SubtractDecimal(subtrahend, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// Multiply multiplies mm in place using mode (defaults to RoundHalfUp).
func (mm *MutableMoney) Multiply(multiplier Decimal, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.MultiplyWithMode(multiplier, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// Divide divides mm in place using mode (defaults to RoundHalfUp).
func (mm *MutableMoney) Divide(divisor Decimal, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.DivideWithMode(divisor, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

// Convert converts mm in place to target currency using ratio and mode (defaults to RoundHalfUp).
func (mm *MutableMoney) Convert(target Currency, ratio Decimal, modes ...RoundingMode) (*MutableMoney, error) {
	mode := RoundHalfUp
	if len(modes) > 0 {
		mode = modes[0]
	}
	next, err := mm.money.ConvertWithMode(target, ratio, mode)
	if err != nil {
		return nil, err
	}
	mm.money = next
	return mm, nil
}

func (m Money) assertValid() error {
	if !m.currency.Valid() {
		return fmt.Errorf("%w: zero or invalid currency", ErrInvalidCurrency)
	}
	return nil
}

func (m Money) assertSameCurrency(other Money) error {
	if err := m.assertValid(); err != nil {
		return err
	}
	if err := other.assertValid(); err != nil {
		return err
	}
	if !m.IsSameCurrency(other) {
		return fmt.Errorf("%w: %q and %q", ErrCurrencyMismatch, m.currency.Render(), other.currency.Render())
	}
	return nil
}
