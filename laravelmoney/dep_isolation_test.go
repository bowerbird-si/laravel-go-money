package laravelmoney

import (
	"os/exec"
	"strings"
	"testing"
)

func TestLaravelAdapterDoesNotDependOnGoblade(t *testing.T) {
	out, err := exec.Command("go", "list", "-deps", "-f",
		"{{if and (not .Standard) .Module}}{{.Module.Path}}{{end}}", ".").CombinedOutput()
	if err != nil {
		t.Fatalf("go list: %v\n%s", err, out)
	}
	for _, module := range strings.Fields(string(out)) {
		if strings.HasPrefix(module, "github.com/bowerbird-si/goblade") {
			t.Errorf("laravelmoney must not depend on goblade, found %s", module)
		}
	}
}
