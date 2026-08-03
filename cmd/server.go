package cmd

import (
	"github.com/adaptive-scale/clawx/server"
	"github.com/spf13/cobra"
)

var serverCmd = &cobra.Command{
	Use:   "server",
	Short: "Start a local clawx registry server",
	Long: `Start an HTTP server that serves a package registry.

Place *.md package files in the packages directory.
The server auto-generates index.yaml from the front matter of those files.

Examples:
  clawx server                           # serve ./packages on :8080
  clawx server --dir /path/to/pkgs --port 9090

Then add it as a registry:
  clawx add http://localhost:8080 --server`,
	RunE: func(cmd *cobra.Command, args []string) error {
		dir, _ := cmd.Flags().GetString("dir")
		port, _ := cmd.Flags().GetInt("port")
		return server.New(dir, port).Start()
	},
}

func init() {
	serverCmd.Flags().String("dir", "./packages", "directory containing package markdown files")
	serverCmd.Flags().Int("port", 8080, "port to listen on")
}
