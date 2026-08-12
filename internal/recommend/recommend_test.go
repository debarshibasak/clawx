package recommend

import (
	"strings"
	"testing"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

func catalog(entries ...pkg.RegistryEntry) map[string]*pkg.RegistryIndex {
	return map[string]*pkg.RegistryIndex{
		"http://registry.test": {Packages: entries},
	}
}

func installedDB(names ...string) *pkg.InstalledDB {
	db := &pkg.InstalledDB{Packages: map[string]pkg.InstalledRecord{}}
	for _, n := range names {
		db.Packages[n] = pkg.InstalledRecord{Name: n, Version: "1.0.0"}
	}
	return db
}

func names(cands []Candidate) []string {
	out := make([]string, len(cands))
	for i, c := range cands {
		out[i] = c.Entry.Name
	}
	return out
}

func find(t *testing.T, cands []Candidate, name string) Candidate {
	t.Helper()
	for _, c := range cands {
		if c.Entry.Name == name {
			return c
		}
	}
	t.Fatalf("candidate %q not in results %v", name, names(cands))
	return Candidate{}
}

func TestRankPutsUnmetDependenciesFirst(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "app", Description: "Application scaffold", DependsOn: []string{"libx"}},
		pkg.RegistryEntry{Name: "libx", Description: "A support library"},
		pkg.RegistryEntry{Name: "zebra", Description: "Unrelated tool"},
	)

	got := Rank(Input{Indexes: idx, Installed: installedDB("app")})
	if len(got) == 0 || got[0].Entry.Name != "libx" {
		t.Fatalf("expected libx first, got %v", names(got))
	}
	if got[0].Score < scoreUnmetDep {
		t.Errorf("unmet dependency scored %d, want >= %d", got[0].Score, scoreUnmetDep)
	}
	if !strings.Contains(strings.Join(got[0].Reasons, " "), "required by installed app") {
		t.Errorf("missing unmet-dependency reason: %v", got[0].Reasons)
	}
}

func TestRankExcludesInstalledPackages(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "app", Description: "Application scaffold"},
		pkg.RegistryEntry{Name: "libx", Description: "A support library"},
	)

	for _, c := range Rank(Input{Indexes: idx, Installed: installedDB("app")}) {
		if strings.EqualFold(c.Entry.Name, "app") {
			t.Errorf("installed package returned as a recommendation: %v", names(Rank(Input{Indexes: idx, Installed: installedDB("app")})))
		}
	}
}

func TestRankRewardsPackagesBuildingOnInstalled(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "base", Description: "Base setup"},
		pkg.RegistryEntry{Name: "addon", Description: "Extra capability", DependsOn: []string{"base"}},
		pkg.RegistryEntry{Name: "zebra", Description: "Unrelated tool"},
	)

	got := Rank(Input{Indexes: idx, Installed: installedDB("base")})
	addon := find(t, got, "addon")
	if addon.Score < scoreBuildsOn {
		t.Errorf("addon scored %d, want >= %d", addon.Score, scoreBuildsOn)
	}
	if got[0].Entry.Name != "addon" {
		t.Errorf("expected addon ranked first, got %v", names(got))
	}
}

func TestRankUsesWorkspaceSignals(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "docker-audit", Description: "Audit container images"},
		pkg.RegistryEntry{Name: "zebra", Description: "Unrelated tool"},
	)

	got := Rank(Input{
		Indexes:   idx,
		Installed: installedDB(),
		Signals:   []string{"docker", "container"},
	})
	if got[0].Entry.Name != "docker-audit" {
		t.Fatalf("expected docker-audit first, got %v", names(got))
	}
	// The name match ("docker") is worth more than the description match ("container").
	if got[0].Score < scoreSignalName+scoreSignalDesc {
		t.Errorf("signal score %d, want >= %d", got[0].Score, scoreSignalName+scoreSignalDesc)
	}
	if !strings.Contains(strings.Join(got[0].Reasons, " "), "matches your workspace") {
		t.Errorf("missing workspace reason: %v", got[0].Reasons)
	}
}

func TestRankFallsBackWhenNothingScores(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "alpha", Description: "One"},
		pkg.RegistryEntry{Name: "beta", Description: "Two"},
	)

	got := Rank(Input{Indexes: idx, Installed: installedDB()})
	if len(got) != 2 {
		t.Fatalf("expected both packages as a fallback, got %v", names(got))
	}
	if got[0].Entry.Name != "alpha" {
		t.Errorf("fallback should be alphabetical, got %v", names(got))
	}
	if !strings.Contains(strings.Join(got[0].Reasons, " "), "not installed yet") {
		t.Errorf("missing fallback reason: %v", got[0].Reasons)
	}
}

func TestRankHonorsLimitAndIsDeterministic(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "a", Description: "docker one"},
		pkg.RegistryEntry{Name: "b", Description: "docker two"},
		pkg.RegistryEntry{Name: "c", Description: "docker three"},
	)
	in := Input{Indexes: idx, Installed: installedDB(), Signals: []string{"docker"}, Limit: 2}

	first := Rank(in)
	if len(first) != 2 {
		t.Fatalf("limit not honored: got %d results", len(first))
	}
	for i := 0; i < 5; i++ {
		if got := names(Rank(in)); strings.Join(got, ",") != strings.Join(names(first), ",") {
			t.Fatalf("ranking is not deterministic: %v vs %v", got, names(first))
		}
	}
}

func TestRankHandlesEmptyInput(t *testing.T) {
	if got := Rank(Input{}); len(got) != 0 {
		t.Errorf("expected no recommendations from an empty catalog, got %v", names(got))
	}
	if got := Rank(Input{Indexes: catalog(), Installed: nil}); len(got) != 0 {
		t.Errorf("expected no recommendations, got %v", names(got))
	}
}

func TestBriefingIncludesEveryContextSection(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "app", Version: "1.0.0", Description: "Application scaffold", DependsOn: []string{"libx"}},
		pkg.RegistryEntry{Name: "libx", Version: "0.2.0", Description: "A support library"},
	)
	in := Input{Indexes: idx, Installed: installedDB("app"), Signals: []string{"go"}}

	b := Briefing("Root: /tmp/demo\n\n### Projects\n- go — `go.mod`\n", in, Rank(in))

	for _, want := range []string{
		"## Workspace", "/tmp/demo",
		"## Already installed", "app v1.0.0",
		"## Registry catalog", "libx v0.2.0", "[ALREADY INSTALLED]",
		"## Heuristic shortlist", "## Task",
	} {
		if !strings.Contains(b, want) {
			t.Errorf("briefing missing %q:\n%s", want, b)
		}
	}
}

func TestBriefingMarksFastModeWorkspace(t *testing.T) {
	in := Input{Indexes: catalog(pkg.RegistryEntry{Name: "alpha"}), Installed: installedDB()}
	b := Briefing("", in, Rank(in))
	if !strings.Contains(b, "not scanned") {
		t.Errorf("fast-mode briefing should say the workspace was not scanned:\n%s", b)
	}
}

// A tool the machine already has is not a gap to fill: it must neither be
// recommended nor counted as a missing dependency of something installed.
func TestRankTreatsPresentToolsAsSatisfied(t *testing.T) {
	idx := catalog(
		pkg.RegistryEntry{Name: "git-commit-pro", Description: "Commit helper", DependsOn: []string{"install-git"}},
		pkg.RegistryEntry{Name: "install-git", Description: "Install git", Provides: []string{"git"}},
		pkg.RegistryEntry{Name: "zebra", Description: "Unrelated tool"},
	)
	in := Input{Indexes: idx, Installed: installedDB("git-commit-pro"), Present: []string{"install-git"}}

	for _, c := range Rank(in) {
		if strings.EqualFold(c.Entry.Name, "install-git") {
			t.Fatalf("git is already on the system, must not be recommended: %v", names(Rank(in)))
		}
	}

	// Without Present it is the top recommendation — that is the case Present suppresses.
	bare := Rank(Input{Indexes: idx, Installed: installedDB("git-commit-pro")})
	if len(bare) == 0 || bare[0].Entry.Name != "install-git" {
		t.Fatalf("baseline: expected install-git first, got %v", names(bare))
	}
}
