package cmd

import (
	"fmt"
	"os"
	"sort"
	"text/tabwriter"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pager"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var listCmd = &cobra.Command{
	Use:   "list",
	Short: "List packages from all configured registries",
	Long: `List all packages available across all configured registries.

The listing is paged through $PAGER (falling back to less, then more) when it
is printed to a terminal, so a large catalog is browsable: space or f pages
forward, b pages back, /<term> searches, and q quits. Piped or redirected
output is never paged, so 'clawx list | grep k8s' works unchanged.

Use --refresh to bypass the local cache and fetch fresh indexes, and
--no-pager (or CLAWX_NO_PAGER=1) to print everything at once.`,
	RunE: func(cmd *cobra.Command, args []string) error {
		refresh, _ := cmd.Flags().GetBool("refresh")
		noPager, _ := cmd.Flags().GetBool("no-pager")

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
			fmt.Println("No registries reachable.")
			return nil
		}

		type row struct {
			name        string
			version     string
			description string
			registry    string
		}

		// Build registry name lookup
		regNames := make(map[string]string)
		for _, r := range cfg.Registries {
			regNames[r.URL] = r.Name
		}

		var rows []row
		for regURL, index := range indexes {
			regName := regNames[regURL]
			if regName == "" {
				regName = registry.DeriveName(regURL)
			}
			for _, entry := range index.Packages {
				rows = append(rows, row{
					name:        entry.Name,
					version:     entry.Version,
					description: entry.Description,
					registry:    regName,
				})
			}
		}

		if len(rows) == 0 {
			fmt.Println("No packages found in any registry.")
			return nil
		}

		sort.Slice(rows, func(i, j int) bool {
			return rows[i].name < rows[j].name
		})

		out, closePager := pager.New(noPager)
		defer closePager()

		tw := tabwriter.NewWriter(out, 0, 0, 2, ' ', 0)
		fmt.Fprintln(tw, "NAME\tVERSION\tDESCRIPTION\tREGISTRY")
		fmt.Fprintln(tw, "----\t-------\t-----------\t--------")
		for _, r := range rows {
			desc := r.description
			if len(desc) > 60 {
				desc = desc[:57] + "..."
			}
			fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", r.name, r.version, desc, r.registry)
		}
		tw.Flush()

		fmt.Fprintf(out, "\n%d package(s). Narrow the list with: clawx search <term>\n", len(rows))

		return nil
	},
}

func init() {
	listCmd.Flags().Bool("refresh", false, "bypass cache and fetch fresh registry indexes")
	listCmd.Flags().Bool("no-pager", false, "print the full listing instead of paging it through $PAGER")
}
