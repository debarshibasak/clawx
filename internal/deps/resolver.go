// Package deps provides dependency resolution for clawx packages.
// It performs a DFS-based topological sort across all registered registries,
// returning the install order for all unmet transitive dependencies.
package deps

import (
	"fmt"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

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
// (deepest dependency first) and excludes already-installed packages.
// Returns an error if a cycle is detected or a declared dep is not in any registry.
func (r *Resolver) Resolve(rootName string) ([]string, error) {
	var order []string
	visited := make(map[string]bool)   // fully resolved
	inStack := make(map[string]bool)   // currently on the DFS stack (cycle detection)

	if err := r.visit(strings.ToLower(rootName), visited, inStack, &order, nil); err != nil {
		return nil, err
	}

	// Filter out already-installed packages and the root itself.
	var uninstalled []string
	rootLower := strings.ToLower(rootName)
	for _, name := range order {
		if name == rootLower {
			continue // root is handled by the caller
		}
		if _, ok := r.installed.Packages[name]; ok {
			continue // already installed
		}
		uninstalled = append(uninstalled, name)
	}
	return uninstalled, nil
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
			fmt.Fprintf(&sb, "    └─ %s (not installed)\n", d)
		} else {
			fmt.Fprintf(&sb, "    ✗  %s (not installed)\n", d)
		}
	}
	return sb.String()
}
