package server

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
)

// registerEnv captures the environment-supplied identity used by the
// agentkube manager registration path. Empty fields mean the pod was
// started outside the agentkube operator (e.g. local dev) — in that
// case the registration loop is a no-op.
type registerEnv struct {
	ManagerURL   string
	AuthToken    string
	Namespace    string
	Name         string
	Distribution string
	Endpoint     string
}

func loadRegisterEnv() registerEnv {
	return registerEnv{
		ManagerURL:   strings.TrimRight(os.Getenv("AGENTKUBE_MANAGER_URL"), "/"),
		AuthToken:    os.Getenv("CLAW_AUTH_TOKEN"),
		Namespace:    os.Getenv("CLAW_NAMESPACE"),
		Name:         os.Getenv("CLAW_NAME"),
		Distribution: os.Getenv("CLAW_DISTRIBUTION"),
		Endpoint:     os.Getenv("CLAW_ENDPOINT"),
	}
}

// enabled reports whether the env contains the minimum set of fields
// needed to call the manager. Anything less and the loop short-circuits.
func (e registerEnv) enabled() bool {
	return e.ManagerURL != "" && e.AuthToken != "" && e.Namespace != "" && e.Name != ""
}

// registerPayload is the JSON body the manager expects. Mirrors
// invokeapi.ClawRegisterRequest in the agentkube repo.
type registerPayload struct {
	Distribution string   `json:"distribution,omitempty"`
	Endpoint     string   `json:"endpoint,omitempty"`
	Version      string   `json:"version,omitempty"`
	Packages     []string `json:"packages,omitempty"`
}

// runRegistrationLoop posts an initial registration and then heartbeats
// every interval until ctx is cancelled. Failures are logged, never
// fatal — the server keeps running.
func runRegistrationLoop(ctx context.Context, env registerEnv, packagesDir string, interval time.Duration) {
	if !env.enabled() {
		log.Printf("claw registration disabled (missing AGENTKUBE_MANAGER_URL / CLAW_AUTH_TOKEN / CLAW_NAMESPACE / CLAW_NAME)")
		return
	}
	client := &http.Client{Timeout: 10 * time.Second}

	send := func() {
		body := registerPayload{
			Distribution: env.Distribution,
			Endpoint:     env.Endpoint,
			Packages:     listPackages(packagesDir),
		}
		if err := postRegistration(ctx, client, env, body); err != nil {
			log.Printf("claw registration failed: %v", err)
			return
		}
		log.Printf("claw registered with manager (namespace=%s name=%s endpoint=%s)",
			env.Namespace, env.Name, env.Endpoint)
	}

	send()

	if interval <= 0 {
		return
	}
	t := time.NewTicker(interval)
	defer t.Stop()
	for {
		select {
		case <-ctx.Done():
			return
		case <-t.C:
			send()
		}
	}
}

func postRegistration(ctx context.Context, client *http.Client, env registerEnv, body registerPayload) error {
	raw, err := json.Marshal(body)
	if err != nil {
		return err
	}
	url := fmt.Sprintf("%s/api/v1/namespaces/%s/claws/%s/register",
		env.ManagerURL, env.Namespace, env.Name)
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, url, bytes.NewReader(raw))
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+env.AuthToken)
	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Accept", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode >= 400 {
		msg, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("manager %s: %s", resp.Status, strings.TrimSpace(string(msg)))
	}
	return nil
}

// listPackages reports the bare *.md package filenames present in dir.
// The manager forwards this to exo as a coarse inventory; missing /
// unreadable dir is fine and just yields an empty list.
func listPackages(dir string) []string {
	if dir == "" {
		return nil
	}
	matches, err := filepath.Glob(filepath.Join(dir, "*.md"))
	if err != nil {
		return nil
	}
	out := make([]string, 0, len(matches))
	for _, m := range matches {
		out = append(out, strings.TrimSuffix(filepath.Base(m), ".md"))
	}
	return out
}
