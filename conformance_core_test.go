package money_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	"github.com/bowerbird-si/laravel-go-money"
)

type fixtureFile struct {
	Schema      int             `json:"schema"`
	GeneratedBy json.RawMessage `json:"generated_by"`
	Group       string          `json:"group"`
	Cases       []fixtureCase   `json:"cases"`
}

type fixtureCase struct {
	ID  string          `json:"id"`
	In  json.RawMessage `json:"in"`
	Out fixtureOut      `json:"out"`
}

type fixtureOut struct {
	OK        bool            `json:"ok"`
	Value     json.RawMessage `json:"value"`
	Exception string          `json:"exception"`
	Message   string          `json:"message"`
}

func loadFixtureFile(t *testing.T, name string) fixtureFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f fixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f
}

func decodeMap(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decode map: %v (%s)", err, raw)
	}
	return m
}

func numToDecimal(t *testing.T, v any) money.Decimal {
	t.Helper()
	switch x := v.(type) {
	case json.Number:
		d, err := money.ParseDecimal(x.String())
		if err != nil {
			t.Fatalf("ParseDecimal(%q): %v", x.String(), err)
		}
		return d
	case string:
		d, err := money.ParseDecimal(x)
		if err != nil {
			t.Fatalf("ParseDecimal(%q): %v", x, err)
		}
		return d
	case int:
		return money.DecimalFromInt(int64(x))
	case int64:
		return money.DecimalFromInt(x)
	default:
		t.Fatalf("unexpected numeric value %T (%v)", v, v)
		return money.Decimal{}
	}
}

func numToInt(t *testing.T, v any) int {
	t.Helper()
	switch x := v.(type) {
	case json.Number:
		n, err := x.Int64()
		if err != nil {
			t.Fatalf("Int64(%q): %v", x.String(), err)
		}
		return int(n)
	default:
		t.Fatalf("unexpected int value %T (%v)", v, v)
		return 0
	}
}

func assertMoneyMatchesFixture(t *testing.T, id string, got money.Money, wantRaw json.RawMessage) {
	t.Helper()
	want := decodeMap(t, wantRaw)
	wantAmt := numToDecimal(t, want["amount"])
	wantRounded := numToDecimal(t, want["rounded_amount"])
	wantVal := numToDecimal(t, want["value"])
	wantCur := want["currency"].(string)
	wantFmt := want["formatted"].(string)
	wantRender := want["render"].(string)

	if !got.Amount().Equal(wantAmt) {
		t.Errorf("%s: amount = %s, want %s", id, got.Amount(), wantAmt)
	}
	gotRounded, err := got.RoundedAmount()
	if err != nil || !gotRounded.Equal(wantRounded) {
		t.Errorf("%s: rounded_amount = %s (err=%v), want %s", id, gotRounded, err, wantRounded)
	}
	gotVal, err := got.Value()
	if err != nil || !gotVal.Equal(wantVal) {
		t.Errorf("%s: value = %s (err=%v), want %s", id, gotVal, err, wantVal)
	}
	if got.Currency().Code() != wantCur {
		t.Errorf("%s: currency = %q, want %q", id, got.Currency().Code(), wantCur)
	}
	if got.Format() != wantFmt {
		t.Errorf("%s: formatted = %q, want %q", id, got.Format(), wantFmt)
	}
	if got.Render() != wantRender || got.String() != wantRender {
		t.Errorf("%s: render = %q, want %q", id, got.Render(), wantRender)
	}
}

func assertCurrencyMatchesFixture(t *testing.T, id string, got money.Currency, want map[string]any) {
	t.Helper()
	if code, ok := want["currency"].(string); ok && got.Code() != code {
		t.Errorf("%s: code = %q, want %q", id, got.Code(), code)
	}
	if got.Name() != want["name"].(string) {
		t.Errorf("%s: name = %q, want %q", id, got.Name(), want["name"])
	}
	if got.NumericCode() != numToInt(t, want["code"]) {
		t.Errorf("%s: numericCode = %d, want %v", id, got.NumericCode(), want["code"])
	}
	if rateRaw, ok := want["rate"]; ok {
		if !got.Rate().Equal(numToDecimal(t, rateRaw)) {
			t.Errorf("%s: rate = %s, want %v", id, got.Rate(), rateRaw)
		}
	}
	if got.Precision() != numToInt(t, want["precision"]) {
		t.Errorf("%s: precision = %d, want %v", id, got.Precision(), want["precision"])
	}
	if got.Subunit() != numToInt(t, want["subunit"]) {
		t.Errorf("%s: subunit = %d, want %v", id, got.Subunit(), want["subunit"])
	}
	if got.Symbol() != want["symbol"].(string) {
		t.Errorf("%s: symbol = %q, want %q", id, got.Symbol(), want["symbol"])
	}
	if got.IsSymbolFirst() != want["symbol_first"].(bool) {
		t.Errorf("%s: symbol_first = %t, want %v", id, got.IsSymbolFirst(), want["symbol_first"])
	}
	if got.DecimalMark() != want["decimal_mark"].(string) {
		t.Errorf("%s: decimal_mark = %q, want %q", id, got.DecimalMark(), want["decimal_mark"])
	}
	if got.ThousandsSeparator() != want["thousands_separator"].(string) {
		t.Errorf("%s: thousands_separator = %q, want %q", id, got.ThousandsSeparator(), want["thousands_separator"])
	}
	if prefix, ok := want["prefix"].(string); ok && got.Prefix() != prefix {
		t.Errorf("%s: prefix = %q, want %q", id, got.Prefix(), prefix)
	}
	if suffix, ok := want["suffix"].(string); ok && got.Suffix() != suffix {
		t.Errorf("%s: suffix = %q, want %q", id, got.Suffix(), suffix)
	}
}

func constructFromFixtureValue(t *testing.T, rawAmt any, cur money.Currency, convert bool) (money.Money, error) {
	t.Helper()
	switch v := rawAmt.(type) {
	case nil:
		return money.Money{}, money.ErrUnexpectedAmount
	case string:
		return money.Parse(v, cur, convert)
	case json.Number:
		s := v.String()
		if !strings.ContainsAny(s, ".eE") {
			if n, err := strconv.ParseInt(s, 10, 64); err == nil {
				if convert {
					return money.FromMajorInt(n, cur)
				}
				return money.FromMinor(n, cur)
			}
		}
		d, err := money.ParseDecimal(s)
		if err != nil {
			return money.Money{}, err
		}
		return money.FromDecimal(d, cur, convert)
	default:
		return money.Money{}, money.ErrUnexpectedAmount
	}
}

func TestConformanceConfigDefaults(t *testing.T) {
	f := loadFixtureFile(t, "config-defaults.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			in := decodeMap(t, tc.In)
			switch in["fn"].(string) {
			case "config.default_currency":
				var want string
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if want != "USD" {
					t.Fatalf("unexpected fixture default currency %q", want)
				}
			case "config.default_convert":
				var want bool
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if want != false {
					t.Fatalf("unexpected fixture default convert %t", want)
				}
			case "config.currencies_count":
				var want int
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if got := money.DefaultRegistry().Len(); got != want {
					t.Fatalf("DefaultRegistry().Len() = %d, want %d", got, want)
				}
			case "config.currency":
				code := in["code"].(string)
				c, err := money.NewCurrency(code)
				if err != nil {
					t.Fatalf("NewCurrency(%q): %v", code, err)
				}
				assertCurrencyMatchesFixture(t, tc.ID, c, decodeMap(t, tc.Out.Value))
			default:
				t.Fatalf("unhandled fn %q", in["fn"])
			}
		})
	}
}

func TestConformanceCurrencies(t *testing.T) {
	f := loadFixtureFile(t, "currency.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			in := decodeMap(t, tc.In)
			switch in["fn"].(string) {
			case "currency.inspect":
				c, err := money.NewCurrency(in["code"].(string))
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrInvalidCurrency) {
						t.Fatalf("expected ErrInvalidCurrency, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("NewCurrency: %v", err)
				}
				assertCurrencyMatchesFixture(t, tc.ID, c, decodeMap(t, tc.Out.Value))
			case "currency.static_factory":
				c := money.MustCurrency(in["code"].(string))
				assertCurrencyMatchesFixture(t, tc.ID, c, decodeMap(t, tc.Out.Value))
			case "currency.equals":
				a, err := money.NewCurrency(in["a"].(string))
				if err != nil {
					t.Fatal(err)
				}
				b, err := money.NewCurrency(in["b"].(string))
				if err != nil {
					t.Fatal(err)
				}
				var want bool
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if got := a.Equals(b); got != want {
					t.Fatalf("Equals = %t, want %t", got, want)
				}
			case "currency.render":
				c, err := money.NewCurrency(in["code"].(string))
				if err != nil {
					t.Fatal(err)
				}
				want := decodeMap(t, tc.Out.Value)
				if c.Render() != want["render"].(string) || c.String() != want["to_string"].(string) {
					t.Fatalf("render=%q string=%q want=%v", c.Render(), c.String(), want)
				}
			case "currency.to_array":
				c, err := money.NewCurrency(in["code"].(string))
				if err != nil {
					t.Fatal(err)
				}
				gotJSON, err := json.Marshal(c.ToMap())
				if err != nil {
					t.Fatal(err)
				}
				if !jsonEqual(t, gotJSON, tc.Out.Value) {
					t.Fatalf("ToMap JSON mismatch:\ngot:  %s\nwant: %s", gotJSON, tc.Out.Value)
				}
			case "currency.to_json":
				c, err := money.NewCurrency(in["code"].(string))
				if err != nil {
					t.Fatal(err)
				}
				var wantStr string
				if err := json.Unmarshal(tc.Out.Value, &wantStr); err != nil {
					t.Fatal(err)
				}
				gotBytes, err := json.Marshal(c)
				if err != nil {
					t.Fatal(err)
				}
				if !jsonEqual(t, gotBytes, []byte(wantStr)) {
					t.Fatalf("MarshalJSON mismatch:\ngot:  %s\nwant: %s", gotBytes, wantStr)
				}
			case "currency.custom_registry":
				reg, err := money.NewRegistry(map[string]money.CurrencySpec{
					"ABC": {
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
					t.Fatal(err)
				}
				want := decodeMap(t, tc.Out.Value)
				gotCodes := reg.Codes()
				if len(gotCodes) != 1 || gotCodes[0] != "ABC" {
					t.Fatalf("custom registry codes = %v, want [ABC]", gotCodes)
				}
				c, err := reg.Lookup(in["code"].(string))
				if err != nil {
					t.Fatal(err)
				}
				assertCurrencyMatchesFixture(t, tc.ID, c, want["custom"].(map[string]any))
				if _, err := reg.Lookup(in["lookup_missing"].(string)); !errors.Is(err, money.ErrInvalidCurrency) {
					t.Fatalf("expected ErrInvalidCurrency for missing lookup, got %v", err)
				}
			default:
				t.Fatalf("unhandled fn %q", in["fn"])
			}
		})
	}
}

func TestConformanceMoneyConstruct(t *testing.T) {
	f := loadFixtureFile(t, "money-construct.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			in := decodeMap(t, tc.In)
			switch in["fn"].(string) {
			case "money.construct":
				c, err := money.NewCurrency(in["currency"].(string))
				if err != nil {
					t.Fatal(err)
				}
				conv, _ := in["convert"].(bool)
				m, err := constructFromFixtureValue(t, in["amount"], c, conv)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrUnexpectedAmount) {
						t.Fatalf("expected ErrUnexpectedAmount, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("construct failed: %v", err)
				}
				assertMoneyMatchesFixture(t, tc.ID, m, tc.Out.Value)
			case "money.static_factory":
				conv, _ := in["convert"].(bool)
				amtNum, err := in["amount"].(json.Number).Int64()
				if err != nil {
					t.Fatalf("parse factory amount: %v", err)
				}
				m, err := money.FromCode(amtNum, in["currency"].(string), conv)
				if err != nil {
					t.Fatalf("FromCode failed: %v", err)
				}
				assertMoneyMatchesFixture(t, tc.ID, m, tc.Out.Value)
				// Also exercise convert=true directly on FromCode and assert exact scaling.
				mConv, err := money.FromCode(amtNum, in["currency"].(string), true)
				if err != nil {
					t.Fatalf("FromCode(convert=true) failed: %v", err)
				}
				wantConv := money.DecimalFromInt(amtNum).Mul(money.DecimalFromInt(int64(mConv.Currency().Subunit())))
				if !mConv.Amount().Equal(wantConv) {
					t.Fatalf("FromCode(convert=true) = %s, want %s", mConv.Amount(), wantConv)
				}
			case "money.from_money":
				c, err := money.NewCurrency(in["currency"].(string))
				if err != nil {
					t.Fatal(err)
				}
				conv, _ := in["convert"].(bool)
				base, err := constructFromFixtureValue(t, in["amount"], c, false)
				if err != nil {
					t.Fatal(err)
				}
				copied, err := money.FromMoney(base, c, conv)
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, copied, tc.Out.Value)
			case "money.from_closure":
				c, err := money.NewCurrency(in["currency"].(string))
				if err != nil {
					t.Fatal(err)
				}
				conv, _ := in["convert"].(bool)
				d := numToDecimal(t, in["amount"])
				m, err := money.NewWithCallable(func() (money.Decimal, error) { return d, nil }, c, conv)
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, m, tc.Out.Value)
			case "money.static_factory_missing":
				// Go's type system requires an amount parameter; Parse("") fails closed.
				c := money.MustCurrency(in["currency"].(string))
				if _, err := money.Parse("", c, false); !errors.Is(err, money.ErrUnexpectedAmount) {
					t.Fatalf("expected ErrUnexpectedAmount, got %v", err)
				}
			case "money.locale":
				var want string
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				rawLoc, _ := in["set"].(string)
				if gotLoc := money.NormalizeLocale(rawLoc); gotLoc != want {
					t.Fatalf("NormalizeLocale(%q) = %q, want %q", rawLoc, gotLoc, want)
				}
			case "money.same_currency":
				a, _ := money.New(100, money.MustCurrency(in["a"].(string)))
				b, _ := money.New(100, money.MustCurrency(in["b"].(string)))
				var want bool
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if got := a.IsSameCurrency(b); got != want {
					t.Fatalf("IsSameCurrency = %t, want %t", got, want)
				}
			case "money.to_array":
				c := money.MustCurrency(in["currency"].(string))
				m, err := constructFromFixtureValue(t, in["amount"], c, false)
				if err != nil {
					t.Fatal(err)
				}
				obj, err := m.ToObject()
				if err != nil {
					t.Fatal(err)
				}
				gotJSON, err := json.Marshal(obj)
				if err != nil {
					t.Fatal(err)
				}
				if !jsonEqual(t, gotJSON, tc.Out.Value) {
					t.Fatalf("ToObject JSON mismatch:\ngot:  %s\nwant: %s", gotJSON, tc.Out.Value)
				}
			case "money.to_json":
				c := money.MustCurrency(in["currency"].(string))
				m, err := constructFromFixtureValue(t, in["amount"], c, false)
				if err != nil {
					t.Fatal(err)
				}
				var wantStr string
				if err := json.Unmarshal(tc.Out.Value, &wantStr); err != nil {
					t.Fatal(err)
				}
				gotJSON, err := json.Marshal(m)
				if err != nil {
					t.Fatal(err)
				}
				if !jsonEqual(t, gotJSON, []byte(wantStr)) {
					t.Fatalf("MarshalJSON mismatch:\ngot:  %s\nwant: %s", gotJSON, wantStr)
				}
			default:
				t.Fatalf("unhandled fn %q", in["fn"])
			}
		})
	}
}

func TestConformanceMoneyArithmetic(t *testing.T) {
	f := loadFixtureFile(t, "money-arithmetic.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			in := decodeMap(t, tc.In)
			switch in["fn"].(string) {
			case "money.compare":
				a, err := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency_a"].(string)), false)
				if err != nil {
					t.Fatal(err)
				}
				b, err := constructFromFixtureValue(t, in["b"], money.MustCurrency(in["currency_b"].(string)), false)
				if err != nil {
					t.Fatal(err)
				}
				cmp, err := a.Compare(b)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrCurrencyMismatch) {
						t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				want := decodeMap(t, tc.Out.Value)
				eq, _ := a.Equals(b)
				gt, _ := a.GreaterThan(b)
				gte, _ := a.GreaterThanOrEqual(b)
				lt, _ := a.LessThan(b)
				lte, _ := a.LessThanOrEqual(b)
				if cmp != numToInt(t, want["compare"]) ||
					eq != want["equals"].(bool) ||
					gt != want["greater_than"].(bool) ||
					gte != want["greater_than_or_equal"].(bool) ||
					lt != want["less_than"].(bool) ||
					lte != want["less_than_or_equal"].(bool) {
					t.Fatalf("compare mismatch: cmp=%d eq=%t gt=%t gte=%t lt=%t lte=%t want=%v", cmp, eq, gt, gte, lt, lte, want)
				}
			case "money.predicates":
				m, err := constructFromFixtureValue(t, in["amount"], money.MustCurrency(in["currency"].(string)), false)
				if err != nil {
					t.Fatal(err)
				}
				want := decodeMap(t, tc.Out.Value)
				if m.IsZero() != want["is_zero"].(bool) ||
					m.IsPositive() != want["is_positive"].(bool) ||
					m.IsNegative() != want["is_negative"].(bool) {
					t.Fatalf("predicates mismatch: zero=%t pos=%t neg=%t want=%v", m.IsZero(), m.IsPositive(), m.IsNegative(), want)
				}
			case "money.add":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency_a"].(string)), false)
				b, _ := constructFromFixtureValue(t, in["b"], money.MustCurrency(in["currency_b"].(string)), false)
				res, err := a.Add(b)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrCurrencyMismatch) {
						t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.add_scalar":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency"].(string)), false)
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				res, err := a.AddDecimal(numToDecimal(t, in["b"]), mode)
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.subtract":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency_a"].(string)), false)
				b, _ := constructFromFixtureValue(t, in["b"], money.MustCurrency(in["currency_b"].(string)), false)
				res, err := a.Subtract(b)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrCurrencyMismatch) {
						t.Fatalf("expected ErrCurrencyMismatch, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.subtract_scalar":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency"].(string)), false)
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				res, err := a.SubtractDecimal(numToDecimal(t, in["b"]), mode)
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.multiply":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency"].(string)), false)
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				res, err := a.MultiplyWithMode(numToDecimal(t, in["factor"]), mode)
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.divide":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["currency"].(string)), false)
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				res, err := a.DivideWithMode(numToDecimal(t, in["divisor"]), mode)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrDivisionByZero) {
						t.Fatalf("expected ErrDivisionByZero, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.convert":
				a, _ := constructFromFixtureValue(t, in["a"], money.MustCurrency(in["from"].(string)), false)
				to := money.MustCurrency(in["to"].(string))
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				res, err := a.ConvertWithMode(to, numToDecimal(t, in["ratio"]), mode)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrInvalidRoundingMode) {
						t.Fatalf("expected ErrInvalidRoundingMode, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertMoneyMatchesFixture(t, tc.ID, res, tc.Out.Value)
			case "money.round":
				m, _ := money.New(0, money.MustCurrency(in["currency"].(string)))
				mode := money.RoundingMode(numToInt(t, in["mode"]))
				got, err := m.Round(numToDecimal(t, in["value"]), mode)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrInvalidRoundingMode) {
						t.Fatalf("expected ErrInvalidRoundingMode, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				var wantNum json.Number
				dec := json.NewDecoder(bytes.NewReader(tc.Out.Value))
				dec.UseNumber()
				if err := dec.Decode(&wantNum); err != nil {
					t.Fatal(err)
				}
				want := numToDecimal(t, wantNum)
				if !got.Equal(want) {
					t.Fatalf("Round = %s, want %s", got, want)
				}
			case "money.allocate":
				m, err := constructFromFixtureValue(t, in["amount"], money.MustCurrency(in["currency"].(string)), false)
				if err != nil {
					t.Fatal(err)
				}
				rawRatios := in["ratios"].([]any)
				ratios := make([]money.Decimal, len(rawRatios))
				for i, r := range rawRatios {
					ratios[i] = numToDecimal(t, r)
				}
				parts, err := m.AllocateDecimal(ratios)
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrInvalidRatios) {
						t.Fatalf("expected ErrInvalidRatios, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				var wantParts []json.RawMessage
				if err := json.Unmarshal(tc.Out.Value, &wantParts); err != nil {
					t.Fatal(err)
				}
				if len(parts) != len(wantParts) {
					t.Fatalf("len(parts) = %d, want %d", len(parts), len(wantParts))
				}
				for i := range parts {
					assertMoneyMatchesFixture(t, tc.ID+"["+strconv.Itoa(i)+"]", parts[i], wantParts[i])
				}
			default:
				t.Fatalf("unhandled fn %q", in["fn"])
			}
		})
	}
}

func TestConformanceMoneyFormat(t *testing.T) {
	f := loadFixtureFile(t, "money-format.json")
	for _, tc := range f.Cases {
		t.Run(tc.ID, func(t *testing.T) {
			in := decodeMap(t, tc.In)
			c := money.MustCurrency(in["currency"].(string))
			conv, _ := in["convert"].(bool)
			m, err := constructFromFixtureValue(t, in["amount"], c, conv)
			if err != nil {
				t.Fatal(err)
			}
			var want string
			if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
				t.Fatal(err)
			}

			var got string
			switch in["fn"].(string) {
			case "money.format":
				got = m.Format()
			case "money.format_simple":
				got = m.FormatSimple()
			case "money.format_without_zeroes":
				got = m.FormatWithoutZeroes()
			case "money.format_for_humans":
				loc, _ := in["locale"].(string)
				got, err = m.FormatForHumans(loc)
				if err != nil {
					t.Fatalf("FormatForHumans(%q): %v", loc, err)
				}
			case "money.format_locale":
				loc, _ := in["locale"].(string)
				var opts []money.FormatOption
				if mf, ok := in["max_fraction_digits"]; ok && mf != nil {
					opts = append(opts, money.WithMaxFractionDigits(numToInt(t, mf)))
				}
				got, err = m.FormatLocale(loc, opts...)
				if err != nil {
					t.Fatalf("FormatLocale(%q): %v", loc, err)
				}
			default:
				t.Fatalf("unhandled fn %q", in["fn"])
			}
			if got != want {
				t.Errorf("%s: got %q, want %q", tc.ID, got, want)
			}
		})
	}
}

func TestConformanceCasts(t *testing.T) {
	f := loadFixtureFile(t, "laravel-integration.json")
	for _, tc := range f.Cases {
		in := decodeMap(t, tc.In)
		fn := in["fn"].(string)
		if !strings.HasPrefix(fn, "cast.") {
			continue
		}
		t.Run(tc.ID, func(t *testing.T) {
			switch fn {
			case "cast.money_get":
				var mc money.MoneyCast
				err := mc.Scan(in["value"])
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrUnexpectedValue) {
						t.Fatalf("expected ErrUnexpectedValue, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatalf("MoneyCast.Scan: %v", err)
				}
				assertMoneyMatchesFixture(t, tc.ID, mc.Money, tc.Out.Value)
			case "cast.money_set":
				c := money.MustCurrency(in["currency"].(string))
				m, err := constructFromFixtureValue(t, in["amount"], c, false)
				if err != nil {
					t.Fatal(err)
				}
				val, err := (money.MoneyCast{Money: m}).Value()
				if err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if val != want {
					t.Fatalf("MoneyCast.Value = %q, want %q", val, want)
				}
			case "cast.money_set_invalid":
				if _, err := (money.MoneyCast{}).Value(); !errors.Is(err, money.ErrUnexpectedValue) {
					t.Fatalf("expected ErrUnexpectedValue for zero MoneyCast, got %v", err)
				}
			case "cast.currency_get":
				var cc money.CurrencyCast
				err := cc.Scan(in["value"])
				if !tc.Out.OK {
					if !errors.Is(err, money.ErrUnexpectedValue) {
						t.Fatalf("expected ErrUnexpectedValue, got %v", err)
					}
					return
				}
				if err != nil {
					t.Fatal(err)
				}
				assertCurrencyMatchesFixture(t, tc.ID, cc.Currency, decodeMap(t, tc.Out.Value))
			case "cast.currency_set":
				c := money.MustCurrency(in["currency"].(string))
				val, err := (money.CurrencyCast{Currency: c}).Value()
				if err != nil {
					t.Fatal(err)
				}
				var want string
				if err := json.Unmarshal(tc.Out.Value, &want); err != nil {
					t.Fatal(err)
				}
				if val != want {
					t.Fatalf("CurrencyCast.Value = %q, want %q", val, want)
				}
			case "cast.currency_set_invalid":
				if _, err := (money.CurrencyCast{}).Value(); !errors.Is(err, money.ErrUnexpectedValue) {
					t.Fatalf("expected ErrUnexpectedValue for zero CurrencyCast, got %v", err)
				}
			default:
				t.Fatalf("unhandled cast fn %q", fn)
			}
		})
	}
}

func jsonEqual(t *testing.T, a, b []byte) bool {
	t.Helper()
	var va, vb any
	da := json.NewDecoder(bytes.NewReader(a))
	da.UseNumber()
	if err := da.Decode(&va); err != nil {
		t.Fatalf("decode a: %v (%s)", err, a)
	}
	db := json.NewDecoder(bytes.NewReader(b))
	db.UseNumber()
	if err := db.Decode(&vb); err != nil {
		t.Fatalf("decode b: %v (%s)", err, b)
	}
	na, _ := json.Marshal(va)
	nb, _ := json.Marshal(vb)
	return bytes.Equal(na, nb)
}
