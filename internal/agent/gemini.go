package agent

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// geminiProvider invokes the Google `gemini` CLI (google-gemini/gemini-cli).
//
// Notes:
//   - The package body is delivered as the true system prompt via the
//     GEMINI_SYSTEM_MD env var, which points gemini at a markdown file that
//     fully replaces its built-in system prompt — the moral equivalent of
//     claude's --system-prompt-file.
//   - `allowed_tools` is surfaced in the approval prompt but NOT forwarded:
//     package tool names don't map onto gemini's tool namespace
//     (run_shell_command, ...). Tool access is governed by gemini's own
//     approval modes and settings.json; clawx never passes --yolo.
type geminiProvider struct{}

func (g *geminiProvider) Name() string { return "gemini" }

func (g *geminiProvider) Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error) {
	bin, err := findBinary("gemini")
	if err != nil {
		return 1, 0, fmt.Errorf("%w\nInstall it with: npm install -g @google/gemini-cli", err)
	}

	body := pkg.FormatParamsSection(p.Meta.Params, params) + p.MarkdownBody
	tmp, err := writeTempPrompt("clawx-pkg-*.md", body)
	if err != nil {
		return 1, 0, err
	}
	defer os.Remove(tmp)

	// With no -p flag gemini opens its interactive TUI on the custom system
	// prompt, matching the claude provider's behavior for an empty userPrompt.
	var args []string
	if userPrompt != "" {
		args = append(args, "-p", userPrompt)
	}

	cmd := exec.Command(bin, args...)
	cmd.Env = append(os.Environ(), "GEMINI_SYSTEM_MD="+tmp)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err = cmd.Run()
	dur := time.Since(start).Milliseconds()
	return exitCodeFrom(err, dur)
}

func (g *geminiProvider) Summarize(p *pkg.Package) error {
	bin, err := findBinary("gemini")
	if err != nil {
		return err
	}

	combined := summarizeSystemPrompt + "\n\n---\n\n" + p.MarkdownBody
	tmp, err := writeTempPrompt("clawx-info-*.md", combined)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	// No tool-granting flags; the system prompt forbids tool use and gemini's
	// non-interactive mode cannot approve tool calls on its own.
	cmd := exec.Command(bin, "-p", summarizeUserPrompt)
	cmd.Env = append(os.Environ(), "GEMINI_SYSTEM_MD="+tmp)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (g *geminiProvider) Recommend(briefing string) error {
	bin, err := findBinary("gemini")
	if err != nil {
		return err
	}

	// The briefing rides in the system prompt file rather than argv for the
	// same ARG_MAX reason as the claude provider.
	combined := recommendSystemPrompt + "\n\n---\n\n" + briefing
	tmp, err := writeTempPrompt("clawx-rolladice-*.md", combined)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	cmd := exec.Command(bin, "-p", recommendUserPrompt)
	cmd.Env = append(os.Environ(), "GEMINI_SYSTEM_MD="+tmp)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
