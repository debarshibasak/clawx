package agent

import (
	"fmt"
	"io"
	"os"
	"os/exec"
	"strings"
)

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
