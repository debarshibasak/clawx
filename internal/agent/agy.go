package agent

import (
	"fmt"
	"os"
	"os/exec"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

// agyProvider invokes Google's Antigravity CLI (`agy`), the successor to
// Gemini CLI.
//
// Notes:
//   - agy documents no system-prompt-file flag and no stdin prompt mode, so
//     the whole prompt (params section + body + user prompt) is passed as the
//     -p argument. Package bodies are small markdown files, so ARG_MAX is not
//     a practical concern here.
//   - `allowed_tools` is surfaced in the approval prompt but NOT forwarded.
//     agy governs tool access through its own permission prompts; clawx never
//     passes --dangerously-skip-permissions.
type agyProvider struct{}

func (a *agyProvider) Name() string { return "agy" }

func (a *agyProvider) Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error) {
	bin, err := findBinary("agy")
	if err != nil {
		return 1, 0, fmt.Errorf("%w\nInstall it with: curl -fsSL https://antigravity.google/cli/install.sh | bash", err)
	}

	prompt := pkg.FormatParamsSection(p.Meta.Params, params) + p.MarkdownBody
	if userPrompt != "" {
		prompt += "\n\n---\n\n" + userPrompt
	}

	cmd := exec.Command(bin, "-p", prompt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err = cmd.Run()
	dur := time.Since(start).Milliseconds()
	return exitCodeFrom(err, dur)
}

func (a *agyProvider) Summarize(p *pkg.Package) error {
	bin, err := findBinary("agy")
	if err != nil {
		return err
	}

	prompt := summarizeSystemPrompt + "\n\n---\n\n" + p.MarkdownBody

	// No tool-granting flags; the no-tools posture is carried by the system
	// prompt plus agy's own permission prompts.
	cmd := exec.Command(bin, "-p", prompt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (a *agyProvider) Recommend(briefing string) error {
	bin, err := findBinary("agy")
	if err != nil {
		return err
	}

	prompt := recommendSystemPrompt + "\n\n---\n\n" + briefing + "\n\n" + recommendUserPrompt

	cmd := exec.Command(bin, "-p", prompt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
