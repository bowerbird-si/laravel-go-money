package laravelmoney_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"os"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

func Example() {
	dir, err := os.MkdirTemp("", "laravelmoney-example-*")
	if err != nil {
		panic(err)
	}
	defer func() { _ = os.RemoveAll(dir) }()

	app, err := laravel.New(laravel.Options{
		Env: config.NewEnv(map[string]string{"APP_BASE_PATH": dir, "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{
			laravelmoney.New(func(cfg *laravelmoney.Config) {
				cfg.DefaultCurrency = "USD"
			}),
		},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/price", func(r *web.Request) *web.Response {
					m, err := laravelmoney.Money(r.Context(), 500)
					if err != nil {
						return web.Fail(err)
					}
					return web.Text(m.Format())
				})
			},
		},
	})
	if err != nil {
		panic(err)
	}
	defer func() { _ = app.Close() }()

	rec := httptest.NewRecorder()
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/price", nil))
	fmt.Println(rec.Body.String())
	// Output:
	// $5.00
}
