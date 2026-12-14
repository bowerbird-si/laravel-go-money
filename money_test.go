package money_test

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-format/number"
	"github.com/bowerbird-si/laravel-go-money"
)

func TestDecimalExactArithmeticAndRoundingModes(t *testing.T) {
	// Classic float64 drift: 0.1 + 0.2 == 0.3 exactly.
	a := money.MustDecimal("0.1")
	b := money.MustDecimal("0.2")
	sum := a.Add(b)
	if !sum.Equal(money.MustDecimal("0.3")) || sum.String() != "0.3" {
		t.Fatalf("0.1 + 0.2 = %s, want 0.3", sum)
	}

	// Classic float64 rounding failure: 1.005 rounds to 1.01 with HalfUp.
	r, err := money.MustDecimal("1.005").Round(2, money.RoundHalfUp)
	if err != nil {
		t.Fatalf("round 1.005: %v", err)
	}
	if r.String() != "1.01" {
		t.Fatalf("round(1.005, 2, HalfUp) = %s, want 1.01", r)
	}

	cases := []struct {
		in   string
		mode money.RoundingMode
		want string
	}{
		{"2.5", money.RoundHalfUp, "3"},
		{"-2.5", money.RoundHalfUp, "-3"},
		{"1.5", money.RoundHalfUp, "2"},
		{"-1.5", money.RoundHalfUp, "-2"},
		{"2.5", money.RoundHalfDown, "2"},
		{"-2.5", money.RoundHalfDown, "-2"},
		{"1.5", money.RoundHalfDown, "1"},
		{"-1.5", money.RoundHalfDown, "-1"},
		{"2.5", money.RoundHalfEven, "2"},
		{"3.5", money.RoundHalfEven, "4"},
		{"-2.5", money.RoundHalfEven, "-2"},
		{"-3.5", money.RoundHalfEven, "-4"},
		{"2.5", money.RoundHalfOdd, "3"},
		{"1.5", money.RoundHalfOdd, "1"},
		{"-2.5", money.RoundHalfOdd, "-3"},
		{"-1.5", money.RoundHalfOdd, "-1"},
	}
	for _, tc := range cases {
		got, err := money.MustDecimal(tc.in).Round(0, tc.mode)
		if err != nil {
			t.Fatalf("Round(%s, 0, %s): %v", tc.in, tc.mode, err)
		}
		if got.String() != tc.want {
			t.Errorf("Round(%s, 0, %s) = %s, want %s", tc.in, tc.mode, got, tc.want)
		}
	}

	// Invalid rounding mode rejected.
	if _, err := money.ParseRoundingMode(5); !errors.Is(err, money.ErrInvalidRoundingMode) {
		t.Fatalf("expected ErrInvalidRoundingMode, got %v", err)
	}
	if _, err := money.MustDecimal("1.5").Round(0, money.RoundingMode(99)); !errors.Is(err, money.ErrInvalidRoundingMode) {
		t.Fatalf("expected ErrInvalidRoundingMode, got %v", err)
	}

	// Huge exact decimal beyond float64 53-bit mantissa.
	bigVal := money.MustDecimal("9007199254740993")
	bigNext := bigVal.Add(money.DecimalFromInt(1))
	if bigNext.String() != "9007199254740994" {
		t.Fatalf("huge addition lost precision: got %s", bigNext)
	}
}

func TestCurrencyLookupAndMetadata(t *testing.T) {
	reg := money.DefaultRegistry()
	if reg.Len() != 171 {
		t.Fatalf("DefaultRegistry().Len() = %d, want 171", reg.Len())
	}

	usd, err := money.NewCurrency(" usd ")
	if err != nil {
		t.Fatalf("NewCurrency USD: %v", err)
	}
	if usd.Code() != "USD" || usd.Name() != "US Dollar" || usd.NumericCode() != 840 ||
		usd.Precision() != 2 || usd.Subunit() != 100 || usd.Symbol() != "$" ||
		!usd.IsSymbolFirst() || usd.DecimalMark() != "." || usd.ThousandsSeparator() != "," ||
		usd.Prefix() != "$" || usd.Suffix() != "" || usd.Rate().String() != "1" ||
		usd.Render() != "USD (US Dollar)" {
		t.Fatalf("unexpected USD attributes: %+v", usd.ToMap())
	}

	cdf := money.MustCurrency("CDF")
	if cdf.IsSymbolFirst() || cdf.Prefix() != "" || cdf.Suffix() != " Fr" {
		t.Fatalf("unexpected CDF prefix/suffix: %q / %q", cdf.Prefix(), cdf.Suffix())
	}

	// Special ISO 4217 subunits from akaunting/laravel-money 6.1.0.
	mga := money.MustCurrency("MGA")
	if mga.Precision() != 2 || mga.Subunit() != 5 {
		t.Fatalf("MGA precision=%d subunit=%d, want 2/5", mga.Precision(), mga.Subunit())
	}
	jod := money.MustCurrency("JOD")
	if jod.Precision() != 3 || jod.Subunit() != 100 {
		t.Fatalf("JOD precision=%d subunit=%d, want 3/100", jod.Precision(), jod.Subunit())
	}

	// Unknown currency fails closed.
	if _, err := money.NewCurrency("unknown"); !errors.Is(err, money.ErrInvalidCurrency) {
		t.Fatalf("expected ErrInvalidCurrency, got %v", err)
	}

	// Custom registry isolation.
	customReg, err := money.NewRegistry(map[string]money.CurrencySpec{
		"abc": {
			Name:               "Custom Currency",
			NumericCode:        999,
			Precision:          2,
			Subunit:            100,
			Symbol:             "A",
			SymbolFirst:        true,
			DecimalMark:        ".",
			ThousandsSeparator: ",",
		},
	})
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	abc, err := customReg.Lookup("ABC")
	if err != nil || abc.Name() != "Custom Currency" {
		t.Fatalf("custom lookup ABC: %v, %+v", err, abc)
	}
	if _, err := customReg.Lookup("USD"); !errors.Is(err, money.ErrInvalidCurrency) {
		t.Fatalf("expected USD absent from custom registry, got %v", err)
	}
	// DefaultRegistry unaffected.
	if _, err := money.NewCurrency("USD"); err != nil {
		t.Fatalf("DefaultRegistry mutated: %v", err)
	}

	// JSON shape matches PHP Currency::toJson().
	raw, err := json.Marshal(usd)
	if err != nil {
		t.Fatalf("marshal USD: %v", err)
	}
	var decoded map[string]map[string]any
	if err := json.Unmarshal(raw, &decoded); err != nil {
		t.Fatalf("unmarshal USD: %v", err)
	}
	if decoded["USD"]["name"] != "US Dollar" || decoded["USD"]["prefix"] != "$" || decoded["USD"]["suffix"] != "" {
		t.Fatalf("unexpected currency JSON: %s", raw)
	}
}

func TestMoneyConstructionParsingAndArithmetic(t *testing.T) {
	usd := money.MustCurrency("USD")
	tryCur := money.MustCurrency("TRY")
	jpy := money.MustCurrency("JPY")

	// Minor vs major conversion.
	mMinor, err := money.FromMinor(100, usd)
	if err != nil {
		t.Fatalf("FromMinor: %v", err)
	}
	mMajor, err := money.FromMajorInt(100, usd)
	if err != nil {
		t.Fatalf("FromMajorInt: %v", err)
	}
	if mMinor.Amount().String() != "100" || mMajor.Amount().String() != "10000" {
		t.Fatalf("minor=%s major=%s", mMinor.Amount(), mMajor.Amount())
	}

	// Big decimal conversion (PHP MoneyTest::testBigValue).
	bigMoney, err := money.FromDecimal(money.MustDecimal("123456789.321"), usd, true)
	if err != nil {
		t.Fatalf("big money: %v", err)
	}
	if bigMoney.String() != "$123,456,789.32" {
		t.Fatalf("big money format = %q, want $123,456,789.32", bigMoney.String())
	}

	// String parsing (PHP MoneyTest::testValueString + formatted strings).
	p1, err := money.Parse("$1,234.56", usd, true)
	if err != nil || p1.Amount().String() != "123456" {
		t.Fatalf("Parse $1,234.56 = %v, %v", p1, err)
	}
	eur := money.MustCurrency("EUR")
	pEur, err := money.Parse("€1.234,56", eur, true)
	if err != nil || pEur.Amount().String() != "123456" {
		t.Fatalf("Parse EUR = %v, %v", pEur, err)
	}
	// Non-numeric strings fail closed (and never execute callables).
	for _, bad := range []string{"", "foo", "phpinfo", "+", "-", "1.2.3", ".5", "5."} {
		if _, err := money.Parse(bad, usd, false); !errors.Is(err, money.ErrUnexpectedAmount) {
			t.Errorf("Parse(%q) expected ErrUnexpectedAmount, got %v", bad, err)
		}
	}

	// Callback constructor.
	cbMoney, err := money.NewWithCallable(func() (money.Decimal, error) {
		return money.DecimalFromInt(1), nil
	}, usd, false)
	if err != nil || cbMoney.Amount().String() != "1" {
		t.Fatalf("NewWithCallable: %v, %v", cbMoney, err)
	}

	// Fractional minor unit rounding (PHP MoneyTest::testGettingRoundedAmount & testAddition).
	m1, _ := money.FromDecimal(money.MustDecimal("1100.101"), usd, false)
	m2, _ := money.FromDecimal(money.MustDecimal("1100.021"), usd, false)
	sum, err := m1.Add(m2)
	if err != nil {
		t.Fatalf("Add: %v", err)
	}
	if sum.Amount().String() != "2200.12" {
		t.Fatalf("sum = %s, want 2200.12", sum.Amount())
	}
	// Immutability check.
	if m1.Amount().String() != "1100.1" {
		t.Fatalf("m1 mutated to %s", m1.Amount())
	}

	// Subtraction.
	s1, _ := money.FromDecimal(money.MustDecimal("100.10"), usd, false)
	s2, _ := money.FromDecimal(money.MustDecimal("100.02"), usd, false)
	diff, err := s1.Subtract(s2)
	if err != nil || diff.Amount().String() != "0.08" {
		t.Fatalf("diff = %v, %v", diff, err)
	}

	// Multiply & divide.
	one, _ := money.New(1, usd)
	fifteen, err := one.Multiply(money.DecimalFromInt(15))
	if err != nil || fifteen.Amount().String() != "15" {
		t.Fatalf("multiply = %v, %v", fifteen, err)
	}
	ten, _ := money.New(10, usd)
	two, err := ten.Divide(money.DecimalFromInt(5))
	if err != nil || two.Amount().String() != "2" {
		t.Fatalf("divide = %v, %v", two, err)
	}
	if _, err := ten.Divide(money.Decimal{}); !errors.Is(err, money.ErrDivisionByZero) {
		t.Fatalf("expected ErrDivisionByZero, got %v", err)
	}

	// Conversion uses target currency precision (JPY precision=0: 100 * 1.555 -> 156).
	usd100, _ := money.New(100, usd)
	jpyConv, err := usd100.Convert(jpy, money.MustDecimal("1.555"))
	if err != nil || jpyConv.Amount().String() != "156" || !jpyConv.Currency().Equals(jpy) {
		t.Fatalf("JPY convert = %s %s, err=%v", jpyConv.Amount(), jpyConv.Currency().Code(), err)
	}

	// Cross-currency operations fail closed.
	try100, _ := money.New(100, tryCur)
	if _, err := usd100.Compare(try100); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Compare mismatch: %v", err)
	}
	if _, err := usd100.Add(try100); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Add mismatch: %v", err)
	}
	if _, err := usd100.Subtract(try100); !errors.Is(err, money.ErrCurrencyMismatch) {
		t.Fatalf("Subtract mismatch: %v", err)
	}

	// Mutable wrapper updates in place without touching original.
	mm := usd100.Mutable()
	if !mm.IsMutable() || mm.IsImmutable() {
		t.Fatalf("expected mutable state")
	}
	if _, err := mm.Convert(tryCur, money.MustDecimal("3.5")); err != nil {
		t.Fatalf("mutable convert: %v", err)
	}
	snap := mm.Immutable()
	if snap.Currency().Code() != "TRY" || snap.Amount().String() != "350" {
		t.Fatalf("mutable snapshot = %s %s", snap.Amount(), snap.Currency().Code())
	}
	if usd100.Currency().Code() != "USD" || usd100.Amount().String() != "100" {
		t.Fatalf("original immutable Money changed")
	}
}

func TestAllocationNeverLosesACent(t *testing.T) {
	usd := money.MustCurrency("USD")

	assertAlloc := func(amount string, ratios []int64, want []string) {
		t.Helper()
		m, err := money.FromDecimal(money.MustDecimal(amount), usd, false)
		if err != nil {
			t.Fatalf("FromDecimal(%s): %v", amount, err)
		}
		parts, err := m.Allocate(ratios)
		if err != nil {
			t.Fatalf("Allocate(%s, %v): %v", amount, ratios, err)
		}
		if len(parts) != len(want) {
			t.Fatalf("len(parts)=%d, want %d", len(parts), len(want))
		}
		total := money.Decimal{}
		for i, p := range parts {
			if p.Amount().String() != want[i] {
				t.Errorf("amount=%s ratios=%v part[%d]=%s, want %s", amount, ratios, i, p.Amount(), want[i])
			}
			total = total.Add(p.Amount())
		}
		if !total.Equal(m.Amount()) {
			t.Errorf("conservation violated: sum=%s != original=%s", total, m.Amount())
		}
	}

	assertAlloc("100", []int64{1, 1, 1}, []string{"34", "33", "33"})
	assertAlloc("101", []int64{1, 1, 1}, []string{"34", "34", "33"})
	assertAlloc("100.5", []int64{1, 1, 1}, []string{"34", "33.5", "33"})
	assertAlloc("-100", []int64{1, 1, 1}, []string{"-33", "-33", "-34"})
	assertAlloc("5", []int64{3, 7}, []string{"2", "3"})
	assertAlloc("5", []int64{7, 3}, []string{"4", "1"})
	assertAlloc("0", []int64{1, 2, 3}, []string{"0", "0", "0"})
	assertAlloc("1", []int64{1, 1, 1, 1, 1}, []string{"1", "0", "0", "0", "0"})

	// Large exact allocation (beyond float64 precision) conserves every single minor unit.
	huge, _ := money.FromDecimal(money.MustDecimal("999999999999999999"), usd, false)
	parts, err := huge.Allocate([]int64{1, 2, 4, 7, 11})
	if err != nil {
		t.Fatalf("huge allocate: %v", err)
	}
	sum := money.Decimal{}
	for _, p := range parts {
		sum = sum.Add(p.Amount())
	}
	if !sum.Equal(huge.Amount()) {
		t.Fatalf("huge allocation lost cents: sum=%s want=%s", sum, huge.Amount())
	}

	// Invalid ratios fail closed.
	m100, _ := money.New(100, usd)
	for _, bad := range [][]int64{nil, {}, {0, 0}, {1, -1}} {
		if _, err := m100.Allocate(bad); !errors.Is(err, money.ErrInvalidRatios) {
			t.Errorf("Allocate(%v) expected ErrInvalidRatios, got %v", bad, err)
		}
	}
}

func TestFormattingAndLocaleFormatting(t *testing.T) {
	usd := money.MustCurrency("USD")
	tryCur := money.MustCurrency("TRY")
	eur := money.MustCurrency("EUR")

	// Format (PHP MoneyTest::providesFormat).
	mTry, _ := money.FromDecimal(money.MustDecimal("154848.25895"), tryCur, false)
	mUsd, _ := money.FromDecimal(money.MustDecimal("154848.25895"), usd, false)
	mEur, _ := money.FromDecimal(money.MustDecimal("154848.25895"), eur, false)
	if got := mTry.Format(); got != "₺1.548,48" {
		t.Errorf("TRY Format = %q, want ₺1.548,48", got)
	}
	if got := mUsd.Format(); got != "$1,548.48" {
		t.Errorf("USD Format = %q, want $1,548.48", got)
	}

	// FormatSimple.
	for _, tc := range []struct {
		minor int64
		want  string
	}{
		{1, "0.01"},
		{10, "0.10"},
		{100, "1.00"},
		{1000, "10.00"},
		{10000, "100.00"},
		{100000, "1,000.00"},
	} {
		m, _ := money.New(tc.minor, usd)
		if got := m.FormatSimple(); got != tc.want {
			t.Errorf("FormatSimple(%d) = %q, want %q", tc.minor, got, tc.want)
		}
	}

	// FormatWithoutZeroes.
	m100, _ := money.FromMajorInt(100, usd)
	m10050, _ := money.FromDecimal(money.MustDecimal("100.50"), usd, true)
	if got := m100.FormatWithoutZeroes(); got != "$100" {
		t.Errorf("FormatWithoutZeroes(100) = %q, want $100", got)
	}
	if got := m10050.FormatWithoutZeroes(); got != "$100.50" {
		t.Errorf("FormatWithoutZeroes(100.50) = %q, want $100.50", got)
	}

	// Tiny negative amounts do not render as "-0" (PHP testTinyNegativeAmountIsNotFormattedAsNegativeZero).
	tinyNeg, _ := money.FromDecimal(money.MustDecimal("-0.4"), usd, false)
	negCent, _ := money.New(-1, usd)
	if got := tinyNeg.Format(); got != "$0.00" {
		t.Errorf("tinyNeg.Format = %q, want $0.00", got)
	}
	if got := negCent.Format(); got != "-$0.01" {
		t.Errorf("negCent.Format = %q, want -$0.01", got)
	}
	if got := tinyNeg.FormatWithoutZeroes(); got != "$0" {
		t.Errorf("tinyNeg.FormatWithoutZeroes = %q, want $0", got)
	}
	if got := negCent.FormatWithoutZeroes(); got != "-$0.01" {
		t.Errorf("negCent.FormatWithoutZeroes = %q, want -$0.01", got)
	}
	if got, err := tinyNeg.FormatForHumans("en_US"); err != nil || got != "$0" {
		t.Errorf("tinyNeg.FormatForHumans = %q, %v; want $0", got, err)
	}
	if got, err := negCent.FormatForHumans("en_US"); err != nil || got != "-$0.01" {
		t.Errorf("negCent.FormatForHumans = %q, %v; want -$0.01", got, err)
	}
	if got, err := tinyNeg.FormatLocale("en_US"); err != nil || got != "$0.00" {
		t.Errorf("tinyNeg.FormatLocale = %q, %v; want $0.00", got, err)
	}
	if got, err := negCent.FormatLocale("en_US"); err != nil || got != "-$0.01" {
		t.Errorf("negCent.FormatLocale = %q, %v; want -$0.01", got, err)
	}

	// FormatForHumans (PHP providesFormatForHumans).
	if got, err := mEur.FormatForHumans("nl_NL"); err != nil || got != "€1,55K" {
		t.Errorf("EUR FormatForHumans(nl_NL) = %q, %v; want €1,55K", got, err)
	}
	if got, err := mUsd.FormatForHumans("en_US"); err != nil || got != "$1.55K" {
		t.Errorf("USD FormatForHumans(en_US) = %q, %v; want $1.55K", got, err)
	}

	// FormatLocale (PHP providesFormatLocale + callback option).
	if got, err := mTry.FormatLocale("tr_TR"); err != nil || got != "₺1.548,48" {
		t.Errorf("TRY FormatLocale(tr_TR) = %q, %v; want ₺1.548,48", got, err)
	}
	if got, err := mUsd.FormatLocale("en_US"); err != nil || got != "$1,548.48" {
		t.Errorf("USD FormatLocale(en_US) = %q, %v; want $1,548.48", got, err)
	}
	if got, err := mUsd.FormatLocale("de_DE"); err != nil || !strings.Contains(got, "1.548,48") {
		t.Errorf("USD FormatLocale(de_DE) = %q, %v; want German monetary separators 1.548,48", got, err)
	}
	mOneCent, _ := money.New(1, usd)
	if got, err := mOneCent.FormatLocale("en_US", money.WithMaxFractionDigits(0), money.WithICU(number.ICU76)); err != nil || got != "$0" {
		t.Errorf("FormatLocale with MaxFractionDigits(0) = %q, %v; want $0", got, err)
	}
}

func TestMoneyAndCurrencyCasts(t *testing.T) {
	usd := money.MustCurrency("USD")
	m, _ := money.New(1200, usd)

	mc := money.MoneyCast{Money: m}
	val, err := mc.Value()
	if err != nil {
		t.Fatalf("MoneyCast.Value: %v", err)
	}
	if val != `{"amount":1200,"currency":"USD"}` {
		t.Fatalf("MoneyCast.Value = %v, want %s", val, `{"amount":1200,"currency":"USD"}`)
	}

	var scanned money.MoneyCast
	if err := scanned.Scan(`{"amount":1000,"currency":"USD"}`); err != nil {
		t.Fatalf("MoneyCast.Scan: %v", err)
	}
	if scanned.Money.Amount().String() != "1000" || scanned.Money.Currency().Code() != "USD" {
		t.Fatalf("unexpected scanned money: %+v", scanned.Money)
	}

	for _, bad := range []any{123, []int{1}, "testing", `{"key":"value"}`, `{"amount":null,"currency":"USD"}`, `{"amount":10,"currency":"USD"} trailing`} {
		var dst money.MoneyCast
		if err := dst.Scan(bad); !errors.Is(err, money.ErrUnexpectedValue) {
			t.Errorf("MoneyCast.Scan(%v) expected ErrUnexpectedValue, got %v", bad, err)
		}
	}

	cc := money.CurrencyCast{Currency: usd}
	cval, err := cc.Value()
	if err != nil || cval != "USD" {
		t.Fatalf("CurrencyCast.Value = %v, %v", cval, err)
	}
	var cscan money.CurrencyCast
	if err := cscan.Scan("USD"); err != nil || !cscan.Currency.Equals(usd) {
		t.Fatalf("CurrencyCast.Scan = %v, %v", cscan.Currency, err)
	}
	if err := cscan.Scan(1); !errors.Is(err, money.ErrUnexpectedValue) {
		t.Fatalf("CurrencyCast.Scan(1) expected ErrUnexpectedValue, got %v", err)
	}
}

func TestMoneyJSONAndLimits(t *testing.T) {
	usd := money.MustCurrency("USD")
	m, _ := money.New(100, usd)
	raw, err := json.Marshal(m)
	if err != nil {
		t.Fatalf("MarshalJSON: %v", err)
	}
	if !strings.Contains(string(raw), `"amount":100`) || !strings.Contains(string(raw), `"value":1`) {
		t.Fatalf("unexpected Money JSON: %s", raw)
	}

	// Oversized decimal input fails closed with ErrLimitExceeded.
	hugeStr := strings.Repeat("9", 2000)
	if _, err := money.ParseDecimal(hugeStr); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for oversized decimal, got %v", err)
	}
	if _, err := money.Parse(hugeStr, usd, false); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for oversized Parse, got %v", err)
	}
}

func TestGateHardeningRegressions(t *testing.T) {
	usd := money.MustCurrency("USD")
	eur := money.MustCurrency("EUR")
	jpy := money.MustCurrency("JPY")

	// 1. FromMoney preserves fractional minor units across currency precisions AND round-trips losslessly through MoneyCast.
	usdFrac, err := money.FromDecimal(money.MustDecimal("12.34"), usd, false)
	if err != nil {
		t.Fatal(err)
	}
	jpyCopied, err := money.FromMoney(usdFrac, jpy, false)
	if err != nil {
		t.Fatal(err)
	}
	if jpyCopied.Amount().String() != "12.34" || !jpyCopied.Currency().Equals(jpy) {
		t.Fatalf("FromMoney(USD 12.34 -> JPY, false) = %s %s, want 12.34 JPY", jpyCopied.Amount(), jpyCopied.Currency().Code())
	}
	castVal, err := (money.MoneyCast{Money: jpyCopied}).Value()
	if err != nil {
		t.Fatalf("MoneyCast.Value(JPY 12.34): %v", err)
	}
	var castLoaded money.MoneyCast
	if err := castLoaded.Scan(castVal); err != nil {
		t.Fatalf("MoneyCast.Scan(JPY 12.34): %v", err)
	}
	if castLoaded.Money.Amount().String() != "12.34" || castLoaded.Money.Currency().Code() != "JPY" {
		t.Fatalf("MoneyCast round-trip lost precision: got %s %s, want 12.34 JPY", castLoaded.Money.Amount(), castLoaded.Money.Currency().Code())
	}
	encStr, err := money.EncodeMoneyCast(jpyCopied)
	if err != nil {
		t.Fatal(err)
	}
	decMoney, err := money.DecodeMoneyCast(encStr, nil)
	if err != nil || decMoney.Amount().String() != "12.34" || decMoney.Currency().Code() != "JPY" {
		t.Fatalf("DecodeMoneyCast(JPY 12.34) = %s %s (err=%v), want 12.34 JPY", decMoney.Amount(), decMoney.Currency().Code(), err)
	}

	// 2. All five comparison predicates return (false, ErrCurrencyMismatch) on currency mismatch.
	u100, _ := money.New(100, usd)
	e100, _ := money.New(100, eur)
	for _, tc := range []struct {
		name string
		fn   func(money.Money) (bool, error)
	}{
		{"Equals", u100.Equals},
		{"GreaterThan", u100.GreaterThan},
		{"GreaterThanOrEqual", u100.GreaterThanOrEqual},
		{"LessThan", u100.LessThan},
		{"LessThanOrEqual", u100.LessThanOrEqual},
	} {
		got, err := tc.fn(e100)
		if got || !errors.Is(err, money.ErrCurrencyMismatch) {
			t.Errorf("%s(USD, EUR) = (%t, %v), want (false, ErrCurrencyMismatch)", tc.name, got, err)
		}
	}

	// 3. Allocation skips zero-weight recipients so a zero weight never gets remainder cents.
	oneCent, _ := money.New(1, usd)
	parts, err := oneCent.Allocate([]int64{0, 1, 1})
	if err != nil {
		t.Fatal(err)
	}
	if parts[0].Amount().String() != "0" || parts[1].Amount().String() != "1" || parts[2].Amount().String() != "0" {
		t.Fatalf("Allocate(1, [0,1,1]) = [%s, %s, %s], want [0, 1, 0]", parts[0].Amount(), parts[1].Amount(), parts[2].Amount())
	}
	negCent, _ := money.New(-1, usd)
	negParts, err := negCent.Allocate([]int64{0, 1, 1})
	if err != nil {
		t.Fatal(err)
	}
	if negParts[0].Amount().String() != "0" || negParts[1].Amount().String() != "0" || negParts[2].Amount().String() != "-1" {
		t.Fatalf("Allocate(-1, [0,1,1]) = [%s, %s, %s], want [0, 0, -1]", negParts[0].Amount(), negParts[1].Amount(), negParts[2].Amount())
	}

	// 4. FormatLocale preserves negative sign on -1 cent rounded to 0 fraction digits.
	if got, err := negCent.FormatLocale("en_US", money.WithMaxFractionDigits(0)); err != nil || got != "-$0" {
		t.Fatalf("FormatLocale(-1c, maxFrac=0) = %q, %v; want -$0", got, err)
	}
	// Tiny negative -0.4 minor still formats as $0 because Value() == 0.
	tinyNeg, _ := money.FromDecimal(money.MustDecimal("-0.4"), usd, false)
	if got, err := tinyNeg.FormatLocale("en_US", money.WithMaxFractionDigits(0)); err != nil || got != "$0" {
		t.Fatalf("FormatLocale(-0.4, maxFrac=0) = %q, %v; want $0", got, err)
	}

	// 5. Precision bounds enforced even on zero amount, and FixedParts clamps huge precision.
	zeroUsd, _ := money.New(0, usd)
	if _, err := zeroUsd.FormatLocale("en_US", money.WithMaxFractionDigits(1_000_000)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("FormatLocale excessive maxFrac: got %v", err)
	}
	if _, err := zeroUsd.FormatForHumans("en_US", money.WithMinFractionDigits(1_000_000)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("FormatForHumans excessive minFrac on zero: got %v", err)
	}
	_, _, frac := money.DecimalFromInt(1).FixedParts(1_000_000)
	if len(frac) != 100 {
		t.Fatalf("FixedParts huge precision len = %d, want clamped 100", len(frac))
	}

	// 6. Locale fallback bounded against long/subtag-bomb inputs.
	if _, err := zeroUsd.FormatLocale(strings.Repeat("a_", 100)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for long locale, got %v", err)
	}
	if _, err := zeroUsd.FormatLocale("a_b_c_d_e_f_g_h_i"); !errors.Is(err, money.ErrInvalidLocale) {
		t.Fatalf("expected ErrInvalidLocale for too many subtags, got %v", err)
	}

	// 7. Parse rejects Unicode minus/dash lookalikes (including figure dash U+2012) and sign-consuming custom symbols.
	for _, s := range []string{"−$10.00", "−100", "‒100", "–50", "—50", "－25"} {
		if _, err := money.Parse(s, usd, false); !errors.Is(err, money.ErrUnexpectedAmount) {
			t.Errorf("Parse(%q) expected ErrUnexpectedAmount, got %v", s, err)
		}
	}
	dashSymCur, err := money.NewCurrencySpec(money.CurrencySpec{
		Code: "DSH", Name: "Dash", Subunit: 100, Precision: 2, Symbol: "X-", SymbolFirst: true, DecimalMark: ".", ThousandsSeparator: ",",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := money.Parse("X-100", dashSymCur, false); !errors.Is(err, money.ErrUnexpectedAmount) {
		t.Fatalf("Parse with sign-consuming custom symbol expected ErrUnexpectedAmount, got %v", err)
	}

	// 7b. FormatBounded enforces complete output byte limit before allocation.
	wideSepCur, err := money.NewCurrencySpec(money.CurrencySpec{
		Code: "WID", Name: "Wide", Subunit: 1, Precision: 0, Symbol: "$", SymbolFirst: true, DecimalMark: ".", ThousandsSeparator: strings.Repeat(",", 16),
	})
	if err != nil {
		t.Fatal(err)
	}
	hugeAmount, err := money.FromDecimal(money.MustDecimal(strings.Repeat("9", 500)), wideSepCur, false)
	if err != nil {
		t.Fatal(err)
	}
	// 500 digits + 166 groups * 16 bytes + 1 byte symbol = 3157 <= 4096 (ok); multiply by 10^300 -> exceeds 4096.
	veryHuge, err := hugeAmount.Multiply(money.MustDecimal("1" + strings.Repeat("0", 300)))
	if err != nil {
		t.Fatal(err)
	}
	if _, err := veryHuge.FormatBounded(); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("FormatBounded oversized output: expected ErrLimitExceeded, got %v", err)
	}
	if got := veryHuge.Format(); got != "" {
		t.Fatalf("Format oversized output should return empty string, got len=%d", len(got))
	}

	// 8. DecodeMoneyCast uses strict decimal grammar for quoted amounts and rejects oversized []byte.
	if _, err := money.DecodeMoneyCast(`{"amount":"−100","currency":"USD"}`, nil); !errors.Is(err, money.ErrUnexpectedAmount) {
		t.Fatalf("DecodeMoneyCast Unicode minus: expected ErrUnexpectedAmount, got %v", err)
	}
	if _, err := money.DecodeMoneyCast(`{"amount":"$1,000","currency":"USD"}`, nil); !errors.Is(err, money.ErrUnexpectedAmount) {
		t.Fatalf("DecodeMoneyCast formatted string: expected ErrUnexpectedAmount, got %v", err)
	}
	var hugeScan money.MoneyCast
	if err := hugeScan.Scan(make([]byte, 5000)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("MoneyCast.Scan huge bytes: expected ErrLimitExceeded, got %v", err)
	}
	var hugeCurScan money.CurrencyCast
	if err := hugeCurScan.Scan(make([]byte, 200)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("CurrencyCast.Scan huge bytes: expected ErrLimitExceeded, got %v", err)
	}

	// 9. EncodeMoneyCast rejects >512-digit amounts so writes never produce unreadable payloads.
	max512 := money.MustDecimal(strings.Repeat("9", 512))
	over512, err := money.FromDecimal(max512, usd, true) // 514 digits after *100
	if err != nil {
		t.Fatal(err)
	}
	if _, err := money.EncodeMoneyCast(over512); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("EncodeMoneyCast(>512 digits) expected ErrLimitExceeded, got %v", err)
	}

	// 10. Decimal.UnmarshalJSON early size cap and strict EOF check.
	var d money.Decimal
	if err := d.UnmarshalJSON([]byte(`"` + strings.Repeat("1", 2000) + `"`)); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("Decimal.UnmarshalJSON oversized quoted: got %v", err)
	}
	for _, trailing := range []string{"123 456", "123]", "123,456"} {
		if err := d.UnmarshalJSON([]byte(trailing)); !errors.Is(err, money.ErrUnexpectedAmount) {
			t.Errorf("Decimal.UnmarshalJSON(%q) expected ErrUnexpectedAmount, got %v", trailing, err)
		}
	}

	// 11. Custom currency metadata and separator overrides are bounded.
	if _, err := money.NewCurrencySpec(money.CurrencySpec{
		Code: "BIG", Name: "Big", Subunit: 100, Precision: 2, ThousandsSeparator: strings.Repeat(",", 32),
	}); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for huge separator, got %v", err)
	}
	if _, err := u100.FormatLocale("en_US", money.WithGroupingSeparator(strings.Repeat(",", 32))); !errors.Is(err, money.ErrLimitExceeded) {
		t.Fatalf("expected ErrLimitExceeded for huge grouping override, got %v", err)
	}

	// 12. Replacing *DefaultRegistry() does not affect other callers.
	regCopy := money.DefaultRegistry()
	*regCopy = money.Registry{}
	if money.DefaultRegistry().Len() != 171 {
		t.Fatalf("DefaultRegistry was mutated through returned pointer: len=%d", money.DefaultRegistry().Len())
	}

	// 13. Full MutableMoney arithmetic coverage.
	mm := u100.Mutable()
	if _, err := mm.Add(u100); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.AddDecimal(money.DecimalFromInt(50)); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.Subtract(u100); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.SubtractDecimal(money.DecimalFromInt(25)); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.Multiply(money.DecimalFromInt(2)); err != nil {
		t.Fatal(err)
	}
	if _, err := mm.Divide(money.DecimalFromInt(5)); err != nil {
		t.Fatal(err)
	}
	if mm.Immutable().Amount().String() != "50" {
		t.Fatalf("MutableMoney chain = %s, want 50", mm.Immutable().Amount())
	}

	// 14. Full 171-currency table completeness check.
	all := money.DefaultCurrencies()
	if len(all) != 171 {
		t.Fatalf("len(DefaultCurrencies) = %d, want 171", len(all))
	}
	for code, cur := range all {
		if !cur.Valid() || cur.Code() != code || cur.Name() == "" || cur.Subunit() <= 0 || cur.Precision() < 0 {
			t.Errorf("invalid built-in currency %q: %+v", code, cur)
		}
	}
}
