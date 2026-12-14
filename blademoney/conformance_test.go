package blademoney_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/bowerbird-si/goblade"

	"github.com/bowerbird-si/laravel-go-money/blademoney"
)

func TestConformanceBladeDirectivesAndComponents(t *testing.T) {
	raw, err := os.ReadFile(filepath.Join("..", "testdata", "conformance", "laravel-integration.json"))
	if err != nil {
		t.Fatalf("read fixture: %v", err)
	}
	var f struct {
		Cases []struct {
			ID  string          `json:"id"`
			In  json.RawMessage `json:"in"`
			Out struct {
				OK    bool            `json:"ok"`
				Value json.RawMessage `json:"value"`
			} `json:"out"`
		} `json:"cases"`
	}
	if err := json.Unmarshal(raw, &f); err != nil {
		t.Fatal(err)
	}

	engine := goblade.New(blademoney.Options(nil)...)
	for _, tc := range f.Cases {
		dec := json.NewDecoder(bytes.NewReader(tc.In))
		dec.UseNumber()
		var in map[string]any
		if err := dec.Decode(&in); err != nil {
			t.Fatal(err)
		}
		fn := in["fn"].(string)
		switch fn {
		case "helper.money":
			t.Run(tc.ID, func(t *testing.T) {
				var out map[string]any
				_ = json.Unmarshal(tc.Out.Value, &out)
				want := out["formatted"].(string)
				amt := in["amount"].(json.Number).String()
				cur, hasCur := in["currency"].(string)
				conv, hasConv := in["convert"].(bool)

				var dirTpl, compTpl string
				switch {
				case hasCur && hasConv:
					dirTpl = fmt.Sprintf(`@money(%s, %q, %t)`, amt, cur, conv)
					if conv {
						compTpl = fmt.Sprintf(`<x-money amount=%q currency=%q convert />`, amt, cur)
					} else {
						compTpl = fmt.Sprintf(`<x-money amount=%q currency=%q />`, amt, cur)
					}
				case hasCur:
					dirTpl = fmt.Sprintf(`@money(%s, %q)`, amt, cur)
					compTpl = fmt.Sprintf(`<x-money amount=%q currency=%q />`, amt, cur)
				default:
					dirTpl = fmt.Sprintf(`@money(%s)`, amt)
					compTpl = fmt.Sprintf(`<x-money amount=%q />`, amt)
				}

				if got, err := engine.RenderString(dirTpl, nil); err != nil || got != want {
					t.Errorf("directive %s = %q (err=%v), want %q", dirTpl, got, err, want)
				}
				if got, err := engine.RenderString(compTpl, nil); err != nil || got != want {
					t.Errorf("component %s = %q (err=%v), want %q", compTpl, got, err, want)
				}
			})
		case "helper.currency":
			t.Run(tc.ID, func(t *testing.T) {
				var out map[string]any
				_ = json.Unmarshal(tc.Out.Value, &out)
				want := out["render"].(string)
				cur, hasCur := in["currency"].(string)
				var dirTpl, compTpl string
				if hasCur && cur != "" {
					dirTpl = fmt.Sprintf(`@currency(%q)`, cur)
					compTpl = fmt.Sprintf(`<x-currency currency=%q />`, cur)
				} else {
					dirTpl = `@currency()`
					compTpl = `<x-currency />`
				}
				if got, err := engine.RenderString(dirTpl, nil); err != nil || got != want {
					t.Errorf("directive %s = %q (err=%v), want %q", dirTpl, got, err, want)
				}
				if got, err := engine.RenderString(compTpl, nil); err != nil || got != want {
					t.Errorf("component %s = %q (err=%v), want %q", compTpl, got, err, want)
				}
			})
		}
	}
}
