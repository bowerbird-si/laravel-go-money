package blademoney_test

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/bowerbird-si/goblade"
	blade "github.com/bowerbird-si/goblade/laravel"
	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-money"
	"github.com/bowerbird-si/laravel-go-money/blademoney"
	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

func TestStandaloneDirectivesComponentsAndHelpers(t *testing.T) {
	engine := goblade.New(blademoney.Options(nil)...)

	cases := []struct {
		name string
		tpl  string
		want string
	}{
		{"money directive default", `@money(500)`, `$5.00`},
		{"money directive USD", `@money(500, "USD")`, `$5.00`},
		{"money directive convert", `@money(500, "USD", true)`, `$500.00`},
		{"currency directive", `@currency("USD")`, `USD (US Dollar)`},
		{"currency directive default", `@currency()`, `USD (US Dollar)`},
		{"money component default", `<x-money amount="1000" />`, `$10.00`},
		{"money component convert", `<x-money amount="1000" convert />`, `$1,000.00`},
		{"money component GBP convert", `<x-money amount="1000" currency="GBP" convert />`, `£1,000.00`},
		{"currency component", `<x-currency currency="USD" />`, `USD (US Dollar)`},
		{"helper money", `{{ money(500, "USD") }}`, `$5.00`},
		{"helper currency", `{{ currency("TRY") }}`, `TRY (Turkish Lira)`},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.RenderString(tc.tpl, nil)
			if err != nil {
				t.Fatalf("RenderString(%q): %v", tc.tpl, err)
			}
			if got != tc.want {
				t.Errorf("RenderString(%q) = %q, want %q", tc.tpl, got, tc.want)
			}
		})
	}
}

func TestBladeEscapesUntrustedCurrencyMetadata(t *testing.T) {
	reg, err := money.NewRegistry(map[string]money.CurrencySpec{
		"XSS": {
			Name:               `<script>alert(1)</script>`,
			NumericCode:        999,
			Precision:          2,
			Subunit:            100,
			Symbol:             `<b>$</b>`,
			SymbolFirst:        true,
			DecimalMark:        ".",
			ThousandsSeparator: ",",
		},
	})
	if err != nil {
		t.Fatalf("NewRegistry: %v", err)
	}
	engine := goblade.New(blademoney.Options(&blademoney.Config{
		Registry:        reg,
		DefaultCurrency: "XSS",
	})...)

	for _, tc := range []struct {
		name string
		tpl  string
		want string
	}{
		{"directive money", `@money(500, "XSS")`, `&lt;b&gt;$&lt;/b&gt;5.00`},
		{"directive currency", `@currency("XSS")`, `XSS (&lt;script&gt;alert(1)&lt;/script&gt;)`},
		{"component money", `<x-money amount="500" currency="XSS" />`, `&lt;b&gt;$&lt;/b&gt;5.00`},
		{"component currency", `<x-currency currency="XSS" />`, `XSS (&lt;script&gt;alert(1)&lt;/script&gt;)`},
		{"helper money", `{{ money(500, "XSS") }}`, `&lt;b&gt;$&lt;/b&gt;5.00`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.RenderString(tc.tpl, nil)
			if err != nil {
				t.Fatalf("RenderString(%q): %v", tc.tpl, err)
			}
			if got != tc.want {
				t.Errorf("got %q, want %q", got, tc.want)
			}
		})
	}
}

func TestLaravelBladeIntegrationUsesAppConfig(t *testing.T) {
	loader := goblade.MemoryLoader(map[string]string{
		"invoice": `@money(500) | <x-money amount="1000" convert /> | @currency()`,
	})
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.DefaultCurrency = "EUR"
			}),
			blade.Package(
				blade.WithPrependedLoader(loader),
				blademoney.LaravelOptions(nil),
			),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/invoice", func(r *web.Request) *web.Response {
					out, err := blade.Render(r.Context(), "invoice", nil)
					if err != nil {
						return web.Fail(err)
					}
					return web.HTML(out)
				})
			},
		},
	})
	if err != nil {
		t.Fatalf("laravel.New: %v", err)
	}
	t.Cleanup(func() { _ = app.Close() })

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/invoice", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	want := "€5,00 | €1.000,00 | EUR (Euro)"
	if got := rec.Body.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestBladeComponentPropAndSlotCollisionCannotShadowOutput(t *testing.T) {
	engine := goblade.New(blademoney.Options(nil)...)
	for _, tc := range []struct {
		name string
		tpl  string
		want string
	}{
		{"money text prop", `<x-money amount="500" text="hijack" />`, `$5.00`},
		{"money Text prop", `<x-money amount="500" Text="hijack" />`, `$5.00`},
		{"money component prop", `<x-money amount="500" component="hijack" />`, `$5.00`},
		{"money text slot", `<x-money amount="500"><x-slot:text>hijack</x-slot></x-money>`, `$5.00`},
		{"money component slot", `<x-money amount="500"><x-slot:component>hijack</x-slot></x-money>`, `$5.00`},
		{"currency text prop", `<x-currency currency="USD" text="hijack" />`, `USD (US Dollar)`},
		{"currency component prop", `<x-currency currency="USD" component="hijack" />`, `USD (US Dollar)`},
		{"currency text slot", `<x-currency currency="USD"><x-slot:text>hijack</x-slot></x-currency>`, `USD (US Dollar)`},
		{"currency component slot", `<x-currency currency="USD"><x-slot:component>hijack</x-slot></x-currency>`, `USD (US Dollar)`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			got, err := engine.RenderString(tc.tpl, nil)
			if err != nil {
				t.Fatalf("RenderString(%q): %v", tc.tpl, err)
			}
			if got != tc.want {
				t.Errorf("RenderString(%q) = %q, want %q", tc.tpl, got, tc.want)
			}
		})
	}

	// Explicit invalid Currency{} passed to helper must fail closed.
	if _, err := engine.RenderString(`{{ money(500, badCur) }}`, map[string]any{"badCur": money.Currency{}}); err == nil {
		t.Fatal("expected error for invalid zero-value money.Currency{} in money() helper")
	}
}
