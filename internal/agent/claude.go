package agent

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
)

type claudeProvider struct{}

func (c *claudeProvider) Name() string { return "claude" }

func (c *claudeProvider) Run(p *pkg.Package, params map[string]string, userPrompt string) (int, int64, error) {
	bin, err := findBinary("claude")
	if err != nil {
		return 1, 0, fmt.Errorf("%w\nInstall it from: https://claude.ai/code", err)
	}

	body := pkg.FormatParamsSection(p.Meta.Params, params) + p.MarkdownBody
	tmp, err := writeTempPrompt("clawx-pkg-*.md", body)
	if err != nil {
		return 1, 0, err
	}
	defer os.Remove(tmp)

	args := []string{"--system-prompt-file", tmp}
	if tools := strings.Join(p.Meta.AllowedTools, ","); tools != "" {
		args = append(args, "--allowedTools", tools)
	}
	if userPrompt != "" {
		args = append(args, userPrompt)
	}

	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr

	start := time.Now()
	err = cmd.Run()
	dur := time.Since(start).Milliseconds()
	return exitCodeFrom(err, dur)
}

func (c *claudeProvider) Summarize(p *pkg.Package) error {
	bin, err := findBinary("claude")
	if err != nil {
		return err
	}

	combined := summarizeSystemPrompt + "\n\n---\n\n" + p.MarkdownBody
	tmp, err := writeTempPrompt("clawx-info-*.md", combined)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	// No --allowedTools: zero tool access for summarization, enforced at the
	// subprocess boundary. Do not add allowed tools here.
	cmd := exec.Command(bin, "--system-prompt-file", tmp, "--print")
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
