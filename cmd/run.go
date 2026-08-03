package cmd

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/pipeline"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

// looksLikePipelineFile reports whether arg should be treated as a pipeline
// document rather than a package name: a .yaml/.yml path that exists on disk.
func looksLikePipelineFile(arg string) bool {
	switch strings.ToLower(filepath.Ext(arg)) {
	case ".yaml", ".yml":
	default:
		return false
	}
	info, err := os.Stat(arg)
	return err == nil && !info.IsDir()
}

var pipelineCmd = &cobra.Command{
	Use:     "pipeline <pipeline.yaml>",
	Aliases: []string{"pipe"},
	Short:   "Execute a multi-step pipeline of packages",
	Long: `Run a pipeline file — a YAML document that chains multiple packages in sequence.

Each step names a package (optionally @version), supplies param values, and can
be marked on_success_only to abort remaining steps on failure.

Example pipeline.yaml:

  name: my-pipeline
  steps:
    - package: hello-world
      name: "Verify setup"
    - package: setup-project
      name: "Scaffold project"
      params:
        project_name: myapp
        language: go
      on_success_only: true

"clawx run <pipeline.yaml>" is equivalent to this command.

Set CLAWX_PROVIDER to choose the agent backend (default: claude).
Use --dry-run to validate all packages exist without executing anything.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		return runPipelineFile(cmd, args[0])
	},
}

// runPipelineFile executes a pipeline document. It backs both `clawx pipeline`
// and `clawx run <file.yaml>`.
func runPipelineFile(cmd *cobra.Command, pipelinePath string) error {
	dryRun, _ := cmd.Flags().GetBool("dry-run")

	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if len(cfg.Registries) == 0 {
		return fmt.Errorf("no registries configured — add one with: clawx add <url>")
	}

	p, err := pipeline.Load(pipelinePath)
	if err != nil {
		return err
	}

	// Print pipeline preview
	fmt.Printf("\nPipeline: %s  (%d step(s))\n", p.Name, len(p.Steps))
	fmt.Println("────────────────────────────────────────")
	for i, step := range p.Steps {
		label := step.Package
		if step.Name != "" {
			label = step.Name + " (" + step.Package + ")"
		}
		flags := ""
		if step.OnSuccessOnly {
			flags = "  [on_success_only]"
		}
		fmt.Printf("  %d. %s%s\n", i+1, label, flags)
		if len(step.Params) > 0 {
			for k, v := range step.Params {
				fmt.Printf("       %s = %s\n", k, v)
			}
		}
	}
	fmt.Println("────────────────────────────────────────")

	if dryRun {
		fmt.Println("\nDry-run mode: validating packages across all registries...")
		indexes, errs := registry.FetchAll(cfg, false)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", e)
		}
		if err := pipeline.Validate(p, indexes); err != nil {
			return err
		}
		fmt.Println("All packages resolved. Pipeline is valid.")
		return nil
	}

	fmt.Println()
	results, err := pipeline.Run(p, cfg, pipeline.RunOptions{})

	// Print summary table
	if len(results) > 0 {
		fmt.Println("\n────────────────────────────────────────")
		fmt.Println("  Pipeline Summary")
		fmt.Println("────────────────────────────────────────")
		for i, r := range results {
			label := r.Step.Package
			if r.Step.Name != "" {
				label = r.Step.Name
			}
			switch {
			case r.Skipped:
				fmt.Printf("  [%d] %-30s  skipped\n", i+1, label)
			case r.Err != nil:
				fmt.Printf("  [%d] %-30s  error: %v\n", i+1, label, r.Err)
			default:
				fmt.Printf("  [%d] %-30s  exit %-3d  %.1fs\n", i+1, label, r.ExitCode, float64(r.DurationMs)/1000)
			}
		}
	}

	return err
}

func init() {
	pipelineCmd.Flags().Bool("dry-run", false, "validate all pipeline steps without executing them")
}
