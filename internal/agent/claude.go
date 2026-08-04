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

	// Always run headless: without --print and a prompt, the claude CLI opens
	// its interactive REPL and the recorded exit code is meaningless.
	if userPrompt == "" {
		userPrompt = "Execute the instructions in your system prompt now."
	}
	// stream-json (which requires --verbose) lets clawx render live progress
	// from the event stream: a todo/tool spinner by default, the full output
	// with clawx --verbose. The prompt must precede --allowedTools: it is a
	// variadic flag and would swallow a trailing positional argument as
	// another tool name.
	args := []string{"--system-prompt-file", tmp, "--print", "--verbose",
		"--output-format", "stream-json", userPrompt}
	if tools := strings.Join(p.Meta.AllowedTools, ","); tools != "" {
		args = append(args, "--allowedTools", tools)
	}

	cmd := exec.Command(bin, args...)
	cmd.Stdin = os.Stdin
	cmd.Stderr = os.Stderr
	stdout, err := cmd.StdoutPipe()
	if err != nil {
		return 1, 0, err
	}

	start := time.Now()
	if err := cmd.Start(); err != nil {
		return 1, 0, err
	}
	ren := newClaudeRenderer()
	// The agent's narrative (including its final summary) is only surfaced in
	// verbose mode; the default UX is the spinner plus clawx's own footer.
	_, _ = consumeClaudeStream(stdout, ren)
	err = cmd.Wait()
	ren.finish()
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
	cmd := exec.Command(bin, "--system-prompt-file", tmp, "--print", summarizeUserPrompt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}

func (c *claudeProvider) Recommend(briefing string) error {
	bin, err := findBinary("claude")
	if err != nil {
		return err
	}

	// The briefing goes in the system prompt file rather than argv: it embeds a
	// whole registry catalog and would otherwise risk ARG_MAX.
	combined := recommendSystemPrompt + "\n\n---\n\n" + briefing
	tmp, err := writeTempPrompt("clawx-rolladice-*.md", combined)
	if err != nil {
		return err
	}
	defer os.Remove(tmp)

	// No --allowedTools: recommending is advisory and gets zero tool access,
	// enforced at the subprocess boundary exactly as in Summarize.
	cmd := exec.Command(bin, "--system-prompt-file", tmp, "--print", recommendUserPrompt)
	cmd.Stdin = os.Stdin
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	return cmd.Run()
}
