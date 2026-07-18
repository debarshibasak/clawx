package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/adaptive-scale/clawx/internal/db"
	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall <package-name>",
	Short: "Remove a package from the installed database",
	Long: `Remove a package from the local installed database.

Note: this does NOT undo any changes the package made to your system.
It only removes the record from ~/.clawx/installed.json.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		name := args[0]
		yes, _ := cmd.Flags().GetBool("yes")

		installedDB, err := db.Load()
		if err != nil {
			return err
		}

		record, ok := db.Get(installedDB, name)
		if !ok {
			return fmt.Errorf("package %q is not installed", name)
		}

		if !yes {
			fmt.Fprintf(os.Stderr, "Remove %s %s from installed database? [y/N]: ", record.Name, record.Version)
			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			line = strings.TrimSpace(strings.ToLower(line))
			if line != "y" && line != "yes" {
				fmt.Println("Cancelled.")
				return nil
			}
		}

		db.Remove(installedDB, name)
		if err := db.Save(installedDB); err != nil {
			return err
		}

		fmt.Printf("Removed %s from installed database.\n", name)
		fmt.Println("Note: any changes made by this package to your system were NOT reverted.")
		return nil
	},
}

func init() {
	uninstallCmd.Flags().BoolP("yes", "y", false, "skip confirmation prompt")
}
