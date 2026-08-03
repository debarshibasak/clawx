package scan

import (
	"fmt"
	"sort"
	"strings"
)

// ecosystemAliases map a detected ecosystem to the words a package author is
// likely to use in a package name or description.
var ecosystemAliases = map[string][]string{
	"go":     {"golang"},
	"node":   {"javascript", "typescript", "npm", "js"},
	"python": {"py", "pip"},
	"rust":   {"cargo", "crates"},
	"java":   {"jvm", "maven", "gradle"},
	"ruby":   {"rails", "gem"},
	"php":    {"composer"},
	"dotnet": {"csharp", "nuget"},
}

var containerAliases = map[string][]string{
	"dockerfile":   {"docker", "container", "image"},
	"compose":      {"docker", "container", "compose"},
	"kubernetes":   {"k8s", "kubernetes", "cluster", "deploy"},
	"helm":         {"kubernetes", "k8s", "chart", "deploy"},
	"devcontainer": {"docker", "devcontainer"},
}

// kindAliases expand a notable-file kind group into extra vocabulary.
var kindAliases = map[string][]string{
	"ci":    {"pipeline", "cicd"},
	"iac":   {"infrastructure", "provisioning"},
	"build": {"build"},
	"test":  {"testing", "coverage"},
	"lint":  {"lint", "format", "style"},
	"data":  {"database", "schema"},
	"env":   {"secrets", "credentials"},
	"docs":  {"documentation", "readme"},
}

// goPathNoise are path segments that carry no meaning as a signal.
var goPathNoise = map[string]bool{
	"github.com": true, "gopkg.in": true, "golang.org": true, "google.golang.org": true,
	"gitlab.com": true, "bitbucket.org": true, "k8s.io": true, "sigs.k8s.io": true,
	"x": true, "v2": true, "v3": true, "v4": true,
}

// Signals returns the lowercase vocabulary describing this workspace: its
// ecosystems, container assets, notable-file kinds, and library names. Package
// recommendations are scored against this set.
func Signals(r *Report) []string {
	set := make(map[string]bool)
	add := func(vals ...string) {
		for _, v := range vals {
			v = strings.ToLower(strings.TrimSpace(v))
			if len(v) >= 2 && !goPathNoise[v] {
				set[v] = true
			}
		}
	}

	for _, p := range r.Projects {
		add(p.Ecosystem)
		add(ecosystemAliases[p.Ecosystem]...)
	}
	for _, c := range r.Containers {
		add(c.Kind)
		add(containerAliases[c.Kind]...)
	}
	for _, f := range r.Files {
		group, tool, _ := strings.Cut(f.Kind, ":")
		add(group)
		add(kindAliases[group]...)
		if tool != "" {
			add(tool)
			// "github-actions" should also match "github" and "actions".
			add(strings.Split(tool, "-")...)
		}
	}
	for _, l := range r.Libraries {
		add(libraryTokens(l.Name)...)
	}

	out := make([]string, 0, len(set))
	for s := range set {
		out = append(out, s)
	}
	sort.Strings(out)
	if len(out) > maxSignals {
		out = out[:maxSignals]
	}
	return out
}

// libraryTokens reduces a dependency name to the words worth matching on:
// "github.com/spf13/cobra" → spf13, cobra; "@aws-sdk/client-s3" → aws-sdk, aws, client-s3.
func libraryTokens(name string) []string {
	name = strings.TrimPrefix(strings.ToLower(strings.TrimSpace(name)), "@")
	var out []string
	for _, seg := range strings.Split(name, "/") {
		if seg == "" || goPathNoise[seg] || strings.Contains(seg, ".") {
			continue // registry domains carry no meaning
		}
		out = append(out, seg)
		if head, _, ok := strings.Cut(seg, "-"); ok && len(head) >= 3 {
			out = append(out, head)
		}
	}
	return out
}

// Markdown renders the report as the workspace section of an agent briefing.
func Markdown(r *Report) string {
	var b strings.Builder
	fmt.Fprintf(&b, "Root: %s\n", r.Root)
	if r.Truncated {
		b.WriteString("(scan truncated — the workspace is larger than the scan limits)\n")
	}

	if len(r.Projects) > 0 {
		b.WriteString("\n### Projects\n")
		for _, p := range r.Projects {
			if p.Name != "" {
				fmt.Fprintf(&b, "- %s — `%s` (%s)\n", p.Ecosystem, p.Manifest, p.Name)
			} else {
				fmt.Fprintf(&b, "- %s — `%s`\n", p.Ecosystem, p.Manifest)
			}
		}
	}

	if len(r.Libraries) > 0 {
		b.WriteString("\n### Libraries\n")
		for _, eco := range ecosystemsOf(r.Libraries) {
			var names []string
			for _, l := range r.Libraries {
				if l.Ecosystem == eco {
					names = append(names, l.Name)
				}
			}
			fmt.Fprintf(&b, "- %s: %s\n", eco, strings.Join(names, ", "))
		}
	}

	if len(r.Containers) > 0 {
		b.WriteString("\n### Containers and orchestration\n")
		for _, c := range r.Containers {
			fmt.Fprintf(&b, "- %s — `%s`\n", c.Kind, c.Path)
		}
	}

	if len(r.Files) > 0 {
		b.WriteString("\n### Notable files\n")
		lastKind := ""
		for _, f := range r.Files {
			if f.Kind != lastKind { // Files are sorted by kind, so this groups them
				lastKind = f.Kind
				if total := r.Counts[f.Kind]; total > maxPerFileKind {
					fmt.Fprintf(&b, "- %s (%d files, showing %d):\n", f.Kind, total, maxPerFileKind)
				} else {
					fmt.Fprintf(&b, "- %s:\n", f.Kind)
				}
			}
			fmt.Fprintf(&b, "    - `%s`\n", f.Path)
		}
	}

	if r.Empty() {
		b.WriteString("\n(nothing recognizable found in this directory)\n")
	}
	return b.String()
}

func ecosystemsOf(libs []Library) []string {
	seen := make(map[string]bool)
	var out []string
	for _, l := range libs {
		if !seen[l.Ecosystem] {
			seen[l.Ecosystem] = true
			out = append(out, l.Ecosystem)
		}
	}
	sort.Strings(out)
	return out
}
