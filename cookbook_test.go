package money_test

import (
	"testing"

	"github.com/bowerbird-si/laravel-go-money"
)

func TestCookbookSplitInvoiceAndConvertAndCast(t *testing.T) {
	// Recipe 1: split invoice without losing a cent.
	usd := money.MustCurrency("USD")
	total, err := money.Parse("$100.00", usd, true)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	installments, err := total.Allocate([]int64{1, 1, 1})
	if err != nil {
		t.Fatalf("Allocate: %v", err)
	}
	if installments[0].Format() != "$33.34" || installments[1].Format() != "$33.33" || installments[2].Format() != "$33.33" {
		t.Fatalf("unexpected installments: %v", installments)
	}
	sum, err := money.New(0, usd)
	if err != nil {
		t.Fatalf("New(0): %v", err)
	}
	for _, part := range installments {
		sum, err = sum.Add(part)
		if err != nil {
			t.Fatalf("Add: %v", err)
		}
	}
	if sum.Format() != "$100.00" {
		t.Fatalf("sum = %s, want $100.00", sum.Format())
	}

	// Recipe 2: convert USD -> JPY with RoundHalfEven and FormatLocale("ja_JP").
	jpy := money.MustCurrency("JPY")
	charge, err := money.New(100, usd)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	converted, err := charge.ConvertWithMode(jpy, money.MustDecimal("1.555"), money.RoundHalfEven)
	if err != nil {
		t.Fatalf("ConvertWithMode: %v", err)
	}
	if converted.Format() != "¥156" {
		t.Fatalf("converted.Format() = %q, want ¥156", converted.Format())
	}
	localized, err := converted.FormatLocale("ja_JP")
	if err != nil {
		t.Fatalf("FormatLocale: %v", err)
	}
	if localized != "￥156" {
		t.Fatalf("localized = %q, want ￥156", localized)
	}

	// Recipe 3: MoneyCast round-trip.
	price, err := money.New(1200, usd)
	if err != nil {
		t.Fatalf("New: %v", err)
	}
	encoded, err := (money.MoneyCast{Money: price}).Value()
	if err != nil {
		t.Fatalf("MoneyCast.Value: %v", err)
	}
	if encoded != `{"amount":1200,"currency":"USD"}` {
		t.Fatalf("encoded = %v", encoded)
	}
	var loaded money.MoneyCast
	if err := loaded.Scan(encoded); err != nil {
		t.Fatalf("MoneyCast.Scan: %v", err)
	}
	if loaded.Money.Format() != "$12.00" {
		t.Fatalf("loaded = %q, want $12.00", loaded.Money.Format())
	}
}
