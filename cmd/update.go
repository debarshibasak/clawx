package cmd

import (
	"fmt"
	"os"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/db"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var updateCmd = &cobra.Command{
	Use:   "update [package-name]",
	Short: "Re-fetch packages and reinstall if SHA or version changed",
	Long: `Check all installed packages (or a specific one) for updates.

Clawx force-refreshes the registry index, then compares the current
SHA256 and version against your installed record. If anything changed,
the full install flow runs again (including the approval prompt).`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		installedDB, err := db.Load()
		if err != nil {
			return err
		}

		if len(installedDB.Packages) == 0 {
			fmt.Println("No packages installed.")
			return nil
		}

		// Determine which packages to check
		var targets []pkg.InstalledRecord
		if len(args) == 1 {
			record, ok := db.Get(installedDB, args[0])
			if !ok {
				return fmt.Errorf("package %q is not installed", args[0])
			}
			targets = []pkg.InstalledRecord{record}
		} else {
			for _, r := range installedDB.Packages {
				targets = append(targets, r)
			}
		}

		// Force-refresh all registry indexes
		indexes, errs := registry.FetchAll(cfg, true)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", e)
		}

		updated := 0
		upToDate := 0

		for _, record := range targets {
			entry, _, err := registry.FindPackage(indexes, record.Name, "")
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: %s not found in any registry: %v\n", record.Name, err)
				continue
			}

			// Fetch fresh package to get actual SHA
			raw, err := pkg.FetchRaw(entry.PackageURL)
			if err != nil {
				fmt.Fprintf(os.Stderr, "warning: could not fetch %s: %v\n", record.Name, err)
				continue
			}
			newSHA := pkg.Sum(raw)

			versionChanged := entry.Version != record.Version && entry.Version != ""
			shaChanged := newSHA != record.SHA256

			if !versionChanged && !shaChanged {
				fmt.Printf("  %s: already up to date (%s)\n", record.Name, record.Version)
				upToDate++
				continue
			}

			if versionChanged {
				fmt.Printf("  %s: %s → %s\n", record.Name, record.Version, entry.Version)
			} else {
				fmt.Printf("  %s: SHA changed (content updated)\n", record.Name)
			}

			// Run the install flow by re-invoking the install command logic
			// We do this via os.Args manipulation — simpler than duplicating install logic
			fmt.Printf("  Re-installing %s...\n", record.Name)
			installArgs := []string{record.Name}
			if entry.Version != "" {
				installArgs = []string{record.Name + "@" + entry.Version}
			}
			if err := installCmd.RunE(installCmd, installArgs); err != nil {
				fmt.Fprintf(os.Stderr, "  error updating %s: %v\n", record.Name, err)
				continue
			}
			updated++
		}

		fmt.Printf("\nSummary: %d updated, %d already up to date\n", updated, upToDate)
		return nil
	},
}
