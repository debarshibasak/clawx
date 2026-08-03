package agent

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

const recommendSystemPrompt = "You are a Clawx package advisor. " +
	"The user will provide a briefing describing their workspace (projects, libraries, container assets, notable files), " +
	"the Clawx packages they already have installed, and the catalog of packages available from their configured registries. " +
	"Recommend which catalog packages they should install next, most valuable first. " +
	"Only recommend packages that appear in the catalog — never invent a package name — and skip anything already installed. " +
	"For each pick, give the exact command (clawx install <name>) and one or two sentences tying it to something concrete in their workspace. " +
	"Say so plainly if the catalog has nothing worth installing. " +
	"Do NOT execute any tools or commands. Your response is purely advisory."

// recommendUserPrompt is passed as the prompt argument so providers that read a
// prompt from stdin or argv have one, rather than blocking on an empty stdin.
const recommendUserPrompt = "Recommend what I should install next."

// summarizeUserPrompt fills the same role as recommendUserPrompt for
// providers that require a non-empty user prompt alongside a system prompt.
const summarizeUserPrompt = "Summarize what this package will do when executed."

const summarizeSystemPrompt = "You are a package documentation assistant. " +
	"The user will provide the body of a Clawx package (a markdown file with instructions for an AI agent). " +
	"Summarize what the package will do when executed: what tasks it performs, what tools it uses, " +
	"what files or system state it may change, and any security considerations. " +
	"Be specific and concise. Do NOT execute any tools or commands. " +
	"Your response is purely explanatory."

// writeTempPrompt writes content to a temp file and returns its path.
// The caller is responsible for removing it.
func writeTempPrompt(pattern, content string) (string, error) {
	f, err := os.CreateTemp("", pattern)
	if err != nil {
		return "", fmt.Errorf("creating temp file: %w", err)
	}
	if _, err := f.WriteString(content); err != nil {
		f.Close()
		os.Remove(f.Name())
		return "", fmt.Errorf("writing temp file: %w", err)
	}
	if err := f.Close(); err != nil {
		os.Remove(f.Name())
		return "", err
	}
	return f.Name(), nil
}

// stringReader returns an io.Reader over s. Used to pipe prompts as stdin.
func stringReader(s string) io.Reader { return strings.NewReader(s) }

// exitCodeFrom converts cmd.Run()'s error into (code, duration, runErr).
// A non-zero child exit is not a Go error — it's returned via code.
func exitCodeFrom(err error, durationMs int64) (int, int64, error) {
	if err == nil {
		return 0, durationMs, nil
	}
	if ee, ok := err.(*exec.ExitError); ok {
		return ee.ExitCode(), durationMs, nil
	}
	return 1, durationMs, err
}
