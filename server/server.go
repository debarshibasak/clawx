package server

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/adaptive-scale/clawx/internal/pkg"
	"gopkg.in/yaml.v3"
)

// Server holds configuration for the local registry HTTP server.
type Server struct {
	Dir  string
	Port int
}

// New returns a configured Server.
func New(dir string, port int) *Server {
	return &Server{Dir: dir, Port: port}
}

// Start begins serving; blocks until error.
func (s *Server) Start() error {
	mux := http.NewServeMux()
	mux.HandleFunc("/index.yaml", s.handleIndex)
	mux.HandleFunc("/index.json", s.handleIndexJSON)
	mux.HandleFunc("/packages/", s.handlePackageFile)
	mux.HandleFunc("/health", s.handleHealth)

	// Best-effort registration with the agentkube manager. When the env
	// fingerprint isn't present (local dev) the loop exits immediately.
	go runRegistrationLoop(context.Background(), loadRegisterEnv(), s.Dir, 30*time.Second)

	addr := fmt.Sprintf(":%d", s.Port)
	log.Printf("clawx server listening on %s, serving packages from %s", addr, s.Dir)
	return http.ListenAndServe(addr, mux)
}

// buildIndex scans the packages directory for *.md files and builds a RegistryIndex.
func (s *Server) buildIndex(baseURL string) (*pkg.RegistryIndex, error) {
	entries, err := filepath.Glob(filepath.Join(s.Dir, "*.md"))
	if err != nil {
		return nil, err
	}

	index := &pkg.RegistryIndex{}
	for _, path := range entries {
		raw, err := os.ReadFile(path)
		if err != nil {
			log.Printf("warning: skipping %s: %v", path, err)
			continue
		}

		p, err := pkg.Parse(raw)
		if err != nil {
			log.Printf("warning: skipping %s: %v", path, err)
			continue
		}

		sha := pkg.Sum(raw)
		filename := filepath.Base(path)
		entry := pkg.RegistryEntry{
			Name:        p.Meta.Name,
			Description: p.Meta.Description,
			Version:     p.Meta.Version,
			PackageURL:  fmt.Sprintf("%s/packages/%s", strings.TrimRight(baseURL, "/"), filename),
			SHA256:      sha,
			DependsOn:   p.Meta.DependsOn,
		}
		index.Packages = append(index.Packages, entry)
	}
	return index, nil
}

func (s *Server) baseURL(r *http.Request) string {
	scheme := "http"
	if r.TLS != nil {
		scheme = "https"
	}
	return fmt.Sprintf("%s://%s", scheme, r.Host)
}

func (s *Server) handleIndex(w http.ResponseWriter, r *http.Request) {
	index, err := s.buildIndex(s.baseURL(r))
	if err != nil {
		http.Error(w, "failed to build index: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := yaml.Marshal(index)
	if err != nil {
		http.Error(w, "failed to marshal index", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/x-yaml")
	w.Write(data)
}

func (s *Server) handleIndexJSON(w http.ResponseWriter, r *http.Request) {
	index, err := s.buildIndex(s.baseURL(r))
	if err != nil {
		http.Error(w, "failed to build index: "+err.Error(), http.StatusInternalServerError)
		return
	}
	data, err := json.MarshalIndent(index, "", "  ")
	if err != nil {
		http.Error(w, "failed to marshal index", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	w.Write(data)
}

func (s *Server) handlePackageFile(w http.ResponseWriter, r *http.Request) {
	// Extract filename from /packages/<filename>
	filename := strings.TrimPrefix(r.URL.Path, "/packages/")
	if filename == "" || strings.Contains(filename, "..") || strings.Contains(filename, "/") {
		http.Error(w, "invalid package path", http.StatusBadRequest)
		return
	}

	// Only serve .md files
	if !strings.HasSuffix(filename, ".md") {
		http.Error(w, "not found", http.StatusNotFound)
		return
	}

	path := filepath.Join(s.Dir, filename)
	data, err := os.ReadFile(path)
	if os.IsNotExist(err) {
		http.Error(w, "package not found", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "failed to read package", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	w.Write(data)
}

func (s *Server) handleHealth(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	fmt.Fprintf(w, `{"status":"ok","packages_dir":"%s"}`, s.Dir)
}
