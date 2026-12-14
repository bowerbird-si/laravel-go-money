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

	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

type payoutForm struct {
	StrictCode string `json:"strict_code"`
	LooseCode  string `json:"loose_code"`
}

func (f *payoutForm) Rules() validation.Rules {
	return validation.For(f,
		rule.Field(&f.StrictCode, laravelmoney.CurrencyCodeRule()),
		rule.Field(&f.LooseCode, laravelmoney.CurrencyRule()),
	)
}

func TestCookbookValidateCurrencyCodes(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{laravelmoney.New()},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/payout-check", func(r *web.Request) *web.Response {
					okForm := &payoutForm{StrictCode: "USD", LooseCode: "eur"}
					errs, err := validation.Validate(r.Context(), okForm)
					if err != nil || len(errs) != 0 {
						t.Errorf("valid form failed: errs=%v err=%v", errs, err)
					}
					badForm := &payoutForm{StrictCode: "usd", LooseCode: "zzz"}
					errs, err = validation.Validate(r.Context(), badForm)
					if err != nil || len(errs) != 2 {
						t.Errorf("invalid form expected 2 errors: errs=%v err=%v", errs, err)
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
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/payout-check", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
}
