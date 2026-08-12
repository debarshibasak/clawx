package cmd

import (
	"github.com/adaptive-scale/clawx/internal/config"
	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:   "clawx",
	Short: "Agent-driven package manager",
	Long: `Clawx — an agent-driven package manager.

A package is a markdown file with YAML front matter. Running one means fetching
it from a registry, verifying its SHA256, showing you an approval prompt, and
then executing it by handing the markdown body to an agent CLI as its system
prompt. There is no code generation and no compilation step: the run itself is a
governed agent invocation, and every one is logged.

GETTING STARTED
  Clawx ships with a built-in default registry, so it works with no setup.
  You also need an agent CLI on your PATH (claude by default).

    clawx list                       browse the catalog
    clawx search docker              find packages by name/description
    clawx info install-htop          what would this package do? (read-only)
    clawx run install-htop           approve, then execute it
    clawx rolladice                  suggest what to run next for this project

RUNNING A PACKAGE
    clawx run <name>                 the main path: fetch, verify, approve, run
    clawx run <name>@1.2.0           pin an exact version
    clawx run <name> -p key=value    supply a declared parameter
    clawx run <name> --verbose       stream the agent's output and todo list
    clawx run <name> -y              skip the approval prompt (non-interactive)
    clawx run <pipeline.yaml>        run a chain of packages, step by step

  Without --verbose, clawx prints a single live progress line (elapsed time,
  todo completion, current tool call) and stays quiet otherwise. The agent's
  narrative and final summary are shown only with --verbose.

  Packages listed in a package's depends_on are resolved transitively and run
  first, non-interactively.

REGISTRIES
    clawx add github.com/owner/repo        add a git-backed registry
    clawx add http://host:8080 --server    add a clawx server registry
    clawx list --refresh                   bypass the on-disk index cache

  Indexes are cached under ~/.clawx/cache with a TTL (default 1h). Set
  CLAWX_NO_DEFAULT_REGISTRY=1 to drop the built-in default registry.

VERSION
    clawx version                    version, commit, build date, platform
    clawx version --short            just the version, for scripts

PACKAGE FORMAT
  YAML front matter delimited by ---, then the markdown body that becomes the
  agent's system prompt. Only "name" is required.

    ---
    name: setup-project
    version: 1.0.0
    description: Scaffold a new project directory
    allowed_tools: [bash]
    env_required: []
    depends_on: []
    params:
      - name: project_name
        type: string        # string | int | bool
        required: true
    ---

    You are a project scaffolding assistant. Use the Input Parameters ...

SECURITY MODEL
  allowed_tools is a real security boundary only under the claude provider,
  where it is passed to the subprocess as --allowedTools. Other providers show
  it in the approval prompt but enforce tool access through their own sandbox
  and approval modes. Review a package with "clawx info" before running it.

  "clawx info" and "clawx rolladice" are read-only: their system prompt forbids
  tool use, and under claude no tools are granted at the subprocess boundary.

ENVIRONMENT
  CLAWX_PROVIDER               agent CLI: claude (default), codex, opencode,
                               gemini, agy
  CLAWX_PROVIDER_BIN           absolute path to the agent binary, bypassing
                               PATH lookup
  CLAWX_NO_DEFAULT_REGISTRY=1  do not inject the built-in default registry
  CLAWX_INSTALL_IDS=1          generate and persist a UUID per install
  CLAWX_VERBOSE=1              stream agent output, as if --verbose were passed

LOCAL STATE (all under ~/.clawx/)
  config.json        registries + cache TTL
  cache/<sha>.json   cached registry indexes
  cache/repos/       cloned git-backed registries
  installed.json     install records
  execution.log      NDJSON execution history (see: clawx history)

Run "clawx <command> --help" for detailed help on any command.`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		return config.EnsureDirs()
	},
}

// Execute runs the root command.
func Execute() error {
	return rootCmd.Execute()
}

func init() {
	// Print the wordmark above the root help ("clawx" with no args, "clawx help",
	// "clawx --help"), but not above per-subcommand help.
	defaultHelp := rootCmd.HelpFunc()
	rootCmd.SetHelpFunc(func(c *cobra.Command, args []string) {
		if c == rootCmd {
			writeBanner(c.OutOrStdout())
		}
		defaultHelp(c, args)
	})

	// Enables "clawx --version" alongside the "clawx version" subcommand.
	rootCmd.Version = versionString()
	rootCmd.SetVersionTemplate("clawx {{.Version}}\n")

	rootCmd.AddCommand(
		addCmd,
		listCmd,
		searchCmd,
		runCmd,
		infoCmd,
		uninstallCmd,
		updateCmd,
		historyCmd,
		serverCmd,
		pipelineCmd,
		rolladiceCmd,
		versionCmd,
	)
}
