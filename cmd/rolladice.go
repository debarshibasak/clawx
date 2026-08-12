package cmd

import (
	"fmt"
	"os"
	"strings"
	"text/tabwriter"

	"github.com/adaptive-scale/clawx/internal/agent"
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/db"
	"github.com/adaptive-scale/clawx/internal/deps"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"github.com/adaptive-scale/clawx/internal/recommend"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/adaptive-scale/clawx/internal/scan"
	"github.com/spf13/cobra"
)

var rolladiceCmd = &cobra.Command{
	Use:     "rolladice",
	Aliases: []string{"roll"},
	Short:   "Scan your workspace and the registries, then recommend what to install next",
	Long: `Roll the dice on what to install next.

Scans the current directory for projects, libraries, container assets and other
notable files, pulls the package catalog from every configured registry server,
and recommends the packages that fit what you are actually building. The
shortlist is scored offline; the configured agent (CLAWX_PROVIDER) then explains
the picks in a read-only, zero-tool invocation — the same posture as 'clawx info'.

  clawx rolladice                    # scan ./ and ask the agent to recommend
  clawx rolladice --dir ./services   # scan somewhere else
  clawx rolladice --no-agent         # print the offline shortlist only
  clawx rolladice --fast             # skip the scan: recommend from installed packages

--fast recommends purely from what you have already installed with clawx —
unmet dependencies first, then packages that build on or relate to them. It
touches no source files and starts no agent, so it returns immediately.`,
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		fast, _ := cmd.Flags().GetBool("fast")
		dir, _ := cmd.Flags().GetString("dir")
		refresh, _ := cmd.Flags().GetBool("refresh")
		limit, _ := cmd.Flags().GetInt("limit")
		noAgent, _ := cmd.Flags().GetBool("no-agent")

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if len(cfg.Registries) == 0 {
			fmt.Println("No registries configured. Add one with: clawx add <url>")
			return nil
		}

		indexes, errs := registry.FetchAll(cfg, refresh)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", e)
		}
		if len(indexes) == 0 {
			fmt.Println("No registries reachable — nothing to recommend.")
			return nil
		}

		installed, err := db.Load()
		if err != nil {
			return err
		}

		// --fast: installed packages only. No walk of the filesystem, no agent.
		var report *scan.Report
		var signals []string
		if !fast {
			report, err = scan.Scan(dir)
			if err != nil {
				return err
			}
			signals = scan.Signals(report)
		}

		in := recommend.Input{
			Indexes:   indexes,
			Installed: installed,
			Signals:   signals,
			Limit:     limit,
			// Tools the machine already has count as satisfied, so we never
			// recommend install-git to someone who plainly has git.
			Present: deps.PresentOnSystem(indexes),
		}
		ranked := recommend.Rank(in)

		printHeader(report, indexes, len(installed.Packages), fast)
		if report != nil {
			printDetected(report)
		}
		printRecommendations(ranked)

		if fast || noAgent {
			return nil
		}

		provider, err := agent.Get()
		if err != nil {
			return err
		}
		fmt.Printf("\n  Asking %s to weigh in (no tools granted)...\n\n", provider.Name())
		return provider.Recommend(recommend.Briefing(scan.Markdown(report), in, ranked))
	},
}

func printHeader(report *scan.Report, indexes map[string]*pkg.RegistryIndex, installedCount int, fast bool) {
	total := 0
	for _, idx := range indexes {
		if idx != nil {
			total += len(idx.Packages)
		}
	}

	fmt.Println("\n────────────────────────────────────────────────────")
	fmt.Println("  CLAWX ROLLADICE")
	fmt.Println("────────────────────────────────────────────────────")
	if fast {
		fmt.Println("\n  Mode:        fast (installed packages only — no workspace scan)")
	} else {
		fmt.Printf("\n  Workspace:   %s\n", report.Root)
		fmt.Printf("  Found:       %d project(s), %d librar(ies), %d container asset(s), %d notable file(s)\n",
			len(report.Projects), len(report.Libraries), len(report.Containers), len(report.Files))
		if report.Truncated {
			fmt.Println("               (scan truncated — workspace larger than the scan limits)")
		}
	}
	fmt.Printf("  Registries:  %d reachable, %d package(s) in catalog\n", len(indexes), total)
	fmt.Printf("  Installed:   %d package(s)\n", installedCount)
}

func printDetected(report *scan.Report) {
	if report.Empty() {
		fmt.Println("\n  Detected:    (nothing recognizable in this directory)")
		return
	}

	fmt.Println("\n  Detected:")
	tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
	for _, p := range report.Projects {
		label := p.Manifest
		if p.Name != "" {
			label += " (" + p.Name + ")"
		}
		fmt.Fprintf(tw, "    [*] %s\t%s\n", p.Ecosystem, label)
	}
	for _, c := range report.Containers {
		fmt.Fprintf(tw, "    [*] %s\t%s\n", c.Kind, c.Path)
	}

	// Notable files are summarized by kind — the full paths go to the agent.
	shown := make(map[string]bool)
	for _, f := range report.Files {
		if shown[f.Kind] {
			continue
		}
		shown[f.Kind] = true
		if n := report.Counts[f.Kind]; n > 1 {
			fmt.Fprintf(tw, "    [*] %s\t%s (+%d more)\n", f.Kind, f.Path, n-1)
		} else {
			fmt.Fprintf(tw, "    [*] %s\t%s\n", f.Kind, f.Path)
		}
	}

	if n := len(report.Libraries); n > 0 {
		names := make([]string, 0, 8)
		for _, l := range report.Libraries {
			if len(names) == 8 {
				break
			}
			names = append(names, l.Name)
		}
		suffix := ""
		if n > len(names) {
			suffix = fmt.Sprintf(" (+%d more)", n-len(names))
		}
		fmt.Fprintf(tw, "    [*] libraries\t%s%s\n", strings.Join(names, ", "), suffix)
	}
	tw.Flush()
}

func printRecommendations(ranked []recommend.Candidate) {
	if len(ranked) == 0 {
		fmt.Println("\n  Nothing to recommend — every catalog package is already installed.")
		return
	}

	fmt.Println("\n  Roll:")
	for i, c := range ranked {
		version := c.Entry.Version
		if version != "" {
			version = "v" + version
		}
		fmt.Printf("\n    %d. %-24s %-10s score %d\n", i+1, c.Entry.Name, version, c.Score)
		if c.Entry.Description != "" {
			fmt.Printf("       %s\n", truncate(c.Entry.Description, 68))
		}
		for _, r := range c.Reasons {
			fmt.Printf("       - %s\n", r)
		}
		fmt.Printf("       clawx run %s\n", c.Entry.Name)
	}
}

func truncate(s string, n int) string {
	if len(s) <= n {
		return s
	}
	return s[:n-3] + "..."
}

func init() {
	rolladiceCmd.Flags().Bool("fast", false, "skip the workspace scan and recommend from installed packages only")
	rolladiceCmd.Flags().String("dir", ".", "directory to scan")
	rolladiceCmd.Flags().Bool("refresh", false, "bypass cache and fetch fresh registry indexes")
	rolladiceCmd.Flags().Int("limit", recommend.DefaultLimit, "maximum number of recommendations")
	rolladiceCmd.Flags().Bool("no-agent", false, "print the offline shortlist without invoking the agent")
}
