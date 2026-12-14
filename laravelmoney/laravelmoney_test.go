package laravelmoney_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-money"
	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

func TestPackageDefaultsHelpersAndEnv(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{
			"APP_BASE_PATH":           t.TempDir(),
			"APP_URL":                 "https://example.test",
			"MONEY_DEFAULTS_CURRENCY": "EUR",
			"MONEY_DEFAULTS_CONVERT":  "true",
			"APP_LOCALE":              "nl-NL",
		}),
		Packages: []laravel.Package{laravelmoney.New()},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/check", func(r *web.Request) *web.Response {
					ctx := r.Context()
					cfg := laravelmoney.ConfigFrom(ctx)
					if cfg.DefaultCurrency != "EUR" || !cfg.DefaultConvert || cfg.Locale != "nl_NL" {
						t.Errorf("unexpected env config: %+v", cfg)
					}
					m, err := laravelmoney.Money(ctx, 25)
					if err != nil {
						return web.Fail(err)
					}
					c, err := laravelmoney.Currency(ctx)
					if err != nil {
						return web.Fail(err)
					}
					human, err := laravelmoney.FormatForHumans(ctx, m)
					if err != nil {
						return web.Fail(err)
					}
					return web.Text(m.Format() + "|" + c.Render() + "|" + human)
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/check", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	if got := rec.Body.String(); got != "€25,00|EUR (Euro)|€25" {
		t.Fatalf("got %q, want €25,00|EUR (Euro)|€25", got)
	}
}

type currencyForm struct {
	Currency any `json:"currency"`
}

func (f *currencyForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Currency, laravelmoney.CurrencyCodeRule()),
	)
}

type currencyRuleForm struct {
	Currency any `json:"currency"`
}

func (f *currencyRuleForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.Currency, laravelmoney.CurrencyRule()),
	)
}

func TestValidationRulesCaseSensitivityAndCustomCurrencies(t *testing.T) {
	customSpecs := map[string]money.CurrencySpec{
		"USD": {
			Name:               "US Dollar",
			NumericCode:        840,
			Precision:          2,
			Subunit:            100,
			Symbol:             "$",
			SymbolFirst:        true,
			DecimalMark:        ".",
			ThousandsSeparator: ",",
		},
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
	}

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.CurrencySpecs = customSpecs
			}),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/validate", func(r *web.Request) *web.Response {
					ctx := r.Context()

					// currency_code is case-sensitive (PHP ValidatorTest).
					for _, tc := range []struct {
						name string
						val  any
						pass bool
					}{
						{"valid USD", "USD", true},
						{"valid custom ABC", "ABC", true},
						{"lowercase fails", "usd", false},
						{"unknown fails", "XYZ", false},
						{"EUR absent from custom registry", "EUR", false},
						{"int fails", 840, false},
						{"bool fails", true, false},
						{"slice fails", []string{"USD"}, false},
					} {
						f := &currencyForm{Currency: tc.val}
						errs, err := validation.Validate(ctx, f)
						if err != nil {
							t.Errorf("CurrencyCodeRule(%s) unexpected error: %v", tc.name, err)
						}
						if (len(errs) == 0) != tc.pass {
							t.Errorf("CurrencyCodeRule(%s): errs=%v, want pass=%t", tc.name, errs, tc.pass)
						}
					}

					// CurrencyRule is case-insensitive (PHP CurrencyRuleTest).
					for _, tc := range []struct {
						name string
						val  any
						pass bool
					}{
						{"uppercase USD", "USD", true},
						{"lowercase usd", "usd", true},
						{"mixed AbC", "AbC", true},
						{"unknown rad", "rad", false},
						{"int fails", 840, false},
					} {
						f := &currencyRuleForm{Currency: tc.val}
						errs, err := validation.Validate(ctx, f)
						if err != nil {
							t.Errorf("CurrencyRule(%s) unexpected error: %v", tc.name, err)
						}
						if (len(errs) == 0) != tc.pass {
							t.Errorf("CurrencyRule(%s): errs=%v, want pass=%t", tc.name, errs, tc.pass)
						}
					}
					return web.Text("ok")
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/validate", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}

func TestInvalidDefaultCurrencyFailsStartup(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.DefaultCurrency = "UNKNOWN"
			}),
		},
	})
	if err == nil {
		t.Fatal("expected startup error for unknown default currency")
	}
}

func TestInvalidLocaleFailsStartupAndRegistrySnapshotIsolated(t *testing.T) {
	_, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir()}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.Locale = "zz_ZZ_INVALID"
			}),
		},
	})
	if err == nil {
		t.Fatal("expected startup error for unsupported locale")
	}

	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{laravelmoney.New()},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/iso", func(r *web.Request) *web.Response {
					svc := laravelmoney.From(r.Context())
					reg := svc.Registry()
					*reg = money.Registry{}
					if svc.Registry().Len() != 171 {
						t.Errorf("service registry mutated through pointer: len=%d", svc.Registry().Len())
					}
					if _, err := svc.MoneyAny(100, money.Currency{}); err == nil {
						t.Errorf("expected error for zero-value money.Currency{} in MoneyAny")
					}
					return web.Text("ok")
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/iso", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
