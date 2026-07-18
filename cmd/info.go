package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adaptive-scale/clawx/internal/agent"
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var infoCmd = &cobra.Command{
	Use:   "info <package-name>",
	Short: "Show package metadata and optionally summarize what it would do",
	Long: `Display package information: metadata, required tools, environment variables,
dependencies, and SHA256. Optionally asks the configured agent (CLAWX_PROVIDER)
to summarize what the package would do when executed (no tools granted — read-only analysis).`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		skipSummary, _ := cmd.Flags().GetBool("no-summary")

		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if len(cfg.Registries) == 0 {
			return fmt.Errorf("no registries configured — add one with: clawx add <url>")
		}

		indexes, errs := registry.FetchAll(cfg, false)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", e)
		}

		entry, registryURL, err := registry.FindPackage(indexes, name, "")
		if err != nil {
			return err
		}

		// Fetch and verify
		raw, err := pkg.FetchRaw(entry.PackageURL)
		if err != nil {
			return err
		}

		actualSHA := pkg.Sum(raw)
		if err := pkg.Verify(raw, entry.SHA256); err != nil {
			return fmt.Errorf("SHA256 mismatch for %s — aborting\n  expected: %s\n  actual:   %s",
				name, entry.SHA256, actualSHA)
		}

		p, err := pkg.Parse(raw)
		if err != nil {
			return fmt.Errorf("invalid package format: %w", err)
		}
		p.SourceURL = entry.PackageURL

		// Print metadata
		fmt.Println()
		fmt.Printf("  Name:        %s\n", p.Meta.Name)
		if p.Meta.Version != "" {
			fmt.Printf("  Version:     %s\n", p.Meta.Version)
		}
		if p.Meta.Author != "" {
			fmt.Printf("  Author:      %s\n", p.Meta.Author)
		}
		if p.Meta.AuthorEmail != "" {
			fmt.Printf("  Email:       %s\n", p.Meta.AuthorEmail)
		}
		if p.Meta.Description != "" {
			fmt.Printf("  Description: %s\n", p.Meta.Description)
		}
		fmt.Printf("  Registry:    %s\n", registryURL)
		fmt.Printf("  Source:      %s\n", entry.PackageURL)
		fmt.Printf("  SHA256:      %s\n", actualSHA)

		if len(p.Meta.AllowedTools) > 0 {
			fmt.Printf("  Tools:       %s\n", strings.Join(p.Meta.AllowedTools, ", "))
		} else {
			fmt.Printf("  Tools:       (none)\n")
		}

		if len(p.Meta.EnvRequired) > 0 {
			fmt.Printf("  Env Vars:    %s\n", strings.Join(p.Meta.EnvRequired, ", "))
		}

		if len(p.Meta.DependsOn) > 0 {
			fmt.Printf("  Depends On:  %s\n", strings.Join(p.Meta.DependsOn, ", "))
		}

		if len(p.Meta.Params) > 0 {
			fmt.Println("\n  Parameters:")
			for _, param := range p.Meta.Params {
				req := "optional"
				if param.Required {
					req = "required"
				}
				typ := param.Type
				if typ == "" {
					typ = "string"
				}
				line := fmt.Sprintf("    - %s (%s, %s)", param.Name, typ, req)
				if param.Default != "" {
					line += " [default: " + param.Default + "]"
				}
				fmt.Println(line)
				if param.Description != "" {
					fmt.Printf("        %s\n", param.Description)
				}
			}
		}

		fmt.Println()

		// Optionally summarize via the configured agent
		if skipSummary {
			return nil
		}

		provider, err := agent.Get()
		if err != nil {
			return err
		}

		fmt.Fprintf(os.Stderr, "Summarize what this package would do using %s? [Y/n]: ", provider.Name())
		reader := bufio.NewReader(os.Stdin)
		line, _ := reader.ReadString('\n')
		line = strings.TrimSpace(strings.ToLower(line))
		if line == "n" || line == "no" {
			return nil
		}

		fmt.Printf("\nAsking %s to summarize this package (no tools granted)...\n\n", provider.Name())
		return provider.Summarize(p)
	},
}

func init() {
	infoCmd.Flags().Bool("no-summary", false, "skip the agent summarization prompt")
}
