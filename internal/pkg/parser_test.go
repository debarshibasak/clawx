package pkg

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const validPackage = `---
name: hello
version: 1.0.0
description: Say hello
allowed_tools:
  - bash
params:
  - name: who
    type: string
    required: false
    default: world
---

Greet the user named in the parameters.
`

func TestParseValid(t *testing.T) {
	raw := []byte(validPackage)
	p, err := Parse(raw)
	if err != nil {
		t.Fatalf("Parse: %v", err)
	}
	if p.Meta.Name != "hello" {
		t.Errorf("Name = %q, want hello", p.Meta.Name)
	}
	if p.Meta.Version != "1.0.0" {
		t.Errorf("Version = %q, want 1.0.0", p.Meta.Version)
	}
	if len(p.Meta.AllowedTools) != 1 || p.Meta.AllowedTools[0] != "bash" {
		t.Errorf("AllowedTools = %v, want [bash]", p.Meta.AllowedTools)
	}
	if len(p.Meta.Params) != 1 || p.Meta.Params[0].Name != "who" {
		t.Errorf("Params = %+v, want one param named who", p.Meta.Params)
	}
	if !strings.HasPrefix(p.MarkdownBody, "Greet the user") {
		t.Errorf("MarkdownBody = %q, want body without front matter", p.MarkdownBody)
	}
	if p.SHA256 != Sum(raw) {
		t.Errorf("SHA256 = %q, want Sum of raw bytes", p.SHA256)
	}
}

func TestParseMissingFrontMatter(t *testing.T) {
	if _, err := Parse([]byte("just a markdown body")); err == nil {
		t.Fatal("Parse accepted input without front matter")
	}
}

func TestParseMissingName(t *testing.T) {
	src := "---\nversion: 1.0.0\n---\nbody\n"
	if _, err := Parse([]byte(src)); err == nil {
		t.Fatal("Parse accepted front matter without name")
	}
}

func TestVerify(t *testing.T) {
	raw := []byte("package bytes")
	if err := Verify(raw, Sum(raw)); err != nil {
		t.Errorf("Verify with matching hash: %v", err)
	}
	if err := Verify(raw, strings.Repeat("ab", 32)); err == nil {
		t.Error("Verify accepted a wrong hash")
	}
	// Empty expected hash is the trust-on-first-use path.
	if err := Verify(raw, ""); err != nil {
		t.Errorf("Verify with empty expected hash: %v", err)
	}
}

func TestReadFileNormalizedCRLF(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "pkg.md")
	if err := os.WriteFile(path, []byte("---\r\nname: x\r\n---\r\nbody\r\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFileNormalized(path)
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(got), "\r") {
		t.Error("ReadFileNormalized left CRLF line endings in place")
	}
	want := Sum([]byte("---\nname: x\n---\nbody\n"))
	if Sum(got) != want {
		t.Error("SHA of normalized CRLF file differs from the LF equivalent")
	}
}
