package cmd

import (
	"bytes"
	"strings"
	"testing"
)

func TestVersionStringPrefersLinkerStamp(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })

	version = "v1.2.3"
	if got := versionString(); got != "v1.2.3" {
		t.Fatalf("versionString() = %q, want %q", got, "v1.2.3")
	}
}

func TestVersionStringFallsBackWhenUnstamped(t *testing.T) {
	origVersion := version
	t.Cleanup(func() { version = origVersion })

	// An unstamped build must never report an empty version: it either picks up
	// the module version from the build info or reports "dev".
	for _, unstamped := range []string{"", "dev"} {
		version = unstamped
		if got := versionString(); got == "" {
			t.Fatalf("versionString() with version=%q returned an empty string", unstamped)
		}
	}
}

func TestCommitStringPrefersLinkerStamp(t *testing.T) {
	orig := commit
	t.Cleanup(func() { commit = orig })

	commit = "abcdef123456"
	if got := commitString(); got != "abcdef123456" {
		t.Fatalf("commitString() = %q, want %q", got, "abcdef123456")
	}
}

func TestBuildDatePrefersLinkerStamp(t *testing.T) {
	orig := date
	t.Cleanup(func() { date = orig })

	date = "2026-01-02T03:04:05Z"
	if got := buildDate(); got != date {
		t.Fatalf("buildDate() = %q, want %q", got, date)
	}
}

func TestVersionCmdShortPrintsOnlyVersion(t *testing.T) {
	orig := version
	t.Cleanup(func() { version = orig })
	version = "v9.9.9"

	var out bytes.Buffer
	versionCmd.SetOut(&out)
	t.Cleanup(func() { versionCmd.SetOut(nil) })

	if err := versionCmd.Flags().Set("short", "true"); err != nil {
		t.Fatalf("setting --short: %v", err)
	}
	t.Cleanup(func() { _ = versionCmd.Flags().Set("short", "false") })

	if err := versionCmd.RunE(versionCmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}

	if got := strings.TrimSpace(out.String()); got != "v9.9.9" {
		t.Fatalf("--short output = %q, want %q", got, "v9.9.9")
	}
}

func TestVersionCmdReportsDetails(t *testing.T) {
	origVersion, origCommit, origDate := version, commit, date
	t.Cleanup(func() { version, commit, date = origVersion, origCommit, origDate })
	version, commit, date = "v9.9.9", "deadbeef1234", "2026-01-02T03:04:05Z"

	var out bytes.Buffer
	versionCmd.SetOut(&out)
	t.Cleanup(func() { versionCmd.SetOut(nil) })

	if err := versionCmd.RunE(versionCmd, nil); err != nil {
		t.Fatalf("RunE: %v", err)
	}

	got := out.String()
	for _, want := range []string{"clawx v9.9.9", "deadbeef1234", "2026-01-02T03:04:05Z", "os/arch:"} {
		if !strings.Contains(got, want) {
			t.Errorf("version output missing %q\ngot:\n%s", want, got)
		}
	}
}
