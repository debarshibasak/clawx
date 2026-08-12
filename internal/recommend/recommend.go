// Package recommend ranks registry packages a user has not installed yet.
//
// Ranking is deterministic and offline: it needs nothing but the registry
// indexes, the installed DB, and (optionally) a set of workspace signals from
// internal/scan. `clawx rolladice --fast` returns this ranking directly; the
// full mode uses it as a shortlist inside the agent briefing.
package recommend

import (
	"fmt"
	"sort"
	"strings"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// Scoring weights. Dependency edges are facts, so they outrank text matches.
const (
	scoreUnmetDep   = 60 // an installed package declares this one and it is missing
	scoreBuildsOn   = 30 // this package depends on something already installed
	scoreSignalName = 12 // a workspace signal appears in the package name
	scoreSignalDesc = 6  // a workspace signal appears in the description
	scoreRelated    = 4  // a word shared with an installed package

	maxSignalMatches  = 6
	maxRelatedMatches = 3

	// DefaultLimit is how many recommendations are returned when Input.Limit is unset.
	DefaultLimit = 10
)

// Candidate is one scored package that is not currently installed.
type Candidate struct {
	Entry       pkg.RegistryEntry
	RegistryURL string
	Score       int
	Reasons     []string
}

// Input is everything Rank needs.
type Input struct {
	Indexes   map[string]*pkg.RegistryIndex // registry URL → index
	Installed *pkg.InstalledDB              // may be nil
	Signals   []string                      // workspace vocabulary; empty in --fast mode
	Limit     int                           // 0 means DefaultLimit
	// Present names catalog packages the machine already satisfies without
	// clawx having installed them — typically deps.PresentOnSystem, i.e. the
	// tools found on PATH. They are treated exactly like installed packages:
	// never recommended, and never counted as a missing dependency. Passed in
	// rather than probed here so ranking stays pure and deterministic.
	Present []string
}

// Rank scores every uninstalled package in the catalog and returns the best
// ones, highest score first with name as the tie-break. If fewer than Limit
// packages score at all, the remainder is topped up with unscored packages in
// name order, so the caller always has something actionable to show.
func Rank(in Input) []Candidate {
	limit := in.Limit
	if limit <= 0 {
		limit = DefaultLimit
	}

	installed := make(map[string]bool)
	if in.Installed != nil {
		for name := range in.Installed.Packages {
			installed[strings.ToLower(name)] = true
		}
	}
	for _, name := range in.Present {
		installed[strings.ToLower(strings.TrimSpace(name))] = true
	}

	catalog := flatten(in.Indexes)
	byName := make(map[string]pkg.RegistryEntry, len(catalog))
	for _, c := range catalog {
		key := strings.ToLower(c.Entry.Name)
		if _, ok := byName[key]; !ok { // catalog is sorted, so first-wins is stable
			byName[key] = c.Entry
		}
	}

	neededBy := unmetDependencies(installed, byName)
	related := installedVocabulary(installed, byName)

	signals := make(map[string]bool, len(in.Signals))
	for _, s := range in.Signals {
		if s = strings.ToLower(strings.TrimSpace(s)); len(s) >= 2 {
			signals[s] = true
		}
	}

	var scored, unscored []Candidate
	seen := make(map[string]bool, len(catalog))
	for _, c := range catalog {
		key := strings.ToLower(c.Entry.Name)
		if installed[key] || seen[key] {
			continue
		}
		seen[key] = true

		cand := score(c, key, neededBy, related, signals, installed)
		if cand.Score > 0 {
			scored = append(scored, cand)
		} else {
			cand.Reasons = []string{"available and not installed yet"}
			unscored = append(unscored, cand)
		}
	}

	sort.SliceStable(scored, func(i, j int) bool {
		if scored[i].Score != scored[j].Score {
			return scored[i].Score > scored[j].Score
		}
		return strings.ToLower(scored[i].Entry.Name) < strings.ToLower(scored[j].Entry.Name)
	})

	// Top up with unscored packages (already in name order, since catalog is
	// sorted) so a thin catalog still shows the user their remaining options.
	out := scored
	if len(out) < limit {
		if need := limit - len(out); need < len(unscored) {
			out = append(out, unscored[:need]...)
		} else {
			out = append(out, unscored...)
		}
	}
	if len(out) > limit {
		out = out[:limit]
	}
	return out
}

func score(c Candidate, key string, neededBy map[string][]string, related map[string][]string, signals map[string]bool, installed map[string]bool) Candidate {
	cand := Candidate{Entry: c.Entry, RegistryURL: c.RegistryURL}

	if by := neededBy[key]; len(by) > 0 {
		cand.Score += scoreUnmetDep
		cand.Reasons = append(cand.Reasons,
			fmt.Sprintf("required by installed %s", strings.Join(by, ", ")))
	}

	var buildsOn []string
	for _, dep := range c.Entry.DependsOn {
		if d := strings.ToLower(strings.TrimSpace(dep)); d != "" && installed[d] {
			buildsOn = append(buildsOn, strings.TrimSpace(dep))
		}
	}
	if len(buildsOn) > 0 {
		sort.Strings(buildsOn)
		cand.Score += scoreBuildsOn
		cand.Reasons = append(cand.Reasons,
			fmt.Sprintf("builds on installed %s", strings.Join(buildsOn, ", ")))
	}

	if len(signals) > 0 {
		nameHits := matching(tokens(c.Entry.Name), signals, nil)
		descHits := matching(tokens(c.Entry.Description), signals, nameHits)
		nameHits, descHits = capHits(nameHits, descHits)
		cand.Score += scoreSignalName*len(nameHits) + scoreSignalDesc*len(descHits)
		if hits := append(append([]string{}, nameHits...), descHits...); len(hits) > 0 {
			cand.Reasons = append(cand.Reasons,
				fmt.Sprintf("matches your workspace: %s", strings.Join(hits, ", ")))
		}
	}

	var via []string
	for _, t := range tokens(c.Entry.Name + " " + c.Entry.Description) {
		for _, owner := range related[t] {
			if len(via) < maxRelatedMatches && !contains(via, owner) {
				via = append(via, owner)
			}
		}
	}
	if len(via) > 0 {
		sort.Strings(via)
		cand.Score += scoreRelated * len(via)
		cand.Reasons = append(cand.Reasons,
			fmt.Sprintf("related to installed %s", strings.Join(via, ", ")))
	}

	return cand
}

// flatten turns the per-registry indexes into one deterministically ordered list.
func flatten(indexes map[string]*pkg.RegistryIndex) []Candidate {
	var out []Candidate
	for url, index := range indexes {
		if index == nil {
			continue
		}
		for _, e := range index.Packages {
			if strings.TrimSpace(e.Name) == "" {
				continue
			}
			out = append(out, Candidate{Entry: e, RegistryURL: url})
		}
	}
	sort.Slice(out, func(i, j int) bool {
		a, b := strings.ToLower(out[i].Entry.Name), strings.ToLower(out[j].Entry.Name)
		if a != b {
			return a < b
		}
		return out[i].RegistryURL < out[j].RegistryURL
	})
	return out
}

// unmetDependencies maps a missing package name → the installed packages that
// declare it. Installed records carry no depends_on, so the edges come from the
// catalog entry of each installed package.
func unmetDependencies(installed map[string]bool, byName map[string]pkg.RegistryEntry) map[string][]string {
	out := make(map[string][]string)
	for name := range installed {
		entry, ok := byName[name]
		if !ok {
			continue // installed from a registry that is no longer configured
		}
		for _, dep := range entry.DependsOn {
			d := strings.ToLower(strings.TrimSpace(dep))
			if d == "" || installed[d] {
				continue
			}
			if !contains(out[d], entry.Name) {
				out[d] = append(out[d], entry.Name)
			}
		}
	}
	for k := range out {
		sort.Strings(out[k])
	}
	return out
}

// installedVocabulary maps a word → the installed packages that use it, so a
// candidate sharing vocabulary with what you already run scores a small bonus.
func installedVocabulary(installed map[string]bool, byName map[string]pkg.RegistryEntry) map[string][]string {
	out := make(map[string][]string)
	for name := range installed {
		entry := byName[name]
		display := entry.Name
		if display == "" {
			display = name
		}
		for _, t := range tokens(name + " " + entry.Description) {
			if !contains(out[t], display) {
				out[t] = append(out[t], display)
			}
		}
	}
	return out
}

func matching(toks []string, signals map[string]bool, exclude []string) []string {
	var out []string
	for _, t := range toks {
		if signals[t] && !contains(out, t) && !contains(exclude, t) {
			out = append(out, t)
		}
	}
	return out
}

func capHits(name, desc []string) ([]string, []string) {
	if len(name) > maxSignalMatches {
		name = name[:maxSignalMatches]
	}
	if room := maxSignalMatches - len(name); len(desc) > room {
		desc = desc[:max(room, 0)]
	}
	return name, desc
}

// stopwords are words too generic to imply a relationship between packages.
// Two-letter words are listed too, because short signals like "go", "ci" and
// "js" are meaningful and the tokenizer therefore keeps that length.
var stopwords = map[string]bool{
	"the": true, "and": true, "for": true, "with": true, "that": true, "this": true,
	"from": true, "into": true, "your": true, "you": true, "package": true,
	"packages": true, "clawx": true, "agent": true, "simple": true, "using": true,
	"use": true, "run": true, "runs": true, "any": true, "all": true, "new": true,
	"its": true, "are": true, "can": true, "will": true, "them": true, "then": true,
	"of": true, "to": true, "in": true, "on": true, "at": true, "by": true,
	"or": true, "if": true, "is": true, "it": true, "be": true, "as": true,
	"an": true, "we": true, "do": true, "no": true, "so": true, "up": true,
	"my": true, "me": true, "vs": true,
}

// tokens lowercases s and splits it into meaningful words.
func tokens(s string) []string {
	fields := strings.FieldsFunc(strings.ToLower(s), func(r rune) bool {
		return !(r >= 'a' && r <= 'z' || r >= '0' && r <= '9')
	})
	var out []string
	for _, f := range fields {
		if len(f) >= 2 && !stopwords[f] && !contains(out, f) {
			out = append(out, f)
		}
	}
	return out
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if strings.EqualFold(v, s) {
			return true
		}
	}
	return false
}
