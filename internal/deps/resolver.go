// Package deps provides dependency resolution for clawx packages.
// It performs a DFS-based topological sort across all registered registries,
// returning the install order for all unmet transitive dependencies.
package deps

import (
	"fmt"
	"os/exec"
	"sort"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// lookPath resolves a binary name against PATH. It is a package variable so
// tests can substitute a fake system.
var lookPath = exec.LookPath

// Resolver resolves transitive dependencies for a package across multiple registry indexes.
type Resolver struct {
	// indexes maps registry URL → index (all registered registries)
	indexes map[string]*pkg.RegistryIndex
	// installed is the currently installed package database
	installed *pkg.InstalledDB
}

// New creates a Resolver from the loaded registry indexes and installed DB.
func New(indexes map[string]*pkg.RegistryIndex, installed *pkg.InstalledDB) *Resolver {
	return &Resolver{indexes: indexes, installed: installed}
}

// Resolve returns the ordered list of package names that must be installed
// before `rootName` can be installed. The list is in topological order
// (deepest dependency first) and excludes dependencies that are already
// satisfied — see Satisfied.
// Returns an error if a cycle is detected or a declared dep is not in any registry.
func (r *Resolver) Resolve(rootName string) ([]string, error) {
	var order []string
	visited := make(map[string]bool) // fully resolved
	inStack := make(map[string]bool) // currently on the DFS stack (cycle detection)

	if err := r.visit(strings.ToLower(rootName), visited, inStack, &order, nil); err != nil {
		return nil, err
	}

	// Satisfied dependencies were already pruned during the walk; all that is
	// left to drop is the root itself, which the caller installs.
	var uninstalled []string
	rootLower := strings.ToLower(rootName)
	for _, name := range order {
		if name == rootLower {
			continue // root is handled by the caller
		}
		uninstalled = append(uninstalled, name)
	}
	return uninstalled, nil
}

// Satisfied reports whether a dependency needs no install: either clawx has a
// record of installing it, or every executable the package declares under
// `provides` is already on PATH. The second case is what lets a machine that
// already has, say, docker skip `install-docker` entirely.
func (r *Resolver) Satisfied(name string) bool {
	name = strings.ToLower(name)
	if _, ok := r.installed.Packages[name]; ok {
		return true
	}
	entry, _, err := r.findEntry(name)
	if err != nil {
		return false // unknown package — let the caller report it
	}
	return providedOnPath(entry.Provides)
}

// PresentOnSystem returns the names (lowercased, sorted) of catalog packages
// whose declared `provides` binaries are all already on PATH — the tools the
// machine has regardless of whether clawx put them there. Callers that reason
// about what is "already available" should union this with installed.json.
func PresentOnSystem(indexes map[string]*pkg.RegistryIndex) []string {
	seen := make(map[string]bool)
	var out []string
	for _, index := range indexes {
		for _, e := range index.Packages {
			name := strings.ToLower(e.Name)
			if seen[name] || !providedOnPath(e.Provides) {
				continue
			}
			seen[name] = true
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// providedOnPath reports whether every binary in provides resolves on PATH.
// An empty list never matches: a package that declares nothing it provides
// (a GUI app, a shell function) can only be judged by installed.json.
func providedOnPath(provides []string) bool {
	if len(provides) == 0 {
		return false
	}
	for _, bin := range provides {
		if _, err := lookPath(bin); err != nil {
			return false
		}
	}
	return true
}

// visit performs DFS, appending to order in post-order (deps before dependents).
func (r *Resolver) visit(name string, visited, inStack map[string]bool, order *[]string, chain []string) error {
	if visited[name] {
		return nil
	}
	if inStack[name] {
		cycle := append(chain, name)
		return fmt.Errorf("dependency cycle detected: %s", strings.Join(cycle, " → "))
	}

	// A satisfied dependency needs neither installing nor a walk of its own
	// dependencies — if docker is already on the machine, install-docker's
	// prerequisites are moot. The root is never pruned; the caller installs it.
	if len(chain) > 0 && r.Satisfied(name) {
		visited[name] = true
		return nil
	}

	inStack[name] = true
	chain = append(chain, name)

	entry, _, err := r.findEntry(name)
	if err != nil {
		// Only hard-fail if this isn't the root (root is guaranteed to exist before we're called)
		if len(chain) > 1 {
			return fmt.Errorf("dependency %q not found in any registry: %w", name, err)
		}
	}

	for _, dep := range entry.DependsOn {
		depLower := strings.ToLower(dep)
		if err := r.visit(depLower, visited, inStack, order, chain); err != nil {
			return err
		}
	}

	inStack[name] = false
	visited[name] = true
	*order = append(*order, name)
	return nil
}

// findEntry searches all registered indexes for a package by name (case-insensitive).
func (r *Resolver) findEntry(name string) (pkg.RegistryEntry, string, error) {
	for regURL, index := range r.indexes {
		for _, e := range index.Packages {
			if strings.ToLower(e.Name) == name {
				return e, regURL, nil
			}
		}
	}
	return pkg.RegistryEntry{}, "", fmt.Errorf("package %q not found in any registry", name)
}

// PrintTree writes a human-readable dependency tree for the unresolved deps to a string.
// deps is the ordered list returned by Resolve. indent is the prefix for nested entries.
func PrintTree(deps []string) string {
	if len(deps) == 0 {
		return ""
	}
	var sb strings.Builder
	for i, d := range deps {
		if i == len(deps)-1 {
			fmt.Fprintf(&sb, "    └─ %s (not found)\n", d)
		} else {
			fmt.Fprintf(&sb, "    ✗  %s (not found)\n", d)
		}
	}
	return sb.String()
}
