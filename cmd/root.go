package cmd

import (
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clawx",
	Short: "Agent-based package manager",
	Long: `Clawx is an agent-based package manager.

Packages are markdown files with YAML front matter hosted on registries
(GitHub repos or clawx servers). Clawx verifies SHA256, shows an approval
prompt, then executes the package via the agent CLI selected by
CLAWX_PROVIDER (default: claude; also supported: codex, opencode, gemini, agy).`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return config.EnsureDirs()
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	rootCmd.AddCommand(
		addCmd,
		listCmd,
		searchCmd,
		installCmd,
		infoCmd,
		uninstallCmd,
		updateCmd,
		historyCmd,
		serverCmd,
		runCmd,
		rolladiceCmd,
	)
}
