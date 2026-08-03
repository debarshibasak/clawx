package scan

import (
	"os"
	"path/filepath"
	"testing"
)

// writeWorkspace materializes files (path → contents) under a temp dir.
func writeWorkspace(t *testing.T, files map[string]string) string {
	t.Helper()
	root := t.TempDir()
	for rel, content := range files {
		full := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(full), 0755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(full, []byte(content), 0644); err != nil {
			t.Fatal(err)
		}
	}
	return root
}

func fixture() map[string]string {
	return map[string]string{
		"go.mod": `module github.com/acme/widget

go 1.23

require (
	github.com/spf13/cobra v1.8.1 // indirect
	gopkg.in/yaml.v3 v3.0.1
)
`,
		"web/package.json": `{
  "name": "widget-ui",
  "dependencies": {"react": "^18.0.0", "@aws-sdk/client-s3": "^3.0.0"},
  "devDependencies": {"vitest": "^1.0.0"}
}`,
		"Dockerfile":                         "FROM golang:1.23\n",
		"docker-compose.yml":                 "services:\n  api:\n    build: .\n",
		".github/workflows/ci.yml":           "name: ci\non: push\n",
		"Makefile":                           "build:\n\tgo build ./...\n",
		"infra/main.tf":                      `resource "aws_s3_bucket" "b" {}`,
		".env":                               "SECRET=do-not-read\n",
		"internal/widget_test.go":            "package widget\n",
		"deploy/deployment.yaml":             "apiVersion: apps/v1\nkind: Deployment\n",
		"node_modules/left-pad/package.json": `{"name":"left-pad","dependencies":{"ignored-dep":"1.0.0"}}`,
		"vendor/github.com/x/y/go.mod":       "module github.com/x/y\n",
	}
}

func TestScanDetectsProjectsAndLibraries(t *testing.T) {
	r, err := Scan(writeWorkspace(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}

	wantProjects := map[string]string{"go.mod": "github.com/acme/widget", "web/package.json": "widget-ui"}
	got := make(map[string]string)
	for _, p := range r.Projects {
		got[p.Manifest] = p.Name
	}
	for manifest, name := range wantProjects {
		if got[manifest] != name {
			t.Errorf("project %s: got name %q, want %q (all: %+v)", manifest, got[manifest], name, r.Projects)
		}
	}

	for _, want := range []string{"github.com/spf13/cobra", "react", "@aws-sdk/client-s3", "vitest"} {
		if !hasLibrary(r, want) {
			t.Errorf("library %q not detected; got %+v", want, r.Libraries)
		}
	}
	if hasLibrary(r, "ignored-dep") {
		t.Error("dependency from node_modules leaked into the report")
	}
}

func TestScanSkipsVendoredDirectories(t *testing.T) {
	r, err := Scan(writeWorkspace(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range r.Projects {
		if p.Manifest == "node_modules/left-pad/package.json" || p.Manifest == "vendor/github.com/x/y/go.mod" {
			t.Errorf("vendored manifest %s should not be scanned", p.Manifest)
		}
	}
}

func TestScanClassifiesContainersAndFiles(t *testing.T) {
	r, err := Scan(writeWorkspace(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}

	containers := make(map[string]string)
	for _, c := range r.Containers {
		containers[c.Kind] = c.Path
	}
	for _, kind := range []string{"dockerfile", "compose", "kubernetes"} {
		if containers[kind] == "" {
			t.Errorf("container kind %q not detected; got %+v", kind, r.Containers)
		}
	}
	if containers["kubernetes"] != "deploy/deployment.yaml" {
		t.Errorf("kubernetes manifest: got %q", containers["kubernetes"])
	}

	kinds := make(map[string]bool)
	for _, f := range r.Files {
		kinds[f.Kind] = true
	}
	for _, kind := range []string{"ci:github-actions", "build:make", "iac:terraform", "env", "test"} {
		if !kinds[kind] {
			t.Errorf("file kind %q not detected; got %+v", kind, r.Files)
		}
	}
}

func TestSignalsCoverEcosystemsAndTooling(t *testing.T) {
	r, err := Scan(writeWorkspace(t, fixture()))
	if err != nil {
		t.Fatal(err)
	}

	signals := make(map[string]bool)
	for _, s := range Signals(r) {
		signals[s] = true
	}
	for _, want := range []string{
		"go", "golang", "node", "javascript", // ecosystems and aliases
		"docker", "kubernetes", "k8s", // container assets
		"terraform", "github", "actions", // notable files
		"cobra", "react", "aws", // libraries
	} {
		if !signals[want] {
			t.Errorf("signal %q missing from %v", want, Signals(r))
		}
	}
	// Registry domains carry no meaning and must not become signals.
	if signals["github.com"] || signals["gopkg.in"] {
		t.Errorf("registry domain leaked into signals: %v", Signals(r))
	}
}

func TestScanIsDeterministic(t *testing.T) {
	root := writeWorkspace(t, fixture())
	first, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	second, err := Scan(root)
	if err != nil {
		t.Fatal(err)
	}
	if Markdown(first) != Markdown(second) {
		t.Error("two scans of the same workspace produced different reports")
	}
}

func TestScanEmptyDirectory(t *testing.T) {
	r, err := Scan(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	if !r.Empty() {
		t.Errorf("expected an empty report, got %+v", r)
	}
	if len(Signals(r)) != 0 {
		t.Errorf("expected no signals, got %v", Signals(r))
	}
}

func TestScanRejectsNonDirectory(t *testing.T) {
	root := writeWorkspace(t, map[string]string{"file.txt": "hi"})
	if _, err := Scan(filepath.Join(root, "file.txt")); err == nil {
		t.Error("expected an error when scanning a file")
	}
}

func TestParsePyprojectBothLayouts(t *testing.T) {
	pep621 := []byte(`[project]
name = "svc"
dependencies = ["fastapi>=0.100", "httpx"]
`)
	name, libs := parsePyproject(pep621)
	if name != "svc" {
		t.Errorf("name: got %q, want svc", name)
	}
	if !contains(libs, "fastapi") || !contains(libs, "httpx") {
		t.Errorf("PEP 621 deps: got %v", libs)
	}

	poetry := []byte(`[tool.poetry]
name = "svc"

[tool.poetry.dependencies]
python = "^3.11"
requests = "^2.31"
`)
	_, libs = parsePyproject(poetry)
	if !contains(libs, "requests") {
		t.Errorf("poetry deps: got %v", libs)
	}
	if contains(libs, "python") {
		t.Errorf("python itself is not a dependency: got %v", libs)
	}
}

func hasLibrary(r *Report, name string) bool {
	for _, l := range r.Libraries {
		if l.Name == name {
			return true
		}
	}
	return false
}

func contains(list []string, s string) bool {
	for _, v := range list {
		if v == s {
			return true
		}
	}
	return false
}
