package pipeline

import (
	"fmt"
	"os"
	"strings"
	"time"

	"gopkg.in/yaml.v3"

	"github.com/adaptive-scale/clawx/internal/agent"
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/db"
	execlog "github.com/adaptive-scale/clawx/internal/log"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"github.com/adaptive-scale/clawx/internal/registry"
)

// Load parses a pipeline YAML file from the given path.
func Load(path string) (*Pipeline, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("reading pipeline file %s: %w", path, err)
	}
	var p Pipeline
	if err := yaml.Unmarshal(data, &p); err != nil {
		return nil, fmt.Errorf("parsing pipeline %s: %w", path, err)
	}
	if len(p.Steps) == 0 {
		return nil, fmt.Errorf("pipeline %s has no steps", path)
	}
	return &p, nil
}

// Validate resolves all step packages in the given registry indexes, returning
// an error if any package cannot be found. Used for --dry-run validation.
func Validate(p *Pipeline, indexes map[string]*pkg.RegistryIndex) error {
	for i, step := range p.Steps {
		name, version := parseStepPackage(step.Package)
		if _, _, err := registry.FindPackage(indexes, name, version); err != nil {
			return fmt.Errorf("step %d (%s): %w", i+1, stepLabel(step), err)
		}
	}
	return nil
}

// RunOptions controls pipeline execution behaviour.
type RunOptions struct {
	DryRun bool
}

// Run executes all steps of the pipeline in order.
// Progress is written to stdout. Returns the slice of results for each step.
func Run(p *Pipeline, cfg *config.Config, opts RunOptions) ([]StepResult, error) {
	indexes, errs := registry.FetchAll(cfg, false)
	for _, e := range errs {
		fmt.Fprintf(os.Stderr, "warning: %v\n", e)
	}

	if opts.DryRun {
		fmt.Printf("Dry-run: validating %d step(s) in pipeline %q\n", len(p.Steps), p.Name)
		if err := Validate(p, indexes); err != nil {
			return nil, err
		}
		fmt.Println("All steps resolved successfully.")
		return nil, nil
	}

	provider, err := agent.Get()
	if err != nil {
		return nil, err
	}

	installedDB, err := db.Load()
	if err != nil {
		return nil, err
	}

	total := len(p.Steps)
	results := make([]StepResult, 0, total)
	prevExitCode := 0

	for i, step := range p.Steps {
		label := stepLabel(step)
		fmt.Printf("[%d/%d] %s", i+1, total, label)

		if step.OnSuccessOnly && prevExitCode != 0 {
			fmt.Printf(" — skipped (previous step failed)\n")
			results = append(results, StepResult{Step: step, Skipped: true})
			continue
		}

		result, exitCode, err := runStep(step, indexes, installedDB, provider)
		prevExitCode = exitCode

		if err != nil {
			fmt.Printf(" ✗ (error: %v)\n", err)
			results = append(results, StepResult{Step: step, ExitCode: 1, Err: err})
			return results, fmt.Errorf("pipeline aborted at step %d (%s): %w", i+1, label, err)
		}

		status := "✓"
		if exitCode != 0 {
			status = fmt.Sprintf("✗ (exit %d)", exitCode)
		}
		fmt.Printf(" %s  (%.1fs)\n", status, float64(result.DurationMs)/1000)
		results = append(results, result)
	}

	return results, nil
}

// runStep executes a single pipeline step and records it.
func runStep(step Step, indexes map[string]*pkg.RegistryIndex, installedDB *pkg.InstalledDB, provider agent.Provider) (StepResult, int, error) {
	name, version := parseStepPackage(step.Package)

	entry, _, err := registry.FindPackage(indexes, name, version)
	if err != nil {
		return StepResult{Step: step}, 1, err
	}

	raw, err := pkg.FetchRaw(entry.PackageURL)
	if err != nil {
		return StepResult{Step: step}, 1, err
	}

	actualSHA := pkg.Sum(raw)
	if err := pkg.Verify(raw, entry.SHA256); err != nil {
		return StepResult{Step: step}, 1,
			fmt.Errorf("SHA256 mismatch for %s: expected %s, got %s", name, entry.SHA256, actualSHA)
	}

	p, err := pkg.Parse(raw)
	if err != nil {
		return StepResult{Step: step}, 1, fmt.Errorf("invalid package format: %w", err)
	}
	p.SourceURL = entry.PackageURL

	// Resolve params: step-supplied values + defaults; no interactive prompts in pipeline mode
	resolvedParams, err := pkg.ResolveParams(p.Meta.Params, step.Params, false)
	if err != nil {
		return StepResult{Step: step}, 1, err
	}

	exitCode, durationMs, err := provider.Run(p, resolvedParams, "")
	if err != nil {
		return StepResult{Step: step, DurationMs: durationMs}, exitCode, err
	}

	// Persist record
	record := pkg.InstalledRecord{
		Name:         p.Meta.Name,
		Version:      p.Meta.Version,
		SHA256:       actualSHA,
		SourceURL:    entry.PackageURL,
		InstalledAt:  time.Now().UTC(),
		AllowedTools: p.Meta.AllowedTools,
	}
	db.Put(installedDB, record)
	_ = db.Save(installedDB)

	_ = execlog.Append(&pkg.ExecutionLogEntry{
		Timestamp:   time.Now().UTC(),
		PackageName: p.Meta.Name,
		Version:     p.Meta.Version,
		SHA256:      actualSHA,
		ExitCode:    exitCode,
		DurationMs:  durationMs,
		Approved:    true,
	})

	return StepResult{Step: step, ExitCode: exitCode, DurationMs: durationMs}, exitCode, nil
}

// stepLabel returns the display name for a step.
func stepLabel(s Step) string {
	if s.Name != "" {
		return s.Name
	}
	return s.Package
}

// parseStepPackage splits "name@version" into (name, version).
func parseStepPackage(s string) (name, version string) {
	parts := strings.SplitN(s, "@", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return parts[0], ""
}
