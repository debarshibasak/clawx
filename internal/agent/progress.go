package agent

import (
	"bufio"
	"encoding/json"
	"fmt"
	"io"
	"os"
	"strings"
	"sync"
	"time"
)

// verboseStream controls whether the claude event stream is echoed as it
// arrives (assistant text, tool calls, todo snapshots) instead of the
// single-line progress spinner.
var verboseStream = os.Getenv("CLAWX_VERBOSE") == "1"

// SetVerbose enables streaming output for provider runs (clawx run --verbose).
func SetVerbose(v bool) {
	if v {
		verboseStream = true
	}
}

type todoItem struct {
	Content    string
	Status     string
	ActiveForm string
}

// claudeRenderer turns the claude CLI's stream-json events into terminal
// feedback: a live spinner line with todo progress by default, or the full
// streamed output in verbose mode.
type claudeRenderer struct {
	out     io.Writer // verbose/final text
	status  *os.File  // spinner line
	verbose bool
	tty     bool

	mu       sync.Mutex
	start    time.Time
	todos    []todoItem
	activity string
	tools    int

	stop chan struct{}
	wg   sync.WaitGroup
}

var spinnerFrames = []string{"⠋", "⠙", "⠹", "⠸", "⠼", "⠴", "⠦", "⠧", "⠇", "⠏"}

func newClaudeRenderer() *claudeRenderer {
	r := &claudeRenderer{
		out:     os.Stdout,
		status:  os.Stderr,
		verbose: verboseStream,
		start:   time.Now(),
		stop:    make(chan struct{}),
	}
	if fi, err := r.status.Stat(); err == nil {
		r.tty = fi.Mode()&os.ModeCharDevice != 0
	}
	if r.tty && !r.verbose {
		r.wg.Add(1)
		go r.spin()
	}
	return r
}

func (r *claudeRenderer) spin() {
	defer r.wg.Done()
	tick := time.NewTicker(120 * time.Millisecond)
	defer tick.Stop()
	frame := 0
	for {
		select {
		case <-r.stop:
			fmt.Fprint(r.status, "\r\x1b[K")
			return
		case <-tick.C:
			r.mu.Lock()
			line := r.statusLine(spinnerFrames[frame%len(spinnerFrames)])
			r.mu.Unlock()
			fmt.Fprintf(r.status, "\r\x1b[K%s", line)
			frame++
		}
	}
}

func (r *claudeRenderer) statusLine(frame string) string {
	parts := []string{fmt.Sprintf("%s claude · %ds", frame, int(time.Since(r.start).Seconds()))}
	if done, total := todoCounts(r.todos); total > 0 {
		parts = append(parts, fmt.Sprintf("todos %d/%d", done, total))
	}
	if r.tools > 0 {
		parts = append(parts, fmt.Sprintf("%d tool calls", r.tools))
	}
	if r.activity != "" {
		parts = append(parts, r.activity)
	}
	return clip(strings.Join(parts, " · "), 140)
}

func (r *claudeRenderer) handleEvent(ev map[string]any) {
	if ev["type"] != "assistant" {
		return
	}
	msg, _ := ev["message"].(map[string]any)
	content, _ := msg["content"].([]any)
	for _, c := range content {
		block, _ := c.(map[string]any)
		switch block["type"] {
		case "text":
			if text, _ := block["text"].(string); r.verbose && strings.TrimSpace(text) != "" {
				fmt.Fprintln(r.out, text)
			}
		case "tool_use":
			name, _ := block["name"].(string)
			input, _ := block["input"].(map[string]any)
			if name == "TodoWrite" {
				r.setTodos(parseTodos(input))
				continue
			}
			r.toolUse(name, toolDetail(input))
		}
	}
}

func (r *claudeRenderer) setTodos(todos []todoItem) {
	if todos == nil {
		return
	}
	r.mu.Lock()
	r.todos = todos
	r.mu.Unlock()
	if r.verbose {
		fmt.Fprint(r.out, renderTodoList(todos))
	} else if !r.tty {
		done, total := todoCounts(todos)
		fmt.Fprintf(r.out, "todos %d/%d%s\n", done, total, activeSuffix(todos))
	}
}

func (r *claudeRenderer) toolUse(name, detail string) {
	act := name
	if detail != "" {
		act = name + ": " + detail
	}
	r.mu.Lock()
	r.tools++
	r.activity = act
	r.mu.Unlock()
	if r.verbose {
		fmt.Fprintf(r.out, "→ %s\n", act)
	}
}

// finish stops the spinner and clears its line. Safe to call exactly once.
func (r *claudeRenderer) finish() {
	close(r.stop)
	r.wg.Wait()
}

// consumeClaudeStream reads stream-json lines from the claude CLI, feeds
// them to the renderer, and returns the final result text.
func consumeClaudeStream(rd io.Reader, r *claudeRenderer) (string, error) {
	sc := bufio.NewScanner(rd)
	sc.Buffer(make([]byte, 0, 64*1024), 16*1024*1024)
	final := ""
	for sc.Scan() {
		line := sc.Bytes()
		if len(line) == 0 {
			continue
		}
		var ev map[string]any
		if err := json.Unmarshal(line, &ev); err != nil {
			continue
		}
		if ev["type"] == "result" {
			if s, ok := ev["result"].(string); ok {
				final = s
			}
			continue
		}
		r.handleEvent(ev)
	}
	return final, sc.Err()
}

func parseTodos(input map[string]any) []todoItem {
	raw, _ := input["todos"].([]any)
	if raw == nil {
		return nil
	}
	todos := make([]todoItem, 0, len(raw))
	for _, t := range raw {
		m, _ := t.(map[string]any)
		if m == nil {
			continue
		}
		item := todoItem{}
		item.Content, _ = m["content"].(string)
		item.Status, _ = m["status"].(string)
		item.ActiveForm, _ = m["activeForm"].(string)
		todos = append(todos, item)
	}
	return todos
}

func renderTodoList(todos []todoItem) string {
	var b strings.Builder
	b.WriteString("── todos ──\n")
	for _, t := range todos {
		mark, label := "[ ]", t.Content
		switch t.Status {
		case "completed":
			mark = "[x]"
		case "in_progress":
			mark = "[>]"
			if t.ActiveForm != "" {
				label = t.ActiveForm
			}
		}
		fmt.Fprintf(&b, "  %s %s\n", mark, label)
	}
	return b.String()
}

func todoCounts(todos []todoItem) (done, total int) {
	for _, t := range todos {
		if t.Status == "completed" {
			done++
		}
	}
	return done, len(todos)
}

func activeSuffix(todos []todoItem) string {
	for _, t := range todos {
		if t.Status == "in_progress" {
			label := t.Content
			if t.ActiveForm != "" {
				label = t.ActiveForm
			}
			return " · " + clip(oneline(label), 60)
		}
	}
	return ""
}

// toolDetail extracts the most descriptive string from a tool's input.
func toolDetail(input map[string]any) string {
	for _, k := range []string{"command", "file_path", "path", "pattern", "url", "description", "prompt"} {
		if v, ok := input[k].(string); ok && v != "" {
			return clip(oneline(v), 60)
		}
	}
	return ""
}

func oneline(s string) string {
	return strings.Join(strings.Fields(s), " ")
}

func clip(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n-1]) + "…"
}
