package money

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"math/big"
	"strconv"
	"strings"
)

const (
	// Safety bounds against CPU/memory exhaustion from untrusted inputs.
	maxInputBytes             = 1024
	maxCastPayloadBytes       = 4096
	maxCurrencyCodeInputBytes = 64
	maxLocaleBytes            = 64
	maxLocaleSubtags          = 8
	maxCurrencyNameBytes      = 128
	maxCurrencySymbolBytes    = 32
	maxSeparatorBytes         = 16
	maxFormattedBytes         = 4096
	maxDecimalDigits          = 512
	maxDecimalScale           = 1000
	maxRoundingPlaces         = 100
	maxCurrencyScale          = 18
	maxAllocationRatios       = 100_000
)

var (
	bigZero = big.NewInt(0)
	bigOne  = big.NewInt(1)
	bigTwo  = big.NewInt(2)
	bigTen  = big.NewInt(10)
)

// Decimal is an exact, immutable arbitrary-precision base-10 number represented
// as coeff * 10^(-scale) with scale >= 0. Its zero value represents 0.
//
// Decimal never uses float64 for storage, parsing, arithmetic, or rounding.
type Decimal struct {
	coeff *big.Int
	scale int
}

// DecimalFromInt returns an exact Decimal for an integer value.
func DecimalFromInt(n int64) Decimal {
	if n == 0 {
		return Decimal{}
	}
	return Decimal{coeff: big.NewInt(n), scale: 0}
}

// DecimalFromBigInt returns an exact Decimal for a *big.Int value (cloned).
func DecimalFromBigInt(n *big.Int) Decimal {
	if n == nil || n.Sign() == 0 {
		return Decimal{}
	}
	return Decimal{coeff: new(big.Int).Set(n), scale: 0}
}

// DecimalFromParts constructs an exact Decimal representing unscaled * 10^(-scale).
// Negative scale scales the integer upward by 10^(-scale).
func DecimalFromParts(unscaled *big.Int, scale int) (Decimal, error) {
	if scale > maxDecimalScale || scale < -maxDecimalScale {
		return Decimal{}, fmt.Errorf("%w: decimal scale %d out of bounds", ErrLimitExceeded, scale)
	}
	if unscaled == nil || unscaled.Sign() == 0 {
		return Decimal{}, nil
	}
	c := new(big.Int).Set(unscaled)
	if scale < 0 {
		pow := pow10(-scale)
		c.Mul(c, pow)
		scale = 0
	}
	if decimalDigitLen(c) > maxDecimalDigits {
		return Decimal{}, fmt.Errorf("%w: decimal exceeds %d digits", ErrLimitExceeded, maxDecimalDigits)
	}
	return normalizeDecimal(c, scale), nil
}

// ParseDecimal parses an exact base-10 decimal string such as "100", "-12.345",
// "+0.50", or scientific notation like "1.5e-2". Leading and trailing ASCII
// whitespace is rejected so callers control normalization explicitly.
func ParseDecimal(s string) (Decimal, error) {
	if len(s) == 0 {
		return Decimal{}, fmt.Errorf("%w: empty decimal string", ErrUnexpectedAmount)
	}
	if len(s) > maxInputBytes {
		return Decimal{}, fmt.Errorf("%w: decimal input exceeds %d bytes", ErrLimitExceeded, maxInputBytes)
	}

	raw := s
	neg := false
	switch raw[0] {
	case '+':
		raw = raw[1:]
	case '-':
		neg = true
		raw = raw[1:]
	}
	if len(raw) == 0 {
		return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
	}

	// Optional exponent part (e.g. 1.5e2 or 1E-3).
	exp := 0
	if idx := strings.IndexAny(raw, "eE"); idx >= 0 {
		expPart := raw[idx+1:]
		raw = raw[:idx]
		if len(expPart) == 0 {
			return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
		}
		expVal, err := strconv.Atoi(expPart)
		if err != nil {
			return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
		}
		if expVal > maxDecimalScale || expVal < -maxDecimalScale {
			return Decimal{}, fmt.Errorf("%w: exponent %d out of bounds", ErrLimitExceeded, expVal)
		}
		exp = expVal
	}

	intPart := raw
	fracPart := ""
	if dot := strings.IndexByte(raw, '.'); dot >= 0 {
		if strings.IndexByte(raw[dot+1:], '.') >= 0 {
			return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
		}
		intPart = raw[:dot]
		fracPart = raw[dot+1:]
	}

	if len(intPart) == 0 && len(fracPart) == 0 {
		return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
	}
	for i := 0; i < len(intPart); i++ {
		if intPart[i] < '0' || intPart[i] > '9' {
			return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
		}
	}
	for i := 0; i < len(fracPart); i++ {
		if fracPart[i] < '0' || fracPart[i] > '9' {
			return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
		}
	}

	digits := strings.TrimLeft(intPart+fracPart, "0")
	if digits == "" {
		return Decimal{}, nil
	}
	if len(digits) > maxDecimalDigits {
		return Decimal{}, fmt.Errorf("%w: decimal exceeds %d digits", ErrLimitExceeded, maxDecimalDigits)
	}

	scale := len(fracPart) - exp
	if scale > maxDecimalScale || scale < -maxDecimalScale {
		return Decimal{}, fmt.Errorf("%w: effective decimal scale %d out of bounds", ErrLimitExceeded, scale)
	}

	c, ok := new(big.Int).SetString(digits, 10)
	if !ok {
		return Decimal{}, fmt.Errorf("%w: %q", ErrUnexpectedAmount, s)
	}
	if scale < 0 {
		if len(digits)+(-scale) > maxDecimalDigits {
			return Decimal{}, fmt.Errorf("%w: expanded integer exceeds %d digits", ErrLimitExceeded, maxDecimalDigits)
		}
		c.Mul(c, pow10(-scale))
		scale = 0
	}
	if neg {
		c.Neg(c)
	}
	return normalizeDecimal(c, scale), nil
}

// MustDecimal parses s with ParseDecimal and panics on error. Intended for tests
// and package-level constants.
func MustDecimal(s string) Decimal {
	d, err := ParseDecimal(s)
	if err != nil {
		panic(err)
	}
	return d
}

// IsZero reports whether d == 0.
func (d Decimal) IsZero() bool {
	return d.coeff == nil || d.coeff.Sign() == 0
}

// Sign returns -1 if d < 0, 0 if d == 0, and +1 if d > 0.
func (d Decimal) Sign() int {
	if d.coeff == nil {
		return 0
	}
	return d.coeff.Sign()
}

// IsPositive reports whether d > 0.
func (d Decimal) IsPositive() bool { return d.Sign() > 0 }

// IsNegative reports whether d < 0.
func (d Decimal) IsNegative() bool { return d.Sign() < 0 }

// Scale returns the number of digits after the decimal point in normalized form.
func (d Decimal) Scale() int {
	if d.IsZero() {
		return 0
	}
	return d.scale
}

// IsInt reports whether d has no fractional part.
func (d Decimal) IsInt() bool {
	return d.Scale() == 0
}

// Int64 returns the exact int64 value of d when d is an integer that fits in int64.
func (d Decimal) Int64() (int64, bool) {
	if d.IsZero() {
		return 0, true
	}
	if d.scale != 0 || !d.coeff.IsInt64() {
		return 0, false
	}
	return d.coeff.Int64(), true
}

// Abs returns |d|.
func (d Decimal) Abs() Decimal {
	if d.IsZero() || d.Sign() > 0 {
		return d.clone()
	}
	return Decimal{coeff: new(big.Int).Abs(d.coeff), scale: d.scale}
}

// Neg returns -d.
func (d Decimal) Neg() Decimal {
	if d.IsZero() {
		return Decimal{}
	}
	return Decimal{coeff: new(big.Int).Neg(d.coeff), scale: d.scale}
}

// Cmp compares d and other, returning -1, 0, or +1.
func (d Decimal) Cmp(other Decimal) int {
	a, b := alignScales(d, other)
	return a.Cmp(b)
}

// Equal reports whether d and other represent the same exact numeric value.
func (d Decimal) Equal(other Decimal) bool {
	return d.Cmp(other) == 0
}

// Add returns the exact sum d + other.
func (d Decimal) Add(other Decimal) Decimal {
	if d.IsZero() {
		return other.clone()
	}
	if other.IsZero() {
		return d.clone()
	}
	a, b := alignScales(d, other)
	scale := max(d.scale, other.scale)
	return normalizeDecimal(new(big.Int).Add(a, b), scale)
}

// Sub returns the exact difference d - other.
func (d Decimal) Sub(other Decimal) Decimal {
	if other.IsZero() {
		return d.clone()
	}
	if d.IsZero() {
		return other.Neg()
	}
	a, b := alignScales(d, other)
	scale := max(d.scale, other.scale)
	return normalizeDecimal(new(big.Int).Sub(a, b), scale)
}

// Mul returns the exact product d * other.
func (d Decimal) Mul(other Decimal) Decimal {
	if d.IsZero() || other.IsZero() {
		return Decimal{}
	}
	c := new(big.Int).Mul(d.coeff, other.coeff)
	return normalizeDecimal(c, d.scale+other.scale)
}

// DivRound computes d / other using exact rational arithmetic and rounds the
// result to precision decimal places using mode.
func (d Decimal) DivRound(other Decimal, precision int, mode RoundingMode) (Decimal, error) {
	if !mode.Valid() {
		return Decimal{}, fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
	}
	if other.IsZero() {
		return Decimal{}, ErrDivisionByZero
	}
	if precision < -maxRoundingPlaces || precision > maxRoundingPlaces {
		return Decimal{}, fmt.Errorf("%w: rounding precision %d out of bounds", ErrLimitExceeded, precision)
	}
	if d.IsZero() {
		return Decimal{}, nil
	}
	r := new(big.Rat).Quo(d.toRat(), other.toRat())
	return roundRat(r, precision, mode)
}

// Round rounds d to precision decimal places using the explicit PHP rounding mode.
func (d Decimal) Round(precision int, mode RoundingMode) (Decimal, error) {
	if !mode.Valid() {
		return Decimal{}, fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
	}
	if precision < -maxRoundingPlaces || precision > maxRoundingPlaces {
		return Decimal{}, fmt.Errorf("%w: rounding precision %d out of bounds", ErrLimitExceeded, precision)
	}
	if d.IsZero() {
		return Decimal{}, nil
	}
	if precision >= 0 && d.scale <= precision {
		return d.clone(), nil
	}
	return roundRat(d.toRat(), precision, mode)
}

// Floor returns the greatest integer less than or equal to d (toward -infinity).
func (d Decimal) Floor() *big.Int {
	if d.IsZero() {
		return big.NewInt(0)
	}
	if d.scale == 0 {
		return new(big.Int).Set(d.coeff)
	}
	den := pow10(d.scale)
	q, r := new(big.Int).QuoRem(d.coeff, den, new(big.Int))
	// Go QuoRem truncates toward zero; adjust negative non-exact quotients down by 1.
	if r.Sign() < 0 {
		q.Sub(q, bigOne)
	}
	return q
}

// String returns the canonical normalized base-10 representation (no trailing
// fractional zeros, no negative zero).
func (d Decimal) String() string {
	if d.IsZero() {
		return "0"
	}
	neg := d.coeff.Sign() < 0
	absDigits := new(big.Int).Abs(d.coeff).String()
	if d.scale == 0 {
		if neg {
			return "-" + absDigits
		}
		return absDigits
	}
	var b strings.Builder
	if neg {
		b.WriteByte('-')
	}
	if len(absDigits) <= d.scale {
		b.WriteString("0.")
		b.WriteString(strings.Repeat("0", d.scale-len(absDigits)))
		b.WriteString(absDigits)
	} else {
		split := len(absDigits) - d.scale
		b.WriteString(absDigits[:split])
		b.WriteByte('.')
		b.WriteString(absDigits[split:])
	}
	return b.String()
}

// FixedParts returns the sign, whole integer digits, and exact fractional digits
// padded or truncated after rounding to precision (clamped to [0, 100]) using RoundHalfUp.
func (d Decimal) FixedParts(precision int) (negative bool, whole string, frac string) {
	if precision < 0 {
		precision = 0
	} else if precision > maxRoundingPlaces {
		precision = maxRoundingPlaces
	}
	rounded, err := d.Round(precision, RoundHalfUp)
	if err != nil {
		rounded = d
	}
	if rounded.IsZero() {
		if precision == 0 {
			return false, "0", ""
		}
		return false, "0", strings.Repeat("0", precision)
	}
	negative = rounded.Sign() < 0
	absDigits := new(big.Int).Abs(rounded.coeff).String()
	if rounded.scale == 0 {
		whole = absDigits
		if precision > 0 {
			frac = strings.Repeat("0", precision)
		}
		return negative, whole, frac
	}
	if len(absDigits) <= rounded.scale {
		whole = "0"
		frac = strings.Repeat("0", rounded.scale-len(absDigits)) + absDigits
	} else {
		split := len(absDigits) - rounded.scale
		whole = absDigits[:split]
		frac = absDigits[split:]
	}
	if len(frac) < precision {
		frac += strings.Repeat("0", precision-len(frac))
	} else if len(frac) > precision {
		frac = frac[:precision]
	}
	return negative, whole, frac
}

// MarshalJSON encodes d as an exact JSON number without float64 conversion.
func (d Decimal) MarshalJSON() ([]byte, error) {
	return []byte(d.String()), nil
}

// UnmarshalJSON decodes a JSON number or quoted decimal string into d without
// passing through float64.
func (d *Decimal) UnmarshalJSON(data []byte) error {
	if len(data) > maxInputBytes {
		return fmt.Errorf("%w: decimal JSON input exceeds %d bytes", ErrLimitExceeded, maxInputBytes)
	}
	trimmed := bytes.TrimSpace(data)
	if len(trimmed) == 0 || bytes.Equal(trimmed, []byte("null")) {
		return fmt.Errorf("%w: null or empty decimal", ErrUnexpectedAmount)
	}
	var s string
	if trimmed[0] == '"' {
		if err := json.Unmarshal(trimmed, &s); err != nil {
			return fmt.Errorf("%w: %v", ErrUnexpectedAmount, err)
		}
	} else {
		dec := json.NewDecoder(bytes.NewReader(trimmed))
		dec.UseNumber()
		var num json.Number
		if err := dec.Decode(&num); err != nil {
			return fmt.Errorf("%w: %v", ErrUnexpectedAmount, err)
		}
		var trailing any
		if err := dec.Decode(&trailing); err != io.EOF {
			return fmt.Errorf("%w: trailing JSON data", ErrUnexpectedAmount)
		}
		s = num.String()
	}
	parsed, err := ParseDecimal(s)
	if err != nil {
		return err
	}
	*d = parsed
	return nil
}

func (d Decimal) clone() Decimal {
	if d.IsZero() {
		return Decimal{}
	}
	return Decimal{coeff: new(big.Int).Set(d.coeff), scale: d.scale}
}

func (d Decimal) toRat() *big.Rat {
	if d.IsZero() {
		return new(big.Rat)
	}
	if d.scale == 0 {
		return new(big.Rat).SetInt(d.coeff)
	}
	return new(big.Rat).SetFrac(d.coeff, pow10(d.scale))
}

func alignScales(a, b Decimal) (*big.Int, *big.Int) {
	ca := bigZero
	if a.coeff != nil {
		ca = a.coeff
	}
	cb := bigZero
	if b.coeff != nil {
		cb = b.coeff
	}
	if a.scale == b.scale {
		return ca, cb
	}
	if a.scale < b.scale {
		return new(big.Int).Mul(ca, pow10(b.scale-a.scale)), cb
	}
	return ca, new(big.Int).Mul(cb, pow10(a.scale-b.scale))
}

func normalizeDecimal(c *big.Int, scale int) Decimal {
	if c == nil || c.Sign() == 0 {
		return Decimal{}
	}
	out := new(big.Int).Set(c)
	rem := new(big.Int)
	for scale > 0 {
		q, _ := new(big.Int).QuoRem(out, bigTen, rem)
		if rem.Sign() != 0 {
			break
		}
		out = q
		scale--
	}
	return Decimal{coeff: out, scale: scale}
}

// roundRat rounds an exact rational number r to precision decimal places using mode.
func roundRat(r *big.Rat, precision int, mode RoundingMode) (Decimal, error) {
	if !mode.Valid() {
		return Decimal{}, fmt.Errorf("%w: rounding mode should be 1 | 2 | 3 | 4", ErrInvalidRoundingMode)
	}
	if precision < -maxRoundingPlaces || precision > maxRoundingPlaces {
		return Decimal{}, fmt.Errorf("%w: rounding precision %d out of bounds", ErrLimitExceeded, precision)
	}
	if r == nil || r.Sign() == 0 {
		return Decimal{}, nil
	}

	neg := r.Sign() < 0
	num := new(big.Int).Abs(r.Num())
	den := new(big.Int).Set(r.Denom())

	if precision > 0 {
		num.Mul(num, pow10(precision))
	} else if precision < 0 {
		den.Mul(den, pow10(-precision))
	}

	q, rem := new(big.Int).QuoRem(num, den, new(big.Int))
	if rem.Sign() > 0 {
		twiceRem := new(big.Int).Mul(rem, bigTwo)
		cmp := twiceRem.Cmp(den)
		roundUp := false
		switch {
		case cmp > 0:
			roundUp = true
		case cmp == 0:
			switch mode {
			case RoundHalfUp:
				roundUp = true
			case RoundHalfDown:
				roundUp = false
			case RoundHalfEven:
				roundUp = q.Bit(0) == 1
			case RoundHalfOdd:
				roundUp = q.Bit(0) == 0
			}
		}
		if roundUp {
			q.Add(q, bigOne)
		}
	}

	if q.Sign() == 0 {
		return Decimal{}, nil
	}
	if neg {
		q.Neg(q)
	}
	if precision >= 0 {
		return normalizeDecimal(q, precision), nil
	}
	q.Mul(q, pow10(-precision))
	return Decimal{coeff: q, scale: 0}, nil
}

// floorRat returns floor(r) toward -infinity as an exact *big.Int.
func floorRat(r *big.Rat) *big.Int {
	if r == nil || r.Sign() == 0 {
		return big.NewInt(0)
	}
	q, rem := new(big.Int).QuoRem(r.Num(), r.Denom(), new(big.Int))
	if rem.Sign() < 0 {
		q.Sub(q, bigOne)
	}
	return q
}

func pow10(n int) *big.Int {
	if n <= 0 {
		return big.NewInt(1)
	}
	return new(big.Int).Exp(bigTen, big.NewInt(int64(n)), nil)
}

func decimalDigitLen(n *big.Int) int {
	if n == nil || n.Sign() == 0 {
		return 1
	}
	return len(new(big.Int).Abs(n).String())
}
