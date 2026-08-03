// Package scan inspects a workspace directory and reports what lives there:
// which project ecosystems are present, the libraries they declare, container
// and orchestration assets, and other notable files (CI, IaC, build, tests).
//
// The report is the input to `clawx rolladice`, which matches it against the
// package catalogs served by the configured registries. Only manifest files are
// ever read — source files and secret files (.env and friends) are recorded by
// path only, never opened.
package scan

import (
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
)

// Walk limits. A workspace scan must stay cheap enough to run interactively.
const (
	maxDepth         = 6
	maxFiles         = 20000
	maxManifestBytes = 1 << 20 // manifests larger than this are read truncated
	maxLibraries     = 200
	maxYAMLSniffs    = 250 // content peeks used to spot Kubernetes manifests
	maxPerFileKind   = 6   // paths recorded per notable-file kind (counts are exact)
	maxContainers    = 20
	maxSignals       = 120
)

// Project is one detected ecosystem root: a manifest and what it declares.
type Project struct {
	Ecosystem string // go, node, python, rust, java, ruby, php, dotnet
	Manifest  string // path relative to the scan root
	Name      string // module/package name, when the manifest declares one
}

// Library is a third-party dependency declared by a project manifest.
type Library struct {
	Ecosystem string
	Name      string
}

// Container is a container or orchestration asset.
type Container struct {
	Kind string // dockerfile, compose, kubernetes, helm, devcontainer
	Path string
}

// NotableFile is a file that says something about how the project is built,
// deployed, or tested. Kind is "group" or "group:tool" (e.g. "ci:github-actions").
type NotableFile struct {
	Kind string
	Path string
}

// Report is the result of scanning a workspace.
type Report struct {
	Root       string
	Projects   []Project
	Libraries  []Library
	Containers []Container
	Files      []NotableFile
	Counts     map[string]int // notable-file kind → total seen (Files is capped per kind)
	Truncated  bool           // the walk hit maxFiles and stopped early
}

// Empty reports whether the scan found nothing worth reporting.
func (r *Report) Empty() bool {
	return len(r.Projects) == 0 && len(r.Libraries) == 0 &&
		len(r.Containers) == 0 && len(r.Files) == 0
}

// Scan walks root and classifies everything it finds. Unreadable entries are
// skipped rather than failing the scan: a partial report is still useful.
func Scan(root string) (*Report, error) {
	abs, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	info, err := os.Stat(abs)
	if err != nil {
		return nil, err
	}
	if !info.IsDir() {
		return nil, fmt.Errorf("%s is not a directory", abs)
	}

	s := &scanner{
		report:   &Report{Root: abs, Counts: make(map[string]int)},
		libSeen:  make(map[string]bool),
		projSeen: make(map[string]bool),
		contSeen: make(map[string]bool),
		kindSeen: make(map[string]int),
	}

	walkErr := filepath.WalkDir(abs, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return nil // unreadable entry — skip it
		}
		rel, relErr := filepath.Rel(abs, p)
		if relErr != nil || rel == "." {
			return nil
		}
		rel = filepath.ToSlash(rel)

		if d.IsDir() {
			if skipDir(d.Name()) {
				return fs.SkipDir
			}
			if strings.Count(rel, "/")+1 >= maxDepth {
				return fs.SkipDir
			}
			return nil
		}

		s.files++
		if s.files > maxFiles {
			s.report.Truncated = true
			return fs.SkipAll
		}
		s.classify(abs, rel, d.Name())
		return nil
	})
	if walkErr != nil {
		return nil, walkErr
	}

	s.finish()
	return s.report, nil
}

// skipDirs are directories whose contents describe dependencies or build output
// rather than the project itself.
var skipDirs = map[string]bool{
	"node_modules": true, "vendor": true, "venv": true, "__pycache__": true,
	"dist": true, "build": true, "target": true, "out": true, "obj": true,
	"coverage": true, "site-packages": true, "bower_components": true,
	"testdata": false, // fixtures are informative — keep them
}

// keepDotDirs are dot-directories worth descending into.
var keepDotDirs = map[string]bool{
	".github": true, ".gitlab": true, ".circleci": true, ".devcontainer": true,
}

func skipDir(name string) bool {
	lower := strings.ToLower(name)
	if skipDirs[lower] {
		return true
	}
	if strings.HasPrefix(name, ".") && !keepDotDirs[lower] {
		return true
	}
	return false
}

type scanner struct {
	report   *Report
	files    int
	sniffs   int
	libSeen  map[string]bool
	projSeen map[string]bool
	contSeen map[string]bool
	kindSeen map[string]int
}

func (s *scanner) classify(root, rel, name string) {
	lower := strings.ToLower(name)

	// Project manifests are also dependency manifests — parse and return.
	if s.classifyManifest(root, rel, lower) {
		return
	}
	if kind := containerKind(lower); kind != "" {
		s.addContainer(kind, rel)
		return
	}
	if kind := notableKind(rel, lower); kind != "" {
		s.addFile(kind, rel)
		return
	}
	// Unclassified YAML may still be a Kubernetes manifest.
	if strings.HasSuffix(lower, ".yaml") || strings.HasSuffix(lower, ".yml") {
		if s.sniffs < maxYAMLSniffs {
			s.sniffs++
			if looksLikeKubernetes(readCapped(filepath.Join(root, filepath.FromSlash(rel)), 4096)) {
				s.addContainer("kubernetes", rel)
			}
		}
	}
}

// classifyManifest handles files that declare a project and its dependencies.
// It reports whether the file was a manifest.
func (s *scanner) classifyManifest(root, rel, lower string) bool {
	full := filepath.Join(root, filepath.FromSlash(rel))
	read := func() []byte { return readCapped(full, maxManifestBytes) }

	switch {
	case lower == "go.mod":
		data := read()
		s.addProject("go", rel, goModuleName(data))
		s.addLibs("go", parseGoMod(data))
	case lower == "package.json":
		name, libs := parsePackageJSON(read())
		s.addProject("node", rel, name)
		s.addLibs("node", libs)
	case lower == "requirements.txt":
		s.addProject("python", rel, "")
		s.addLibs("python", parseRequirements(read()))
	case lower == "pyproject.toml":
		name, libs := parsePyproject(read())
		s.addProject("python", rel, name)
		s.addLibs("python", libs)
	case lower == "pipfile" || lower == "setup.py" || lower == "environment.yml":
		s.addProject("python", rel, "")
	case lower == "cargo.toml":
		name, libs := parseTOMLSections(read(), []string{"dependencies", "dev-dependencies"})
		s.addProject("rust", rel, name)
		s.addLibs("rust", libs)
	case lower == "pom.xml":
		s.addProject("java", rel, "")
		s.addLibs("java", parsePom(read()))
	case lower == "build.gradle" || lower == "build.gradle.kts":
		s.addProject("java", rel, "")
		s.addLibs("java", parseGradle(read()))
	case lower == "gemfile":
		s.addProject("ruby", rel, "")
		s.addLibs("ruby", parseGemfile(read()))
	case lower == "composer.json":
		name, libs := parseComposer(read())
		s.addProject("php", rel, name)
		s.addLibs("php", libs)
	case strings.HasSuffix(lower, ".csproj") || strings.HasSuffix(lower, ".fsproj"):
		s.addProject("dotnet", rel, strings.TrimSuffix(path.Base(rel), path.Ext(rel)))
	default:
		return false
	}
	return true
}

func (s *scanner) addProject(ecosystem, manifest, name string) {
	key := ecosystem + "|" + manifest
	if s.projSeen[key] {
		return
	}
	s.projSeen[key] = true
	s.report.Projects = append(s.report.Projects, Project{
		Ecosystem: ecosystem, Manifest: manifest, Name: strings.TrimSpace(name),
	})
}

func (s *scanner) addLibs(ecosystem string, names []string) {
	for _, n := range names {
		if len(s.report.Libraries) >= maxLibraries {
			s.report.Truncated = true
			return
		}
		n = strings.TrimSpace(n)
		if n == "" || len(n) > 120 {
			continue
		}
		key := ecosystem + "|" + strings.ToLower(n)
		if s.libSeen[key] {
			continue
		}
		s.libSeen[key] = true
		s.report.Libraries = append(s.report.Libraries, Library{Ecosystem: ecosystem, Name: n})
	}
}

func (s *scanner) addContainer(kind, rel string) {
	key := kind + "|" + rel
	if s.contSeen[key] || len(s.report.Containers) >= maxContainers {
		return
	}
	s.contSeen[key] = true
	s.report.Containers = append(s.report.Containers, Container{Kind: kind, Path: rel})
}

func (s *scanner) addFile(kind, rel string) {
	s.report.Counts[kind]++
	if s.kindSeen[kind] >= maxPerFileKind {
		return
	}
	s.kindSeen[kind]++
	s.report.Files = append(s.report.Files, NotableFile{Kind: kind, Path: rel})
}

// finish sorts every slice so a given workspace always produces the same report.
func (s *scanner) finish() {
	r := s.report
	sort.Slice(r.Projects, func(i, j int) bool {
		if r.Projects[i].Ecosystem != r.Projects[j].Ecosystem {
			return r.Projects[i].Ecosystem < r.Projects[j].Ecosystem
		}
		return r.Projects[i].Manifest < r.Projects[j].Manifest
	})
	sort.Slice(r.Libraries, func(i, j int) bool {
		if r.Libraries[i].Ecosystem != r.Libraries[j].Ecosystem {
			return r.Libraries[i].Ecosystem < r.Libraries[j].Ecosystem
		}
		return r.Libraries[i].Name < r.Libraries[j].Name
	})
	sort.Slice(r.Containers, func(i, j int) bool {
		if r.Containers[i].Kind != r.Containers[j].Kind {
			return r.Containers[i].Kind < r.Containers[j].Kind
		}
		return r.Containers[i].Path < r.Containers[j].Path
	})
	sort.Slice(r.Files, func(i, j int) bool {
		if r.Files[i].Kind != r.Files[j].Kind {
			return r.Files[i].Kind < r.Files[j].Kind
		}
		return r.Files[i].Path < r.Files[j].Path
	})
}

func containerKind(lower string) string {
	switch {
	case lower == "dockerfile" || strings.HasPrefix(lower, "dockerfile.") || strings.HasSuffix(lower, ".dockerfile"):
		return "dockerfile"
	case lower == "docker-compose.yml" || lower == "docker-compose.yaml" ||
		lower == "compose.yml" || lower == "compose.yaml":
		return "compose"
	case lower == "chart.yaml" || lower == "chart.yml":
		return "helm"
	case lower == "devcontainer.json":
		return "devcontainer"
	case lower == "kustomization.yaml" || lower == "kustomization.yml" ||
		lower == "skaffold.yaml" || lower == "skaffold.yml":
		return "kubernetes"
	case lower == ".dockerignore":
		return "dockerfile"
	}
	return ""
}

// notableKind classifies non-manifest files. Returns "" when the file says
// nothing interesting about the project.
func notableKind(rel, lower string) string {
	switch {
	// Continuous integration
	case strings.HasPrefix(rel, ".github/workflows/") &&
		(strings.HasSuffix(lower, ".yml") || strings.HasSuffix(lower, ".yaml")):
		return "ci:github-actions"
	case lower == ".gitlab-ci.yml" || lower == ".gitlab-ci.yaml":
		return "ci:gitlab"
	case lower == "jenkinsfile":
		return "ci:jenkins"
	case strings.HasPrefix(rel, ".circleci/"):
		return "ci:circleci"
	case lower == "azure-pipelines.yml" || lower == "azure-pipelines.yaml":
		return "ci:azure"
	case lower == ".travis.yml":
		return "ci:travis"

	// Infrastructure as code
	case strings.HasSuffix(lower, ".tf") || strings.HasSuffix(lower, ".tfvars"):
		return "iac:terraform"
	case lower == "terragrunt.hcl":
		return "iac:terragrunt"
	case lower == "pulumi.yaml" || lower == "pulumi.yml":
		return "iac:pulumi"
	case lower == "serverless.yml" || lower == "serverless.yaml":
		return "iac:serverless"
	case lower == "ansible.cfg" || lower == "playbook.yml" || strings.HasPrefix(rel, "ansible/"):
		return "iac:ansible"
	case lower == "vagrantfile":
		return "iac:vagrant"

	// Build orchestration
	case lower == "makefile" || lower == "gnumakefile":
		return "build:make"
	case lower == "taskfile.yml" || lower == "taskfile.yaml":
		return "build:task"
	case lower == "justfile":
		return "build:just"
	case lower == "cmakelists.txt":
		return "build:cmake"
	case lower == "build.bazel" || lower == "workspace.bazel":
		return "build:bazel"

	// Tests
	case strings.HasSuffix(lower, "_test.go") ||
		strings.HasSuffix(lower, "_test.py") ||
		strings.HasPrefix(lower, "test_") && strings.HasSuffix(lower, ".py") ||
		strings.HasSuffix(lower, ".test.js") || strings.HasSuffix(lower, ".test.ts") ||
		strings.HasSuffix(lower, ".spec.js") || strings.HasSuffix(lower, ".spec.ts") ||
		strings.HasSuffix(lower, "_spec.rb") ||
		lower == "conftest.py" || lower == "pytest.ini" ||
		strings.HasPrefix(lower, "jest.config.") || strings.HasPrefix(lower, "vitest.config."):
		return "test"

	// Lint / format
	case lower == ".golangci.yml" || lower == ".golangci.yaml" ||
		strings.HasPrefix(lower, ".eslintrc") || strings.HasPrefix(lower, ".prettierrc") ||
		lower == "ruff.toml" || lower == ".pre-commit-config.yaml" || lower == ".editorconfig":
		return "lint"

	// Data / schema
	case strings.HasSuffix(lower, ".sql"):
		return "data:sql"
	case strings.Contains(rel, "migrations/"):
		return "data:migrations"
	case lower == "schema.prisma":
		return "data:prisma"

	// Secrets: recorded by path only — contents are never read.
	case lower == ".env" || strings.HasPrefix(lower, ".env."):
		return "env"

	// Docs
	case strings.HasPrefix(lower, "readme") || strings.HasPrefix(lower, "contributing") ||
		lower == "mkdocs.yml" || strings.HasPrefix(rel, "docs/"):
		return "docs"
	}
	return ""
}

func looksLikeKubernetes(head []byte) bool {
	s := string(head)
	return strings.Contains(s, "apiVersion:") && strings.Contains(s, "kind:")
}

func readCapped(path string, limit int64) []byte {
	f, err := os.Open(path)
	if err != nil {
		return nil
	}
	defer f.Close()
	data, err := io.ReadAll(io.LimitReader(f, limit))
	if err != nil {
		return nil
	}
	return data
}

// ---- manifest parsers -------------------------------------------------------
//
// Every parser is deliberately lenient: a manifest we cannot parse yields no
// libraries rather than an error. Recommendations degrade, nothing breaks.

func goModuleName(data []byte) string {
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "module ") {
			return strings.TrimSpace(strings.TrimPrefix(line, "module "))
		}
	}
	return ""
}

func parseGoMod(data []byte) []string {
	var libs []string
	inBlock := false
	for _, line := range strings.Split(string(data), "\n") {
		if i := strings.Index(line, "//"); i >= 0 {
			line = line[:i]
		}
		line = strings.TrimSpace(line)
		switch {
		case strings.HasPrefix(line, "require ("):
			inBlock = true
		case inBlock && line == ")":
			inBlock = false
		case inBlock:
			if f := strings.Fields(line); len(f) >= 1 {
				libs = append(libs, f[0])
			}
		case strings.HasPrefix(line, "require "):
			if f := strings.Fields(line); len(f) >= 2 {
				libs = append(libs, f[1])
			}
		}
	}
	return libs
}

func parsePackageJSON(data []byte) (string, []string) {
	var m struct {
		Name            string            `json:"name"`
		Dependencies    map[string]string `json:"dependencies"`
		DevDependencies map[string]string `json:"devDependencies"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", nil
	}
	var libs []string
	for k := range m.Dependencies {
		libs = append(libs, k)
	}
	for k := range m.DevDependencies {
		libs = append(libs, k)
	}
	sort.Strings(libs)
	return m.Name, libs
}

func parseComposer(data []byte) (string, []string) {
	var m struct {
		Name       string            `json:"name"`
		Require    map[string]string `json:"require"`
		RequireDev map[string]string `json:"require-dev"`
	}
	if err := json.Unmarshal(data, &m); err != nil {
		return "", nil
	}
	var libs []string
	for k := range m.Require {
		libs = append(libs, k)
	}
	for k := range m.RequireDev {
		libs = append(libs, k)
	}
	sort.Strings(libs)
	return m.Name, libs
}

var pyVersionSplit = regexp.MustCompile(`[=<>!~\[;\s]`)

func parseRequirements(data []byte) []string {
	var libs []string
	for _, line := range strings.Split(string(data), "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") || strings.HasPrefix(line, "-") {
			continue
		}
		if name := pyVersionSplit.Split(line, 2)[0]; name != "" {
			libs = append(libs, name)
		}
	}
	return libs
}

var (
	tomlName    = regexp.MustCompile(`(?m)^\s*name\s*=\s*["']([^"']+)["']`)
	tomlSection = regexp.MustCompile(`(?m)^\s*\[([^\]]+)\]\s*$`)
	quotedDep   = regexp.MustCompile(`["']([^"']+)["']`)
)

// parseTOMLSections extracts the top-level `name` and the keys of the named
// tables. Used for Cargo.toml (and any other simple key = value manifest).
func parseTOMLSections(data []byte, sections []string) (string, []string) {
	want := make(map[string]bool, len(sections))
	for _, s := range sections {
		want[s] = true
	}

	var name string
	if m := tomlName.FindSubmatch(data); m != nil {
		name = string(m[1])
	}

	var libs []string
	current := ""
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if m := tomlSection.FindStringSubmatch(trimmed); m != nil {
			current = m[1]
			continue
		}
		if !want[current] || trimmed == "" || strings.HasPrefix(trimmed, "#") {
			continue
		}
		if k, _, ok := strings.Cut(trimmed, "="); ok {
			libs = append(libs, strings.Trim(strings.TrimSpace(k), `"'`))
		}
	}
	return name, libs
}

// parsePyproject handles both PEP 621 (`dependencies = [...]`) and Poetry
// (`[tool.poetry.dependencies]`) layouts.
func parsePyproject(data []byte) (string, []string) {
	name := ""
	if m := tomlName.FindSubmatch(data); m != nil {
		name = string(m[1])
	}

	var libs []string
	_, poetry := parseTOMLSections(data, []string{"tool.poetry.dependencies", "tool.poetry.dev-dependencies"})
	for _, l := range poetry {
		if !strings.EqualFold(l, "python") {
			libs = append(libs, l)
		}
	}

	// PEP 621 arrays: dependencies = ["fastapi>=0.100", "httpx"]
	inArray := false
	for _, line := range strings.Split(string(data), "\n") {
		trimmed := strings.TrimSpace(line)
		if !inArray {
			if k, v, ok := strings.Cut(trimmed, "="); ok &&
				strings.Contains(strings.ToLower(strings.TrimSpace(k)), "dependencies") &&
				strings.Contains(v, "[") {
				inArray = true
				trimmed = v
			} else {
				continue
			}
		}
		for _, m := range quotedDep.FindAllStringSubmatch(trimmed, -1) {
			if dep := pyVersionSplit.Split(m[1], 2)[0]; dep != "" {
				libs = append(libs, dep)
			}
		}
		if strings.Contains(trimmed, "]") {
			inArray = false
		}
	}
	return name, libs
}

var pomArtifact = regexp.MustCompile(`<artifactId>([^<]+)</artifactId>`)

func parsePom(data []byte) []string {
	var libs []string
	for _, m := range pomArtifact.FindAllStringSubmatch(string(data), -1) {
		libs = append(libs, strings.TrimSpace(m[1]))
	}
	return libs
}

var gradleDep = regexp.MustCompile(`(?m)^\s*(?:implementation|api|compileOnly|runtimeOnly|testImplementation|testCompile)\s*[\(\s]*["']([^"']+)["']`)

func parseGradle(data []byte) []string {
	var libs []string
	for _, m := range gradleDep.FindAllStringSubmatch(string(data), -1) {
		parts := strings.Split(m[1], ":")
		if len(parts) >= 2 {
			libs = append(libs, parts[1])
		} else {
			libs = append(libs, parts[0])
		}
	}
	return libs
}

var gemDep = regexp.MustCompile(`(?m)^\s*gem\s+["']([^"']+)["']`)

func parseGemfile(data []byte) []string {
	var libs []string
	for _, m := range gemDep.FindAllStringSubmatch(string(data), -1) {
		libs = append(libs, m[1])
	}
	return libs
}
