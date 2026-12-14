package money

import (
	"encoding/json"
	"fmt"
	"maps"
	"slices"
	"strings"
	"sync"
)

// Currency holds immutable ISO 4217 metadata and formatting attributes for a
// single currency (PHP equivalent: Akaunting\Money\Currency).
type Currency struct {
	code               string
	name               string
	numericCode        int
	rate               Decimal
	precision          int
	subunit            int
	symbol             string
	symbolFirst        bool
	decimalMark        string
	thousandsSeparator string
}

// CurrencySpec defines the attributes of a currency when constructing a custom
// Currency or Registry. Rate defaults to 1 when zero/unset, matching PHP.
type CurrencySpec struct {
	Code               string
	Name               string
	NumericCode        int
	Rate               Decimal
	Precision          int
	Subunit            int
	Symbol             string
	SymbolFirst        bool
	DecimalMark        string
	ThousandsSeparator string
}

// NewCurrencySpec validates spec and returns an immutable Currency.
func NewCurrencySpec(spec CurrencySpec) (Currency, error) {
	if len(spec.Code) > maxCurrencyCodeInputBytes {
		return Currency{}, fmt.Errorf("%w: currency code exceeds %d bytes", ErrLimitExceeded, maxCurrencyCodeInputBytes)
	}
	code := strings.ToUpper(strings.TrimSpace(spec.Code))
	if code == "" || len(code) > 16 {
		return Currency{}, fmt.Errorf("%w: currency code %q must be 1..16 characters", ErrInvalidCurrency, truncateDiag(spec.Code))
	}
	if len(spec.Name) > maxCurrencyNameBytes {
		return Currency{}, fmt.Errorf("%w: currency %q name exceeds %d bytes", ErrLimitExceeded, code, maxCurrencyNameBytes)
	}
	if len(spec.Symbol) > maxCurrencySymbolBytes {
		return Currency{}, fmt.Errorf("%w: currency %q symbol exceeds %d bytes", ErrLimitExceeded, code, maxCurrencySymbolBytes)
	}
	if len(spec.DecimalMark) > maxSeparatorBytes {
		return Currency{}, fmt.Errorf("%w: currency %q decimal mark exceeds %d bytes", ErrLimitExceeded, code, maxSeparatorBytes)
	}
	if len(spec.ThousandsSeparator) > maxSeparatorBytes {
		return Currency{}, fmt.Errorf("%w: currency %q thousands separator exceeds %d bytes", ErrLimitExceeded, code, maxSeparatorBytes)
	}
	if spec.Subunit <= 0 {
		return Currency{}, fmt.Errorf("%w: currency %q subunit must be positive, got %d", ErrInvalidCurrency, code, spec.Subunit)
	}
	if spec.Precision < 0 || spec.Precision > maxCurrencyScale {
		return Currency{}, fmt.Errorf("%w: currency %q precision %d out of range [0, %d]", ErrInvalidCurrency, code, spec.Precision, maxCurrencyScale)
	}
	rate := spec.Rate
	if rate.IsZero() {
		rate = DecimalFromInt(1)
	}
	if rate.IsNegative() {
		return Currency{}, fmt.Errorf("%w: currency %q rate must not be negative", ErrInvalidCurrency, code)
	}
	return Currency{
		code:               code,
		name:               spec.Name,
		numericCode:        spec.NumericCode,
		rate:               rate,
		precision:          spec.Precision,
		subunit:            spec.Subunit,
		symbol:             spec.Symbol,
		symbolFirst:        spec.SymbolFirst,
		decimalMark:        spec.DecimalMark,
		thousandsSeparator: spec.ThousandsSeparator,
	}, nil
}

// Valid reports whether c holds a valid currency definition (non-empty code,
// positive subunit, valid precision). Zero-value Currency{} is invalid.
func (c Currency) Valid() bool {
	return c.code != "" && c.subunit > 0 && c.precision >= 0 && c.precision <= maxCurrencyScale
}

// Code returns the uppercase ISO 4217 alphabetic code (PHP: Currency::getCurrency).
func (c Currency) Code() string { return c.code }

// Name returns the English currency name (PHP: Currency::getName).
func (c Currency) Name() string { return c.name }

// NumericCode returns the ISO 4217 numeric code (PHP: Currency::getCode).
func (c Currency) NumericCode() int { return c.numericCode }

// Rate returns the currency exchange rate, defaulting to 1 (PHP: Currency::getRate).
func (c Currency) Rate() Decimal {
	if c.rate.IsZero() {
		return DecimalFromInt(1)
	}
	return c.rate
}

// Precision returns the decimal precision (PHP: Currency::getPrecision).
func (c Currency) Precision() int { return c.precision }

// Subunit returns the number of minor units per major unit (PHP: Currency::getSubunit).
func (c Currency) Subunit() int { return c.subunit }

// Symbol returns the currency symbol (PHP: Currency::getSymbol).
func (c Currency) Symbol() string { return c.symbol }

// IsSymbolFirst reports whether the symbol precedes the formatted number
// (PHP: Currency::isSymbolFirst).
func (c Currency) IsSymbolFirst() bool { return c.symbolFirst }

// DecimalMark returns the decimal separator (PHP: Currency::getDecimalMark).
func (c Currency) DecimalMark() string { return c.decimalMark }

// ThousandsSeparator returns the thousands grouping separator
// (PHP: Currency::getThousandsSeparator).
func (c Currency) ThousandsSeparator() string { return c.thousandsSeparator }

// Prefix returns the symbol when SymbolFirst is true, or "" otherwise
// (PHP: Currency::getPrefix).
func (c Currency) Prefix() string {
	if !c.symbolFirst {
		return ""
	}
	return c.symbol
}

// Suffix returns " " + symbol when SymbolFirst is false, or "" otherwise
// (PHP: Currency::getSuffix).
func (c Currency) Suffix() string {
	if c.symbolFirst {
		return ""
	}
	return " " + c.symbol
}

// Equals reports whether c and other have the same currency code
// (PHP: Currency::equals).
func (c Currency) Equals(other Currency) bool {
	return c.code != "" && c.code == other.code
}

// Render formats the currency as "CODE (Name)" (PHP: Currency::render).
func (c Currency) Render() string {
	return c.code + " (" + c.name + ")"
}

// String implements fmt.Stringer, returning Render() (PHP: Currency::__toString).
func (c Currency) String() string {
	return c.Render()
}

// CurrencyDetails is the JSON/map representation of a currency's attributes
// matching PHP Currency::toArray() / Currency::toJson().
type CurrencyDetails struct {
	Name               string  `json:"name"`
	Code               int     `json:"code"`
	Rate               Decimal `json:"rate"`
	Precision          int     `json:"precision"`
	Subunit            int     `json:"subunit"`
	Symbol             string  `json:"symbol"`
	SymbolFirst        bool    `json:"symbol_first"`
	DecimalMark        string  `json:"decimal_mark"`
	ThousandsSeparator string  `json:"thousands_separator"`
	Prefix             string  `json:"prefix"`
	Suffix             string  `json:"suffix"`
}

// ToMap returns the currency's keyed attribute map matching PHP Currency::toArray().
func (c Currency) ToMap() map[string]CurrencyDetails {
	return map[string]CurrencyDetails{
		c.code: {
			Name:               c.name,
			Code:               c.numericCode,
			Rate:               c.Rate(),
			Precision:          c.precision,
			Subunit:            c.subunit,
			Symbol:             c.symbol,
			SymbolFirst:        c.symbolFirst,
			DecimalMark:        c.decimalMark,
			ThousandsSeparator: c.thousandsSeparator,
			Prefix:             c.Prefix(),
			Suffix:             c.Suffix(),
		},
	}
}

// MarshalJSON encodes c as `{"CODE": {...}}` matching PHP Currency::toJson().
func (c Currency) MarshalJSON() ([]byte, error) {
	if !c.Valid() {
		return nil, fmt.Errorf("%w: cannot marshal zero or invalid currency", ErrInvalidCurrency)
	}
	return json.Marshal(c.ToMap())
}

// Registry is an immutable, concurrency-safe lookup table of currencies
// (value-scoped Go replacement for PHP's static Currency::getCurrencies / setCurrencies).
type Registry struct {
	currencies map[string]Currency
	codes      []string
}

var defaultRegistryOnce = sync.OnceValue(func() *Registry {
	m := make(map[string]Currency, len(defaultCurrencySpecs))
	codes := make([]string, 0, len(defaultCurrencySpecs))
	for _, spec := range defaultCurrencySpecs {
		c := Currency{
			code:               spec.code,
			name:               spec.name,
			numericCode:        spec.numericCode,
			rate:               DecimalFromInt(1),
			precision:          spec.precision,
			subunit:            spec.subunit,
			symbol:             spec.symbol,
			symbolFirst:        spec.symbolFirst,
			decimalMark:        spec.decimalMark,
			thousandsSeparator: spec.thousandsSeparator,
		}
		m[spec.code] = c
		codes = append(codes, spec.code)
	}
	slices.Sort(codes)
	return &Registry{currencies: m, codes: codes}
})

// DefaultRegistry returns a fresh Registry handle over the built-in 171
// ISO 4217 currencies from akaunting/laravel-money v6.1.0. Replacing the
// returned struct through its pointer cannot affect other callers.
func DefaultRegistry() *Registry {
	base := defaultRegistryOnce()
	return &Registry{currencies: base.currencies, codes: base.codes}
}

// Snapshot returns an independent Registry handle sharing r's immutable backing
// maps, so callers cannot replace r through the returned pointer.
func (r *Registry) Snapshot() *Registry {
	if r == nil {
		return nil
	}
	return &Registry{currencies: r.currencies, codes: r.codes}
}

// NewRegistry constructs an immutable Registry from specs. Keys in specs are
// normalized to trimmed uppercase; every entry is validated.
func NewRegistry(specs map[string]CurrencySpec) (*Registry, error) {
	m := make(map[string]Currency, len(specs))
	codes := make([]string, 0, len(specs))
	for key, spec := range specs {
		if spec.Code == "" {
			spec.Code = key
		}
		c, err := NewCurrencySpec(spec)
		if err != nil {
			return nil, err
		}
		if _, dup := m[c.code]; dup {
			return nil, fmt.Errorf("%w: duplicate currency code %q", ErrInvalidCurrency, c.code)
		}
		m[c.code] = c
		codes = append(codes, c.code)
	}
	slices.Sort(codes)
	return &Registry{currencies: m, codes: codes}, nil
}

// NewRegistryFromCurrencies constructs an immutable Registry from validated Currency values.
func NewRegistryFromCurrencies(currencies map[string]Currency) (*Registry, error) {
	m := make(map[string]Currency, len(currencies))
	codes := make([]string, 0, len(currencies))
	for key, c := range currencies {
		if !c.Valid() {
			return nil, fmt.Errorf("%w: invalid currency entry %q", ErrInvalidCurrency, key)
		}
		if _, dup := m[c.code]; dup {
			return nil, fmt.Errorf("%w: duplicate currency code %q", ErrInvalidCurrency, c.code)
		}
		m[c.code] = c
		codes = append(codes, c.code)
	}
	slices.Sort(codes)
	return &Registry{currencies: m, codes: codes}, nil
}

// Lookup looks up a currency by code after trimming whitespace and uppercasing
// ASCII characters (PHP: new Currency($code)). Returns ErrInvalidCurrency if unknown
// or ErrLimitExceeded if code exceeds 64 bytes.
func (r *Registry) Lookup(code string) (Currency, error) {
	if len(code) > maxCurrencyCodeInputBytes {
		return Currency{}, fmt.Errorf("%w: currency code exceeds %d bytes", ErrLimitExceeded, maxCurrencyCodeInputBytes)
	}
	if r == nil {
		return Currency{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, truncateDiag(code))
	}
	normalized := strings.ToUpper(strings.TrimSpace(code))
	c, ok := r.currencies[normalized]
	if !ok {
		return Currency{}, fmt.Errorf("%w: %q", ErrInvalidCurrency, truncateDiag(normalized))
	}
	return c, nil
}

func truncateDiag(s string) string {
	const maxDiag = 32
	if len(s) <= maxDiag {
		return s
	}
	return s[:maxDiag] + "..."
}

// Contains reports whether code exists in the registry using case-insensitive
// uppercase matching (PHP: Akaunting\Money\Rules\CurrencyRule::passes).
func (r *Registry) Contains(code string) bool {
	if r == nil {
		return false
	}
	_, ok := r.currencies[strings.ToUpper(code)]
	return ok
}

// ContainsExact reports whether code exists in the registry using exact
// case-sensitive matching (PHP: Validator::extend('currency_code', ...)).
func (r *Registry) ContainsExact(code string) bool {
	if r == nil {
		return false
	}
	_, ok := r.currencies[code]
	return ok
}

// Len returns the number of registered currencies.
func (r *Registry) Len() int {
	if r == nil {
		return 0
	}
	return len(r.currencies)
}

// Codes returns a sorted copy of all registered currency codes.
func (r *Registry) Codes() []string {
	if r == nil {
		return nil
	}
	return slices.Clone(r.codes)
}

// All returns a cloned map of all currencies in r (PHP: Currency::getCurrencies).
func (r *Registry) All() map[string]Currency {
	if r == nil {
		return map[string]Currency{}
	}
	return maps.Clone(r.currencies)
}

// NewCurrency looks up a currency in DefaultRegistry (PHP: new Currency($code)).
func NewCurrency(code string) (Currency, error) {
	return DefaultRegistry().Lookup(code)
}

// MustCurrency looks up a currency in DefaultRegistry and panics if unknown.
func MustCurrency(code string) Currency {
	c, err := NewCurrency(code)
	if err != nil {
		panic(err)
	}
	return c
}

// DefaultCurrencies returns a copy of all 171 default ISO 4217 currencies.
func DefaultCurrencies() map[string]Currency {
	return DefaultRegistry().All()
}
