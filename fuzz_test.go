package money_test

import (
	"testing"

	"github.com/bowerbird-si/laravel-go-money"
)

func FuzzParseDecimal(f *testing.F) {
	for _, seed := range []string{
		"", "0", "-0", "+123.45", "-999999999999999999.99", "1e2", "1.5E-4",
		"1e9999999", "abc", "..1", "1.2.3", "+-", "0.0000000000000000001",
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, input string) {
		d, err := money.ParseDecimal(input)
		if err != nil {
			return
		}
		// Normalized round-trip must succeed without panicking.
		s := d.String()
		d2, err := money.ParseDecimal(s)
		if err != nil {
			t.Fatalf("round-trip ParseDecimal(%q) failed: %v", s, err)
		}
		if !d.Equal(d2) {
			t.Fatalf("round-trip mismatch: %s != %s", d, d2)
		}
	})
}

func FuzzParseMoney(f *testing.F) {
	for _, seed := range []string{
		"$1,234.56", "€1.234,56", "-$0.40", "100", "1000.213", "foo", "phpinfo",
		"+500", "₺1.548,48", "100 Fr", "0", "-0.0001", "99999999999999999999999",
	} {
		f.Add(seed, "USD", false)
		f.Add(seed, "EUR", true)
	}
	f.Fuzz(func(t *testing.T, raw string, code string, convert bool) {
		c, err := money.NewCurrency(code)
		if err != nil {
			c = money.MustCurrency("USD")
		}
		m, err := money.Parse(raw, c, convert)
		if err != nil {
			return
		}
		_ = m.Format()
		_ = m.FormatSimple()
		_ = m.FormatWithoutZeroes()
		_, _ = m.Value()
	})
}

func FuzzMoneyCastUnmarshal(f *testing.F) {
	for _, seed := range []string{
		`{"amount":1000,"currency":"USD"}`,
		`{"amount":"100.50","currency":"EUR"}`,
		`{"amount":-50,"currency":"JPY"}`,
		`{"key":"value"}`,
		`{"amount":null,"currency":"USD"}`,
		`{"amount":100,"currency":"UNKNOWN"}`,
		`not json`,
		`{}`,
		`{"amount":1,"currency":"USD"}{"extra":true}`,
	} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, raw string) {
		m, err := money.DecodeMoneyCast(raw, nil)
		if err != nil {
			return
		}
		enc, err := money.EncodeMoneyCast(m)
		if err != nil {
			t.Fatalf("EncodeMoneyCast failed for decoded value: %v", err)
		}
		m2, err := money.DecodeMoneyCast(enc, nil)
		if err != nil {
			t.Fatalf("DecodeMoneyCast round-trip failed for %q: %v", enc, err)
		}
		eq, err := m.Equals(m2)
		if err != nil || !eq {
			t.Fatalf("cast round-trip mismatch: %v vs %v (err=%v)", m, m2, err)
		}
	})
}

func FuzzCurrencyLookup(f *testing.F) {
	for _, seed := range []string{"USD", "usd", " EUR ", "TRY", "JPY", "MGA", "JOD", "", "XYZ", "\x00\xff"} {
		f.Add(seed)
	}
	f.Fuzz(func(t *testing.T, code string) {
		c, err := money.NewCurrency(code)
		if err != nil {
			return
		}
		if !c.Valid() || c.Subunit() <= 0 {
			t.Fatalf("invalid currency returned from lookup: %+v", c)
		}
		_ = c.Render()
		_, _ = c.MarshalJSON()
	})
}
