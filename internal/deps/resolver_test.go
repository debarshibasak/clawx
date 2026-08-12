package deps

import (
	"fmt"
	"reflect"
	"testing"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// fakePath stubs the PATH lookup for the duration of a test, treating the
// named binaries as present and everything else as missing.
func fakePath(t *testing.T, present ...string) {
	t.Helper()
	set := make(map[string]bool, len(present))
	for _, p := range present {
		set[p] = true
	}
	orig := lookPath
	lookPath = func(bin string) (string, error) {
		if set[bin] {
			return "/usr/bin/" + bin, nil
		}
		return "", fmt.Errorf("%s: not found", bin)
	}
	t.Cleanup(func() { lookPath = orig })
}

func testResolver(installed []string, entries ...pkg.RegistryEntry) *Resolver {
	db := &pkg.InstalledDB{Packages: map[string]pkg.InstalledRecord{}}
	for _, name := range installed {
		db.Packages[name] = pkg.InstalledRecord{Name: name}
	}
	return New(map[string]*pkg.RegistryIndex{
		"https://example.test": {Packages: entries},
	}, db)
}

func entry(name string, dependsOn, provides []string) pkg.RegistryEntry {
	return pkg.RegistryEntry{Name: name, DependsOn: dependsOn, Provides: provides}
}

func TestResolveReturnsMissingDeps(t *testing.T) {
	fakePath(t) // nothing on PATH
	r := testResolver(nil,
		entry("app", []string{"install-docker"}, nil),
		entry("install-docker", nil, []string{"docker"}),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if want := []string{"install-docker"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Resolve = %v, want %v", got, want)
	}
}

func TestResolveSkipsDepAlreadyOnPath(t *testing.T) {
	fakePath(t, "docker")
	r := testResolver(nil,
		entry("app", []string{"install-docker"}, nil),
		entry("install-docker", nil, []string{"docker"}),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("docker is on PATH, want no missing deps, got %v", got)
	}
}

func TestResolveSkipsDepRecordedAsInstalled(t *testing.T) {
	fakePath(t) // nothing on PATH — installed.json is the only evidence
	r := testResolver([]string{"install-lens"},
		entry("app", []string{"install-lens"}, nil),
		entry("install-lens", nil, nil), // GUI app: declares no binaries
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("dep is in installed.json, want no missing deps, got %v", got)
	}
}

func TestResolveRequiresEveryProvidedBinary(t *testing.T) {
	fakePath(t, "rustc") // cargo missing
	r := testResolver(nil,
		entry("app", []string{"install-rustup"}, nil),
		entry("install-rustup", nil, []string{"cargo", "rustc"}),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if want := []string{"install-rustup"}; !reflect.DeepEqual(got, want) {
		t.Errorf("a partial toolchain must not count as satisfied: got %v, want %v", got, want)
	}
}

// A package that declares no `provides` can never be satisfied by PATH — there
// is nothing to look for, so an empty list must not read as "all present".
func TestEmptyProvidesIsNeverSatisfiedByPath(t *testing.T) {
	fakePath(t, "anything")
	r := testResolver(nil,
		entry("app", []string{"install-dbeaver"}, nil),
		entry("install-dbeaver", nil, nil),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if want := []string{"install-dbeaver"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Resolve = %v, want %v", got, want)
	}
}

// If docker is already on the machine, install-docker's own prerequisites are
// moot and must not be dragged into the install list.
func TestSatisfiedDepPrunesItsOwnSubtree(t *testing.T) {
	fakePath(t, "docker")
	r := testResolver(nil,
		entry("app", []string{"install-docker"}, nil),
		entry("install-docker", []string{"install-curl"}, []string{"docker"}),
		entry("install-curl", nil, []string{"curl"}),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if len(got) != 0 {
		t.Errorf("want the whole subtree pruned, got %v", got)
	}
}

func TestResolveOrdersDepsBeforeDependents(t *testing.T) {
	fakePath(t)
	r := testResolver(nil,
		entry("app", []string{"install-act"}, nil),
		entry("install-act", []string{"install-docker"}, []string{"act"}),
		entry("install-docker", nil, []string{"docker"}),
	)

	got, err := r.Resolve("app")
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	if want := []string{"install-docker", "install-act"}; !reflect.DeepEqual(got, want) {
		t.Errorf("Resolve = %v, want %v", got, want)
	}
}

func TestResolveDetectsCycle(t *testing.T) {
	fakePath(t)
	r := testResolver(nil,
		entry("a", []string{"b"}, nil),
		entry("b", []string{"a"}, nil),
	)

	if _, err := r.Resolve("a"); err == nil {
		t.Fatal("want a cycle error, got nil")
	}
}

func TestResolveErrorsOnUnknownDep(t *testing.T) {
	fakePath(t)
	r := testResolver(nil, entry("app", []string{"nope"}, nil))

	if _, err := r.Resolve("app"); err == nil {
		t.Fatal("want an error for a dep missing from every registry, got nil")
	}
}

func TestSatisfied(t *testing.T) {
	fakePath(t, "kubectl")
	r := testResolver([]string{"install-lens"},
		entry("install-kubectl", nil, []string{"kubectl"}),
		entry("install-helm", nil, []string{"helm"}),
		entry("install-lens", nil, nil),
	)

	for name, want := range map[string]bool{
		"install-kubectl": true,  // on PATH
		"install-lens":    true,  // in installed.json
		"install-helm":    false, // neither
		"install-nothing": false, // not in any registry
	} {
		if got := r.Satisfied(name); got != want {
			t.Errorf("Satisfied(%q) = %v, want %v", name, got, want)
		}
	}
}

func TestPresentOnSystem(t *testing.T) {
	fakePath(t, "docker", "rustc")
	indexes := map[string]*pkg.RegistryIndex{
		"r": {Packages: []pkg.RegistryEntry{
			entry("install-docker", nil, []string{"docker"}),
			entry("install-rustup", nil, []string{"cargo", "rustc"}), // cargo missing
			entry("install-helm", nil, []string{"helm"}),
			entry("install-lens", nil, nil), // declares nothing
		}},
	}

	got := PresentOnSystem(indexes)
	if want := []string{"install-docker"}; !reflect.DeepEqual(got, want) {
		t.Errorf("PresentOnSystem = %v, want %v", got, want)
	}
}
