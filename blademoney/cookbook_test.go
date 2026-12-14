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

	"github.com/bowerbird-si/laravel-go-money/blademoney"
	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

func TestCookbookRenderReceiptInGoblade(t *testing.T) {
	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.DefaultCurrency = "EUR"
			}),
			blade.Package(
				blade.WithPrependedLoader(goblade.MemoryLoader(map[string]string{
					"receipt": `@money(500) · <x-money amount="1000" convert /> · <x-currency />`,
				})),
				blademoney.LaravelOptions(nil),
			),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/receipt", func(r *web.Request) *web.Response {
					out, err := blade.Render(r.Context(), "receipt", nil)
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
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/receipt", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}
	want := "€5,00 · €1.000,00 · EUR (Euro)"
	if got := rec.Body.String(); got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}
