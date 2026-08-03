package agent

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// opencodeProvider invokes the `opencode` CLI (sst/opencode).
//
// Notes:
//   - `allowed_tools` is surfaced in the approval prompt but not forwarded
//     as a subprocess flag. OpenCode governs tool access via its own
//     permission model (opencode.json / config).
//   - The prompt is piped via stdin to avoid ARG_MAX limits.
type opencodeProvider struct{}

func (o *opencodeProvider) Name() string { return "opencode" }

func (o *opencodeProvider) Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error) {
	bin, err := findBinary("opencode")
	if err != nil {
		return 1, 0, fmt.Errorf("%w\nInstall it from: https://opencode.ai", err)
	}

	prompt := pkg.FormatParamsSection(p.Meta.Params, params) + p.MarkdownBody
	if userPrompt != "" {
		prompt += "\n\n---\n\n" + userPrompt
	}

	cmd := exec.Command(bin, "run")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err = cmd.Run()
	dur := time.Since(start).Milliseconds()
	return exitCodeFrom(err, dur)
}

func (o *opencodeProvider) Summarize(p *pkg.Package) error {
	bin, err := findBinary("opencode")
	if err != nil {
		return err
	}

	prompt := summarizeSystemPrompt + "\n\n---\n\n" + p.MarkdownBody

	cmd := exec.Command(bin, "run")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (o *opencodeProvider) Recommend(briefing string) error {
	bin, err := findBinary("opencode")
	if err != nil {
		return err
	}

	prompt := recommendSystemPrompt + "\n\n---\n\n" + briefing + "\n\n" + recommendUserPrompt

	// No tool-scoping flag is forwarded; OpenCode's own permission model plus
	// the system prompt keep this advisory-only.
	cmd := exec.Command(bin, "run")
	cmd.Stdin = stringReader(prompt)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
