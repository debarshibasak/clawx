package cmd

import (
	"bufio"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/adaptive-scale/clawx/internal/agent"
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/adaptive-scale/clawx/internal/db"
	"github.com/adaptive-scale/clawx/internal/deps"
	execlog "github.com/adaptive-scale/clawx/internal/log"
	"github.com/adaptive-scale/clawx/internal/pkg"
	"github.com/adaptive-scale/clawx/internal/prompt"
	"github.com/adaptive-scale/clawx/internal/registry"
	"github.com/spf13/cobra"
)

var runCmd = &cobra.Command{
	Use:     "run <package-name>[@version] | <pipeline.yaml>",
	Aliases: []string{"install"},
	Short:   "Fetch, verify, and execute a package with the configured agent",
	Long: `Run a Clawx package.

The package markdown is fetched from the registry, its SHA256 is verified,
you are shown an approval prompt listing required tools and env vars, then
the package is executed via the agent CLI selected by CLAWX_PROVIDER
(default: claude; also supported: codex, opencode, gemini, agy).

Optionally pin a specific version: clawx run kubectl-helper@1.2.0

If the argument is an existing .yaml/.yml file it is treated as a pipeline and
executed step by step — the same as: clawx pipeline <file>

Use --verbose to stream the agent's output (its narrative, tool calls, and todo
list) as the package runs. Without it, clawx shows a single progress line.

"install" is kept as an alias for backward compatibility.

Set CLAWX_INSTALL_IDS=1 to generate and persist a unique ID per installation.`,
	Args: cobra.ExactArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		nameArg := args[0]

		// A pipeline file is dispatched to the pipeline runner so that
		// `clawx run` covers both a single package and a chain of them.
		if looksLikePipelineFile(nameArg) {
			return runPipelineFile(cmd, nameArg)
		}
		userPrompt, _ := cmd.Flags().GetString("prompt")
		paramFlags, _ := cmd.Flags().GetStringArray("param")
		nonInteractive, _ := cmd.Flags().GetBool("yes")
		if verbose, _ := cmd.Flags().GetBool("verbose"); verbose {
			agent.SetVerbose(true)
		}

		// Parse --param key=value flags into a map
		providedParams := make(map[string]string)
		for _, pf := range paramFlags {
			k, v, err := pkg.ParseParamArg(pf)
			if err != nil {
				return err
			}
			providedParams[k] = v
		}

		// Parse name@version
		name, version := parseNameVersion(nameArg)

		// Load config and fetch registry indexes
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if len(cfg.Registries) == 0 {
			return fmt.Errorf("no registries configured — add one with: clawx add <url>")
		}

		fmt.Printf("Searching for package %q...\n", name)
		indexes, errs := registry.FetchAll(cfg, false)
		for _, e := range errs {
			fmt.Fprintf(os.Stderr, "warning: %v\n", e)
		}

		// Load installed DB early so dep resolution can check what's already installed
		installedDB, err := db.Load()
		if err != nil {
			return err
		}

		// --- Auto-dependency resolution ---
		resolver := deps.New(indexes, installedDB)
		missingDeps, err := resolver.Resolve(name)
		if err != nil {
			return err
		}
		if len(missingDeps) > 0 {
			fmt.Fprintf(os.Stderr, "\nThis package requires %d dependenc%s that %s not on this system:\n",
				len(missingDeps), pluralSuffix(len(missingDeps), "y", "ies"),
				pluralSuffix(len(missingDeps), "is", "are"))
			fmt.Fprint(os.Stderr, deps.PrintTree(missingDeps))
			fmt.Fprintf(os.Stderr, "\nInstall %d missing dependenc%s? [y/N]: ",
				len(missingDeps), pluralSuffix(len(missingDeps), "y", "ies"))
			_ = os.Stderr.Sync()

			reader := bufio.NewReader(os.Stdin)
			line, _ := reader.ReadString('\n')
			if strings.TrimSpace(strings.ToLower(line)) != "y" {
				return fmt.Errorf("missing dependencies — install them first or approve auto-install above")
			}

			for _, depName := range missingDeps {
				fmt.Printf("\n── Installing dependency: %s ──\n", depName)
				if err := execInstall(depName, "", indexes, installedDB); err != nil {
					return fmt.Errorf("failed to install dependency %q: %w", depName, err)
				}
				// Reload so subsequent steps reflect what we just installed
				installedDB, err = db.Load()
				if err != nil {
					return err
				}
			}
			// The resolver holds the pre-install DB; rebind it so the approval
			// prompt below reports the state we just created.
			resolver = deps.New(indexes, installedDB)
		}

		entry, registryURL, err := registry.FindPackage(indexes, name, version)
		if err != nil {
			return err
		}

		// Fetch raw bytes
		fmt.Printf("Fetching %s...\n", entry.PackageURL)
		raw, err := pkg.FetchRaw(entry.PackageURL)
		if err != nil {
			return err
		}

		// SHA256 verification — hard fail on mismatch
		actualSHA := pkg.Sum(raw)
		if err := pkg.Verify(raw, entry.SHA256); err != nil {
			return fmt.Errorf("SHA256 mismatch for %s — aborting\n  expected: %s\n  actual:   %s",
				name, entry.SHA256, actualSHA)
		}

		// Parse front matter
		p, err := pkg.Parse(raw)
		if err != nil {
			return fmt.Errorf("invalid package format: %w", err)
		}
		p.SourceURL = entry.PackageURL

		// Resolve parameters (apply defaults, prompt for missing required in interactive mode)
		resolvedParams, err := pkg.ResolveParams(p.Meta.Params, providedParams, !nonInteractive)
		if err != nil {
			return err
		}

		// Check env vars
		envStatus := make(map[string]bool)
		for _, v := range p.Meta.EnvRequired {
			envStatus[v] = os.Getenv(v) != ""
		}

		// Check dependencies — satisfied means installed by clawx *or* already
		// present on the system (see deps.Resolver.Satisfied).
		depStatus := make(map[string]bool)
		for _, dep := range p.Meta.DependsOn {
			depStatus[dep] = resolver.Satisfied(dep)
		}

		// Select provider (claude, codex, opencode, gemini, agy) before approval so the
		// prompt can name the agent the user is approving.
		prov, err := agent.Get()
		if err != nil {
			return err
		}

		// Show approval prompt
		approved, err := prompt.Show(prompt.ApprovalRequest{
			Package:      p,
			EnvStatus:    envStatus,
			DepStatus:    depStatus,
			Params:       resolvedParams,
			RegistryURL:  registryURL,
			ExpectedSHA:  entry.SHA256,
			ActualSHA:    actualSHA,
			AutoApprove:  nonInteractive,
			ProviderName: prov.Name(),
		})
		if err != nil {
			return err
		}
		if !approved {
			fmt.Println("Installation cancelled.")
			return nil
		}

		// Generate install ID if enabled
		var installID string
		if pkg.InstallIDEnabled() {
			installID = pkg.NewInstallID()
		}

		fmt.Printf("\nRunning %s with %s...\n\n", p.Meta.Name, prov.Name())
		exitCode, durationMs, err := prov.Run(p, resolvedParams, userPrompt)
		if err != nil {
			return fmt.Errorf("execution failed: %w", err)
		}

		// Persist installed record
		record := pkg.InstalledRecord{
			Name:         p.Meta.Name,
			Version:      p.Meta.Version,
			SHA256:       actualSHA,
			SourceURL:    entry.PackageURL,
			InstalledAt:  time.Now().UTC(),
			AllowedTools: p.Meta.AllowedTools,
			InstallID:    installID,
		}
		db.Put(installedDB, record)
		if err := db.Save(installedDB); err != nil {
			fmt.Fprintf(os.Stderr, "warning: could not save installed DB: %v\n", err)
		}

		// Append execution log
		outcome := "success"
		if exitCode != 0 {
			outcome = fmt.Sprintf("exit_%d", exitCode)
		}
		_ = outcome // used in future history display
		_ = execlog.Append(&pkg.ExecutionLogEntry{
			Timestamp:   time.Now().UTC(),
			PackageName: p.Meta.Name,
			Version:     p.Meta.Version,
			SHA256:      actualSHA,
			ExitCode:    exitCode,
			DurationMs:  durationMs,
			Approved:    true,
			UserPrompt:  userPrompt,
			InstallID:   installID,
		})

		// Print summary
		fmt.Printf("\n────────────────────────────────────────\n")
		fmt.Printf("Package: %s %s\n", p.Meta.Name, p.Meta.Version)
		fmt.Printf("Duration: %.1fs\n", float64(durationMs)/1000)
		fmt.Printf("Exit code: %d\n", exitCode)
		if installID != "" {
			fmt.Printf("Install ID: %s\n", installID)
		}

		os.Exit(exitCode)
		return nil
	},
}

func init() {
	runCmd.Flags().String("prompt", "", "optional user message to append to the package prompt")
	runCmd.Flags().StringArrayP("param", "p", nil, "package parameter in key=value form (repeatable)")
	runCmd.Flags().BoolP("yes", "y", false, "auto-approve the install prompt (non-interactive)")
	runCmd.Flags().Bool("verbose", false, "stream the agent's output (text, tool calls, todo list) while the package runs")
	runCmd.Flags().Bool("dry-run", false, "pipeline arguments only: validate every step without executing")
}

func parseNameVersion(arg string) (name, version string) {
	parts := strings.SplitN(arg, "@", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return parts[0], ""
}

// pluralSuffix returns singular or plural form based on n.
func pluralSuffix(n int, singular, plural string) string {
	if n == 1 {
		return singular
	}
	return plural
}

// execInstall performs a non-interactive, auto-approved install of a dependency.
// It fetches, verifies, parses, and runs the package, then persists the record.
func execInstall(name, version string, indexes map[string]*pkg.RegistryIndex, installedDB *pkg.InstalledDB) error {
	entry, _, err := registry.FindPackage(indexes, name, version)
	if err != nil {
		return err
	}

	raw, err := pkg.FetchRaw(entry.PackageURL)
	if err != nil {
		return err
	}

	actualSHA := pkg.Sum(raw)
	if err := pkg.Verify(raw, entry.SHA256); err != nil {
		return fmt.Errorf("SHA256 mismatch for %s: expected %s, got %s", name, entry.SHA256, actualSHA)
	}

	p, err := pkg.Parse(raw)
	if err != nil {
		return fmt.Errorf("invalid package format: %w", err)
	}
	p.SourceURL = entry.PackageURL

	// Resolve params using defaults only (no interactive prompts for auto-installed deps)
	resolvedParams, err := pkg.ResolveParams(p.Meta.Params, nil, false)
	if err != nil {
		return err
	}

	var installID string
	if pkg.InstallIDEnabled() {
		installID = pkg.NewInstallID()
	}

	provider, err := agent.Get()
	if err != nil {
		return err
	}
	fmt.Printf("Running %s with %s...\n\n", p.Meta.Name, provider.Name())
	exitCode, durationMs, err := provider.Run(p, resolvedParams, "")
	if err != nil {
		return fmt.Errorf("execution failed: %w", err)
	}

	record := pkg.InstalledRecord{
		Name:         p.Meta.Name,
		Version:      p.Meta.Version,
		SHA256:       actualSHA,
		SourceURL:    entry.PackageURL,
		InstalledAt:  time.Now().UTC(),
		AllowedTools: p.Meta.AllowedTools,
		InstallID:    installID,
	}
	db.Put(installedDB, record)
	if err := db.Save(installedDB); err != nil {
		fmt.Fprintf(os.Stderr, "warning: could not save installed DB: %v\n", err)
	}

	_ = execlog.Append(&pkg.ExecutionLogEntry{
		Timestamp:   time.Now().UTC(),
		PackageName: p.Meta.Name,
		Version:     p.Meta.Version,
		SHA256:      actualSHA,
		ExitCode:    exitCode,
		DurationMs:  durationMs,
		Approved:    true,
		InstallID:   installID,
	})

	fmt.Printf("\nDependency %s installed (exit %d, %.1fs)\n", p.Meta.Name, exitCode, float64(durationMs)/1000)
	return nil
}
