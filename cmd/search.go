package cmd

import (
	"fmt"
	"os"
	"sort"
	"strings"
	"text/tabwriter"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var searchCmd = &cobra.Command{
	Use:   "search <term> [term...]",
	Short: "Search packages across all configured registries",
	Long: `Search packages by name and description across all configured registries.

Matching is case-insensitive. When multiple terms are given, a package must
match all of them. Results are ordered by relevance: exact name matches first,
then name matches, then description matches.

Use --refresh to bypass the local cache and fetch fresh indexes.`,
	Args: cobra.MinimumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		refresh, _ := cmd.Flags().GetBool("refresh")

		terms := make([]string, len(args))
		for i, a := range args {
			terms[i] = strings.ToLower(a)
		}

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
			rank        int // 0 = exact name, 1 = name match, 2 = description match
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
				name := strings.ToLower(entry.Name)
				desc := strings.ToLower(entry.Description)

				rank := -1
				for _, term := range terms {
					switch {
					case name == term:
						rank = max(rank, 0)
					case strings.Contains(name, term):
						rank = max(rank, 1)
					case strings.Contains(desc, term):
						rank = max(rank, 2)
					default:
						rank = -1
					}
					if rank == -1 {
						break
					}
				}
				if rank == -1 {
					continue
				}

				rows = append(rows, row{
					name:        entry.Name,
					version:     entry.Version,
					description: entry.Description,
					registry:    regName,
					rank:        rank,
				})
			}
		}

		if len(rows) == 0 {
			fmt.Printf("No packages matching %q.\n", strings.Join(args, " "))
			return nil
		}

		sort.Slice(rows, func(i, j int) bool {
			if rows[i].rank != rows[j].rank {
				return rows[i].rank < rows[j].rank
			}
			return rows[i].name < rows[j].name
		})

		tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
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

		fmt.Printf("\n%d package(s) matched. Install with: clawx install <name>\n", len(rows))
		return nil
	},
}

func init() {
	searchCmd.Flags().Bool("refresh", false, "bypass cache and fetch fresh registry indexes")
}
