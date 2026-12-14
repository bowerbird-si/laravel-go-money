package money

import (
	"bytes"
	"database/sql/driver"
	"encoding/json"
	"fmt"
	"io"
)

// MoneyCast implements database/sql.Scanner and database/sql/driver.Valuer for
// Money values stored as JSON strings `{"amount":...,"currency":"USD"}`,
// matching PHP Akaunting\Money\Casts\MoneyCast.
type MoneyCast struct {
	Money    Money
	Registry *Registry
}

// Value encodes mc.Money as a JSON string `{"amount":...,"currency":"CODE"}`
// matching PHP MoneyCast::set.
func (mc MoneyCast) Value() (driver.Value, error) {
	return EncodeMoneyCast(mc.Money)
}

// Scan decodes a JSON string or []byte database value into mc.Money matching
// PHP MoneyCast::get. Non-string values, invalid JSON, missing keys, or unknown
// currencies return ErrUnexpectedValue (or ErrInvalidCurrency / ErrUnexpectedAmount).
func (mc *MoneyCast) Scan(src any) error {
	if mc == nil {
		return fmt.Errorf("%w: nil MoneyCast receiver", ErrUnexpectedValue)
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("%w: expected string JSON payload, got %T", ErrUnexpectedValue, src)
	}
	reg := mc.Registry
	if reg == nil {
		reg = DefaultRegistry()
	}
	m, err := DecodeMoneyCast(raw, reg)
	if err != nil {
		return err
	}
	mc.Money = m
	return nil
}

// EncodeMoneyCast serializes m to `{"amount":<exact>,"currency":"<CODE>"}`
// matching PHP MoneyCast::set.
func EncodeMoneyCast(m Money) (string, error) {
	if err := m.assertValid(); err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnexpectedValue, err)
	}
	payload := struct {
		Amount   Decimal `json:"amount"`
		Currency string  `json:"currency"`
	}{
		Amount:   m.Amount(),
		Currency: m.Currency().Code(),
	}
	b, err := json.Marshal(payload)
	if err != nil {
		return "", fmt.Errorf("%w: %v", ErrUnexpectedValue, err)
	}
	return string(b), nil
}

// DecodeMoneyCast decodes a JSON string `{"amount":...,"currency":"..."}` using
// reg (or DefaultRegistry when reg is nil), matching PHP MoneyCast::get.
func DecodeMoneyCast(raw string, reg *Registry) (Money, error) {
	if len(raw) > maxInputBytes*4 {
		return Money{}, fmt.Errorf("%w: cast payload exceeds limit", ErrLimitExceeded)
	}
	if reg == nil {
		reg = DefaultRegistry()
	}

	dec := json.NewDecoder(bytes.NewBufferString(raw))
	dec.UseNumber()

	var obj map[string]json.RawMessage
	if err := dec.Decode(&obj); err != nil {
		return Money{}, fmt.Errorf("%w: invalid JSON: %v", ErrUnexpectedValue, err)
	}
	// Reject trailing tokens after the JSON object.
	var trailing any
	if err := dec.Decode(&trailing); err != io.EOF {
		return Money{}, fmt.Errorf("%w: trailing JSON data", ErrUnexpectedValue)
	}

	amountRaw, hasAmount := obj["amount"]
	currencyRaw, hasCurrency := obj["currency"]
	if !hasAmount || !hasCurrency {
		return Money{}, fmt.Errorf("%w: JSON payload must contain \"amount\" and \"currency\"", ErrUnexpectedValue)
	}

	var code string
	if err := json.Unmarshal(currencyRaw, &code); err != nil {
		return Money{}, fmt.Errorf("%w: currency must be a string", ErrUnexpectedValue)
	}
	c, err := reg.Lookup(code)
	if err != nil {
		return Money{}, err
	}

	trimmedAmt := bytes.TrimSpace(amountRaw)
	if len(trimmedAmt) == 0 || bytes.Equal(trimmedAmt, []byte("null")) {
		return Money{}, fmt.Errorf("%w: amount must not be null", ErrUnexpectedValue)
	}
	if trimmedAmt[0] == '"' {
		var amtStr string
		if err := json.Unmarshal(trimmedAmt, &amtStr); err != nil {
			return Money{}, fmt.Errorf("%w: invalid amount string", ErrUnexpectedValue)
		}
		return Parse(amtStr, c, false)
	}
	var amtDec Decimal
	if err := amtDec.UnmarshalJSON(trimmedAmt); err != nil {
		return Money{}, err
	}
	return FromDecimal(amtDec, c, false)
}

// CurrencyCast implements database/sql.Scanner and database/sql/driver.Valuer
// for Currency values stored as ISO 4217 code strings ("USD"), matching PHP
// Akaunting\Money\Casts\CurrencyCast.
type CurrencyCast struct {
	Currency Currency
	Registry *Registry
}

// Value returns the uppercase currency code string (PHP: CurrencyCast::set).
func (cc CurrencyCast) Value() (driver.Value, error) {
	return EncodeCurrencyCast(cc.Currency)
}

// Scan decodes a currency code string or []byte into cc.Currency
// (PHP: CurrencyCast::get).
func (cc *CurrencyCast) Scan(src any) error {
	if cc == nil {
		return fmt.Errorf("%w: nil CurrencyCast receiver", ErrUnexpectedValue)
	}
	var raw string
	switch v := src.(type) {
	case string:
		raw = v
	case []byte:
		raw = string(v)
	default:
		return fmt.Errorf("%w: expected string currency code, got %T", ErrUnexpectedValue, src)
	}
	reg := cc.Registry
	if reg == nil {
		reg = DefaultRegistry()
	}
	c, err := DecodeCurrencyCast(raw, reg)
	if err != nil {
		return err
	}
	cc.Currency = c
	return nil
}

// EncodeCurrencyCast validates c and returns its code string (PHP: CurrencyCast::set).
func EncodeCurrencyCast(c Currency) (string, error) {
	if !c.Valid() {
		return "", fmt.Errorf("%w: invalid currency", ErrUnexpectedValue)
	}
	return c.Code(), nil
}

// DecodeCurrencyCast looks up raw in reg (or DefaultRegistry when reg is nil)
// matching PHP CurrencyCast::get.
func DecodeCurrencyCast(raw string, reg *Registry) (Currency, error) {
	if reg == nil {
		reg = DefaultRegistry()
	}
	return reg.Lookup(raw)
}
