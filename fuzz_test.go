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

func FuzzDecimalUnmarshalJSON(f *testing.F) {
	for _, seed := range []string{
		`0`, `-12.34`, `"1000.50"`, `1e5`, `null`, `""`, `123 456`, `123]`, `"−10"`,
	} {
		f.Add([]byte(seed))
	}
	f.Fuzz(func(t *testing.T, raw []byte) {
		var d money.Decimal
		if err := d.UnmarshalJSON(raw); err != nil {
			return
		}
		out, err := d.MarshalJSON()
		if err != nil {
			t.Fatalf("MarshalJSON failed: %v", err)
		}
		var d2 money.Decimal
		if err := d2.UnmarshalJSON(out); err != nil {
			t.Fatalf("round-trip UnmarshalJSON(%q) failed: %v", out, err)
		}
		if !d.Equal(d2) {
			t.Fatalf("round-trip mismatch: %s != %s", d, d2)
		}
	})
}

func FuzzCurrencyCastScan(f *testing.F) {
	for _, seed := range []string{"USD", "eur", "  TRY  ", "", "UNKNOWN", "XXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXXX"} {
		f.Add(seed, []byte(seed))
	}
	f.Fuzz(func(t *testing.T, s string, b []byte) {
		var c1, c2 money.CurrencyCast
		if err := c1.Scan(s); err == nil {
			if _, err := c1.Value(); err != nil {
				t.Fatalf("CurrencyCast.Value failed after Scan(string): %v", err)
			}
		}
		if err := c2.Scan(b); err == nil {
			if _, err := c2.Value(); err != nil {
				t.Fatalf("CurrencyCast.Value failed after Scan([]byte): %v", err)
			}
		}
	})
}

func FuzzFormatLocale(f *testing.F) {
	for _, seed := range []struct {
		loc  string
		frac int
	}{
		{"en_US", 2},
		{"en-GB", 0},
		{"de_DE", 2},
		{"fr_FR_POSIX", 3},
		{"", 2},
		{"invalid_locale_tag", 2},
		{"a_b_c_d_e_f_g_h_i", 2},
		{"en_US", -1},
		{"en_US", 99999},
	} {
		f.Add(seed.loc, seed.frac)
	}
	usd := money.MustCurrency("USD")
	m, _ := money.New(-12345, usd)
	f.Fuzz(func(t *testing.T, locale string, frac int) {
		_, _ = m.FormatLocale(locale, money.WithMaxFractionDigits(frac))
		_, _ = m.FormatForHumans(locale, money.WithMaxFractionDigits(frac))
	})
}
