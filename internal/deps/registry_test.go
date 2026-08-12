package deps

import (
	"os"
	"testing"

	"github.com/adaptive-scale/clawx/internal/pkg"
	"gopkg.in/yaml.v3"
)

func TestShippedRegistryResolves(t *testing.T) {
	raw, err := os.ReadFile("../../registry/index.yaml")
	if err != nil {
		t.Fatal(err)
	}
	var idx pkg.RegistryIndex
	if err := yaml.Unmarshal(raw, &idx); err != nil {
		t.Fatal(err)
	}
	fakePath(t) // pretend a bare machine: nothing installed, nothing on PATH
	r := New(map[string]*pkg.RegistryIndex{"r": &idx},
		&pkg.InstalledDB{Packages: map[string]pkg.InstalledRecord{}})

	deepest, deepestName := 0, ""
	for _, e := range idx.Packages {
		got, err := r.Resolve(e.Name)
		if err != nil {
			t.Errorf("%s: %v", e.Name, err)
			continue
		}
		if len(got) > deepest {
			deepest, deepestName = len(got), e.Name
		}
	}
	t.Logf("%d packages; largest install fan-out: %s needs %d deps", len(idx.Packages), deepestName, deepest)
}
