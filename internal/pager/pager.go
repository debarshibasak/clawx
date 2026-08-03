// Package pager pipes long command output through the user's pager, so a
// catalog of hundreds of packages is browsable instead of scrolling past.
//
// Paging only happens when stdout is a terminal; piped or redirected output is
// always written straight through, so `clawx list | grep ...` keeps working.
package pager

import (
	"io"
	"os"
	"os/exec"
	"strings"
)

// New returns a writer for command output and a close function that must be
// called once writing is done (defer it).
//
// When stdout is a terminal and paging is not disabled, output is piped through
// $PAGER, falling back to `less` and then `more`. Otherwise the writer is
// os.Stdout and close is a no-op.
func New(disabled bool) (io.Writer, func()) {
	if disabled || os.Getenv("CLAWX_NO_PAGER") != "" || !isTerminal(os.Stdout) {
		return os.Stdout, func() {}
	}

	name, args := command()
	if name == "" {
		return os.Stdout, func() {}
	}

	cmd := exec.Command(name, args...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	cmd.Stdin = os.Stdin

	in, err := cmd.StdinPipe()
	if err != nil {
		return os.Stdout, func() {}
	}
	if err := cmd.Start(); err != nil {
		// No usable pager (missing binary, no PTY); fall back to plain output.
		in.Close()
		return os.Stdout, func() {}
	}

	return in, func() {
		// Both errors are expected when the reader quits early (EPIPE, exit 1
		// from less on ^C); the output the user wanted has already been shown.
		_ = in.Close()
		_ = cmd.Wait()
	}
}

// command picks the pager to run. $PAGER wins if set; its value is split on
// whitespace rather than run through a shell, so `PAGER="less -S"` works but
// shell metacharacters do not.
func command() (string, []string) {
	if p := strings.TrimSpace(os.Getenv("PAGER")); p != "" {
		fields := strings.Fields(p)
		if _, err := exec.LookPath(fields[0]); err == nil {
			return fields[0], fields[1:]
		}
	}
	// -F: exit immediately when the output fits one screen, so short listings
	// behave exactly as they did before paging existed.
	// -R: pass through ANSI colour. -X: leave the output on screen after quit.
	if _, err := exec.LookPath("less"); err == nil {
		return "less", []string{"-FRX"}
	}
	if _, err := exec.LookPath("more"); err == nil {
		return "more", nil
	}
	return "", nil
}

func isTerminal(f *os.File) bool {
	info, err := f.Stat()
	if err != nil {
		return false
	}
	return info.Mode()&os.ModeCharDevice != 0
}
