package agent

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// codexProvider invokes the OpenAI `codex` CLI.
//
// Notes:
//   - Codex does not have a claude-style --allowedTools flag; the package's
//     declared allowed_tools list is surfaced to the user in the approval
//     prompt but is NOT forwarded as a subprocess flag. Tool permissioning
//     is governed by Codex's own approval/sandbox modes.
//   - The markdown body is passed as the prompt via stdin to avoid ARG_MAX
//     limits and to keep the invocation simple. User-facing TUI interaction
//     is not supported in this path — use claude for interactive sessions.
type codexProvider struct{}

func (c *codexProvider) Name() string { return "codex" }

func (c *codexProvider) Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error) {
	bin, err := findBinary("codex")
	if err != nil {
		return 1, 0, fmt.Errorf("%w\nInstall it with: npm install -g @openai/codex", err)
	}

	prompt := pkg.FormatParamsSection(p.Meta.Params, params) + p.MarkdownBody
	if userPrompt != "" {
		prompt += "\n\n---\n\n" + userPrompt
	}

	cmd := exec.Command(bin, "exec", "-")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err = cmd.Run()
	dur := time.Since(start).Milliseconds()
	return exitCodeFrom(err, dur)
}

func (c *codexProvider) Summarize(p *pkg.Package) error {
	bin, err := findBinary("codex")
	if err != nil {
		return err
	}

	prompt := summarizeSystemPrompt + "\n\n---\n\n" + p.MarkdownBody

	// `exec` in non-interactive mode; codex has no "no tools" flag equivalent
	// to claude's absent --allowedTools, but the system prompt explicitly
	// forbids tool use.
	cmd := exec.Command(bin, "exec", "-")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (c *codexProvider) Recommend(briefing string) error {
	bin, err := findBinary("codex")
	if err != nil {
		return err
	}

	prompt := recommendSystemPrompt + "\n\n---\n\n" + briefing + "\n\n" + recommendUserPrompt

	// As in Summarize: no tool-scoping flag exists here, so the no-tools posture
	// is carried by the system prompt plus Codex's own sandbox.
	cmd := exec.Command(bin, "exec", "-")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
