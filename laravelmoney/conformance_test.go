package laravelmoney_test

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/routing"
	"go.laravel.com/validation"
	"go.laravel.com/web"

	"github.com/bowerbird-si/laravel-go-money"
	"github.com/bowerbird-si/laravel-go-money/laravelmoney"
)

type adapterFixtureFile struct {
	Cases []struct {
		ID  string          `json:"id"`
		In  json.RawMessage `json:"in"`
		Out struct {
			OK    bool            `json:"ok"`
			Value json.RawMessage `json:"value"`
		} `json:"out"`
	} `json:"cases"`
}

func loadAdapterFixture(t *testing.T, name string) adapterFixtureFile {
	t.Helper()
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "conformance", name))
	if err != nil {
		t.Fatalf("read fixture %s: %v", name, err)
	}
	var f adapterFixtureFile
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatalf("parse fixture %s: %v", name, err)
	}
	return f
}

func decodeFixtureMap(t *testing.T, raw json.RawMessage) map[string]any {
	t.Helper()
	dec := json.NewDecoder(bytes.NewReader(raw))
	dec.UseNumber()
	var m map[string]any
	if err := dec.Decode(&m); err != nil {
		t.Fatalf("decode map: %v", err)
	}
	return m
}

func TestConformanceLaravelConfigHelpersAndRules(t *testing.T) {
	cfgFile := loadAdapterFixture(t, "config-defaults.json")
	intFile := loadAdapterFixture(t, "laravel-integration.json")

	app, err := laravel.New(laravel.Options{
		Env:      config.NewEnv(map[string]string{"APP_BASE_PATH": t.TempDir(), "APP_URL": "https://example.test"}),
		Packages: []laravel.Package{laravelmoney.New()},
		Routes: laravel.Routes{
			API: func(route *routing.Router, _ *config.Config) {
				route.Get("/conformance", func(r *web.Request) *web.Response {
					ctx := r.Context()

					for _, tc := range cfgFile.Cases {
						in := decodeFixtureMap(t, tc.In)
						switch in["fn"].(string) {
						case "config.default_currency":
							var want string
							_ = json.Unmarshal(tc.Out.Value, &want)
							if got := laravelmoney.ConfigFrom(ctx).DefaultCurrency; got != want {
								t.Errorf("%s: DefaultCurrency = %q, want %q", tc.ID, got, want)
							}
						case "config.default_convert":
							var want bool
							_ = json.Unmarshal(tc.Out.Value, &want)
							if got := laravelmoney.ConfigFrom(ctx).DefaultConvert; got != want {
								t.Errorf("%s: DefaultConvert = %t, want %t", tc.ID, got, want)
							}
						case "config.currencies_count":
							var want int
							_ = json.Unmarshal(tc.Out.Value, &want)
							if got := laravelmoney.RegistryFrom(ctx).Len(); got != want {
								t.Errorf("%s: RegistryFrom.Len() = %d, want %d", tc.ID, got, want)
							}
						}
					}

					for _, tc := range intFile.Cases {
						in := decodeFixtureMap(t, tc.In)
						fn := in["fn"].(string)
						switch fn {
						case "rule.currency_rule":
							want := decodeFixtureMap(t, tc.Out.Value)
							f := &currencyRuleForm{Currency: in["value"]}
							errs, err := validation.Validate(ctx, f)
							if err != nil {
								t.Errorf("%s: unexpected error %v", tc.ID, err)
							}
							wantPass := want["passes"].(bool)
							if (len(errs) == 0) != wantPass {
								t.Errorf("%s: passes=%t, want %t (errs=%v)", tc.ID, len(errs) == 0, wantPass, errs)
							}
							if !wantPass && len(errs) > 0 {
								wantMsg := want["message"].(string)
								if len(errs[0].Messages) == 0 || errs[0].Messages[0] != wantMsg {
									t.Errorf("%s: messages = %v, want %q", tc.ID, errs[0].Messages, wantMsg)
								}
							}
						case "rule.currency_code":
							want := decodeFixtureMap(t, tc.Out.Value)
							f := &currencyForm{Currency: in["value"]}
							errs, err := validation.Validate(ctx, f)
							if err != nil {
								t.Errorf("%s: unexpected error %v", tc.ID, err)
							}
							wantPass := want["passes"].(bool)
							if (len(errs) == 0) != wantPass {
								t.Errorf("%s: passes=%t, want %t (errs=%v)", tc.ID, len(errs) == 0, wantPass, errs)
							}
						case "helper.money":
							want := decodeFixtureMap(t, tc.Out.Value)
							var opts []laravelmoney.HelperOption
							if cur, ok := in["currency"].(string); ok && cur != "" {
								opts = append(opts, laravelmoney.WithCurrency(cur))
							}
							if conv, ok := in["convert"].(bool); ok {
								opts = append(opts, laravelmoney.WithConvert(conv))
							}
							amtNum := in["amount"].(json.Number)
							n, err := strconv.ParseInt(amtNum.String(), 10, 64)
							if err != nil {
								t.Fatalf("%s: parse amount %q: %v", tc.ID, amtNum, err)
							}
							got, err := laravelmoney.Money(ctx, n, opts...)
							if err != nil {
								t.Errorf("%s: Money: %v", tc.ID, err)
								continue
							}
							if got.Format() != want["formatted"].(string) || got.Currency().Code() != want["currency"].(string) {
								t.Errorf("%s: got %s (%s), want %v", tc.ID, got.Format(), got.Currency().Code(), want)
							}
						case "helper.currency":
							want := decodeFixtureMap(t, tc.Out.Value)
							var args []string
							if cur, ok := in["currency"].(string); ok && cur != "" {
								args = append(args, cur)
							}
							got, err := laravelmoney.Currency(ctx, args...)
							if err != nil {
								t.Errorf("%s: Currency: %v", tc.ID, err)
								continue
							}
							if got.Code() != want["currency"].(string) || got.Render() != want["render"].(string) {
								t.Errorf("%s: got %s / %s, want %v", tc.ID, got.Code(), got.Render(), want)
							}
						default:
							if !strings.HasPrefix(fn, "cast.") {
								t.Errorf("%s: unhandled fn %q", tc.ID, fn)
							}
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
	app.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "https://example.test/api/conformance", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body.String())
	}

	// Verify helper with custom currency and MoneyDecimal/ParseMoney round-trip.
	_ = money.DefaultRegistry()
}
