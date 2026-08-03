package agent

import (
	"bytes"
	"strings"
	"testing"
	"time"
)

var streamFixture = strings.Join([]string{
	`{"type":"system","subtype":"init"}`,
	`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"TodoWrite","input":{"todos":[` +
		`{"content":"Install htop","status":"in_progress","activeForm":"Installing htop"},` +
		`{"content":"Verify install","status":"pending"}]}}]}}`,
	`{"type":"assistant","message":{"content":[{"type":"tool_use","name":"Bash","input":{"command":"brew install htop"}}]}}`,
	`{"type":"assistant","message":{"content":[{"type":"text","text":"htop installed."}]}}`,
	`not json — must be skipped`,
	`{"type":"result","subtype":"success","result":"done","is_error":false}`,
}, "\n") + "\n"

func newTestRenderer(verbose bool) (*claudeRenderer, *bytes.Buffer) {
	out := &bytes.Buffer{}
	return &claudeRenderer{
		out:     out,
		verbose: verbose,
		start:   time.Now(),
		stop:    make(chan struct{}),
	}, out
}

func TestConsumeClaudeStreamVerbose(t *testing.T) {
	r, out := newTestRenderer(true)
	final, err := consumeClaudeStream(strings.NewReader(streamFixture), r)
	r.finish()
	if err != nil {
		t.Fatalf("consume: %v", err)
	}
	if final != "done" {
		t.Errorf("final = %q, want %q", final, "done")
	}
	got := out.String()
	for _, want := range []string{
		"[>] Installing htop",
		"[ ] Verify install",
		"→ Bash: brew install htop",
		"htop installed.",
	} {
		if !strings.Contains(got, want) {
			t.Errorf("verbose output missing %q; got:\n%s", want, got)
		}
	}
}

func TestConsumeClaudeStreamQuietNonTTY(t *testing.T) {
	r, out := newTestRenderer(false)
	if _, err := consumeClaudeStream(strings.NewReader(streamFixture), r); err != nil {
		t.Fatalf("consume: %v", err)
	}
	r.finish()
	got := out.String()
	if want := "todos 0/2 · Installing htop"; !strings.Contains(got, want) {
		t.Errorf("quiet output missing %q; got:\n%s", want, got)
	}
	if strings.Contains(got, "htop installed.") {
		t.Errorf("quiet mode must not echo assistant text; got:\n%s", got)
	}
	if r.tools != 1 || r.activity != "Bash: brew install htop" {
		t.Errorf("tool tracking = (%d, %q)", r.tools, r.activity)
	}
}
