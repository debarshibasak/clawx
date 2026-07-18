package cmd

import (
	"fmt"
	"os"
	"text/tabwriter"
	"time"

	execlog "github.com/adaptive-scale/clawx/internal/log"
	"github.com/spf13/cobra"
)

var historyCmd = &cobra.Command{
	Use:   "history",
	Short: "Show execution history",
	Long:  `Display a table of all past clawx install executions from ~/.clawx/execution.log.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		limit, _ := cmd.Flags().GetInt("limit")

		entries, err := execlog.ReadAll()
		if err != nil {
			return err
		}

		if len(entries) == 0 {
			fmt.Println("No execution history.")
			return nil
		}

		// Show newest first
		for i, j := 0, len(entries)-1; i < j; i, j = i+1, j-1 {
			entries[i], entries[j] = entries[j], entries[i]
		}

		if limit > 0 && len(entries) > limit {
			entries = entries[:limit]
		}

		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "TIMESTAMP\tPACKAGE\tVERSION\tEXIT\tDURATION\tINSTALL ID")
		fmt.Fprintln(tw, "---------\t-------\t-------\t----\t--------\t----------")
		for _, e := range entries {
			ts := e.Timestamp.In(time.Local).Format("2006-01-02 15:04:05")
			dur := fmt.Sprintf("%.1fs", float64(e.DurationMs)/1000)
			installID := e.InstallID
			if installID == "" {
				installID = "-"
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%d\t%s\t%s\n",
				ts, e.PackageName, e.Version, e.ExitCode, dur, installID)
		}
		tw.Flush()
		return nil
	},
}

func init() {
	historyCmd.Flags().Int("limit", 50, "maximum number of entries to show (0 = all)")
}
