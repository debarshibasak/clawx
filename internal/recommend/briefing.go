package recommend

import (
	"fmt"
	"sort"
	"strings"
)

// maxBriefingEntries caps the catalog listing so the briefing stays a
// reasonable prompt even against a very large registry.
const maxBriefingEntries = 200

// Briefing renders the full context handed to the agent in `clawx rolladice`:
// what the workspace looks like, what is already installed, the catalog served
// by the configured registries, and the heuristic shortlist from Rank.
//
// workspace is the rendered scan report (scan.Markdown); pass "" for --fast.
func Briefing(workspace string, in Input, ranked []Candidate) string {
	var b strings.Builder

	b.WriteString("# Clawx rolladice briefing\n")

	b.WriteString("\n## Workspace\n\n")
	if strings.TrimSpace(workspace) == "" {
		b.WriteString("(not scanned — recommendations are based on installed packages only)\n")
	} else {
		b.WriteString(workspace)
	}

	b.WriteString("\n## Already installed\n\n")
	installed := installedNames(in)
	if len(installed) == 0 {
		b.WriteString("(no packages installed yet)\n")
	} else {
		for _, name := range installed {
			rec := in.Installed.Packages[name]
			line := "- " + rec.Name
			if line == "- " {
				line = "- " + name
			}
			if rec.Version != "" {
				line += " v" + rec.Version
			}
			b.WriteString(line + "\n")
		}
	}

	catalog := flatten(in.Indexes)
	fmt.Fprintf(&b, "\n## Registry catalog (%d package(s) across %d registry/registries)\n\n",
		len(catalog), len(in.Indexes))
	installedSet := make(map[string]bool, len(installed))
	for _, n := range installed {
		installedSet[strings.ToLower(n)] = true
	}
	shown := catalog
	if len(shown) > maxBriefingEntries {
		shown = shown[:maxBriefingEntries]
	}
	for _, c := range shown {
		line := "- " + c.Entry.Name
		if c.Entry.Version != "" {
			line += " v" + c.Entry.Version
		}
		if c.Entry.Description != "" {
			line += " — " + c.Entry.Description
		}
		if len(c.Entry.DependsOn) > 0 {
			line += " [depends_on: " + strings.Join(c.Entry.DependsOn, ", ") + "]"
		}
		if installedSet[strings.ToLower(c.Entry.Name)] {
			line += " [ALREADY INSTALLED]"
		}
		b.WriteString(line + "\n")
	}
	if len(catalog) > len(shown) {
		fmt.Fprintf(&b, "(%d more package(s) not listed)\n", len(catalog)-len(shown))
	}

	b.WriteString("\n## Heuristic shortlist\n\n")
	if len(ranked) == 0 {
		b.WriteString("(the scorer found no uninstalled packages)\n")
	} else {
		b.WriteString("Clawx pre-ranked these offline. Treat it as a starting point, not an answer:\n\n")
		for i, c := range ranked {
			fmt.Fprintf(&b, "%d. %s (score %d) — %s\n",
				i+1, c.Entry.Name, c.Score, strings.Join(c.Reasons, "; "))
		}
	}

	b.WriteString("\n## Task\n\n")
	b.WriteString("Recommend which packages from the catalog above this user should install next, " +
		"most valuable first. Explain each pick in terms of what you can see in their workspace. " +
		"Only recommend packages that appear in the catalog and are not already installed.\n")

	return b.String()
}

// installedNames returns the keys of the installed DB (which keep the package's
// original casing) sorted case-insensitively.
func installedNames(in Input) []string {
	if in.Installed == nil {
		return nil
	}
	out := make([]string, 0, len(in.Installed.Packages))
	for name := range in.Installed.Packages {
		out = append(out, name)
	}
	sort.Slice(out, func(i, j int) bool {
		return strings.ToLower(out[i]) < strings.ToLower(out[j])
	})
	return out
}
