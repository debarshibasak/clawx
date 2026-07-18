package cmd

import (
	"fmt"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var addCmd = &cobra.Command{
	Use:   "add <url>",
	Short: "Add a registry to local config",
	Long: `Add a package registry. By default the URL is treated as a git repository:
it is cloned into ~/.clawx/cache/repos/ and every *.md package in the tree is
indexed. Use --server to register a clawx HTTP server instead.

Examples:
  clawx add github.com/adaptive-scale/clawx-packages
  clawx add git@github.com:adaptive-scale/clawx-packages.git --ref main
  clawx add http://localhost:8080 --server`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		rawURL := args[0]
		nameFlag, _ := cmd.Flags().GetString("name")
		refFlag, _ := cmd.Flags().GetString("ref")
		serverMode, _ := cmd.Flags().GetBool("server")

		entry := config.RegistryConfig{
			Name:   nameFlag,
			RawURL: rawURL,
		}

		if serverMode {
			canonical, err := registry.NormalizeURL(rawURL)
			if err != nil {
				return fmt.Errorf("invalid registry URL: %w", err)
			}
			fmt.Printf("Validating clawx server at %s...\n", canonical)
			index, err := registry.Fetch(canonical)
			if err != nil {
				return fmt.Errorf("could not reach server: %w", err)
			}
			entry.Type = config.RegistryTypeServer
			entry.URL = canonical
			if entry.Name == "" {
				entry.Name = registry.DeriveName(rawURL)
			}
			if err := config.AddRegistry(entry); err != nil {
				return err
			}
			fmt.Printf("Added server registry %q (%s)\n", entry.Name, canonical)
			fmt.Printf("  %d package(s) available\n", len(index.Packages))
			return nil
		}

		canonical, err := registry.NormalizeGitURL(rawURL)
		if err != nil {
			return fmt.Errorf("invalid git URL: %w", err)
		}
		fmt.Printf("Cloning %s...\n", canonical)
		dir, err := registry.CloneOrUpdate(canonical, refFlag, true)
		if err != nil {
			return fmt.Errorf("could not clone repo: %w", err)
		}
		index, err := registry.BuildIndexFromDir(dir)
		if err != nil {
			return fmt.Errorf("could not index packages: %w", err)
		}

		entry.Type = config.RegistryTypeGit
		entry.URL = canonical
		entry.Ref = refFlag
		if entry.Name == "" {
			entry.Name = registry.DeriveName(canonical)
		}
		if err := config.AddRegistry(entry); err != nil {
			return err
		}

		fmt.Printf("Added git registry %q (%s)\n", entry.Name, canonical)
		fmt.Printf("  cloned to: %s\n", dir)
		fmt.Printf("  %d package(s) indexed\n", len(index.Packages))
		return nil
	},
}

func init() {
	addCmd.Flags().String("name", "", "human-readable alias for the registry")
	addCmd.Flags().String("ref", "", "git branch, tag, or commit (git mode only)")
	addCmd.Flags().Bool("server", false, "treat URL as a clawx HTTP server instead of a git repo")
}
