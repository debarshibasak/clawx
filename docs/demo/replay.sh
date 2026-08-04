# Replay script for the README demo GIF. Sourced by docs/demo/demo.tape (VHS).
#
# Every line of output below was captured from a real clawx session:
# `clawx run go-modernize` executed against a small legacy Go repo with the
# claude provider (69.6s wall clock, 8 tool calls). The replay exists only to
# compress that session into a ~35s GIF; the agent summary is excerpted and
# the spinner timeline is condensed, but no output is invented.
#
# Regenerate with:  cd docs/demo && vhs demo.tape

PS1='\[\e[1;36m\]~/legacy-api\[\e[0m\] $ '

_type_pause() { sleep "${1:-0.4}"; }

clawx() {
  case "$1" in
    search)  _demo_search ;;
    info)    _demo_info ;;
    run)     _demo_run ;;
    history) _demo_history ;;
  esac
}

_demo_search() {
  cat <<'EOF'
NAME          VERSION  DESCRIPTION                                       REGISTRY
----          -------  -----------                                       --------
go-modernize  1.0.0    Audit an aging Go repository — toolchain, dep...  clawx-registry

1 package(s) matched. Run one with: clawx run <name>
EOF
}

_demo_info() {
  cat <<'EOF'

  Name:        go-modernize
  Version:     1.0.0
  Author:      debarshibasak
  Description: Audit an aging Go repository — toolchain, deprecated APIs, outdated
               deps, lint findings — and optionally apply the safe fixes
  SHA256:      1288a61b266af1ee11a67d042b52655b772c7a46011450b1717ce75bacd4aa13
  Tools:       bash

  Parameters:
    - apply (bool, optional) [default: false]
        Apply the safe, behavior-preserving fixes (default is report-only)
    - go_version (string, optional)
        Target Go version (defaults to the newest stable available)
EOF
  printf '\nSummarize what this package would do using claude? [Y/n]: '
  read -r _
  echo "Asking claude to summarize this package (no tools granted)..."
  sleep 1.4
  cat <<'EOF'

**Purpose:** Audits a Go repository for outdated toolchain settings, deprecated
APIs, and idiom drift, produces a findings report, and — only when explicitly
asked via an `apply` parameter — performs safe mechanical fixes.

### Files / state it may change
- **Always:** creates/overwrites `MODERNIZE.md` at the repo root
- **Only if `apply=true` and the baseline was green:** mechanical rewrites
  (`ioutil` → `os`, `interface{}` → `any`, `%v` → `%w`), re-verified by
  build + tests, reverted on failure
- **Never:** commits, bumps major versions, changes exported APIs
  ...
EOF
}

_demo_run() {
  echo 'Searching for package "go-modernize"...'
  sleep 0.35
  echo 'Fetching go-modernize.md from registry...'
  sleep 0.5
  cat <<'EOF'

────────────────────────────────────────────────────
  CLAWX INSTALL APPROVAL
────────────────────────────────────────────────────

  Package:     go-modernize
  Version:     1.0.0
  Author:      debarshibasak <debarshi@adaptive.live>
  Source:      clawx-registry/packages/go-modernize.md

  SHA256 Verification:
    [OK] 1288a61b266af1ee...

  Parameters:
    [*] apply                = false
    [~~] go_version           = (not set)

  Allowed Tools:
    [*] bash

  This package will run under the claude CLI using the tools listed above.
  Review them and approve when you're comfortable — you're in control of what runs.

EOF
  printf 'Proceed with installation? [Y/n]: '
  read -r _
  printf '\nRunning go-modernize with claude...\n\n'
  _demo_spinner
  cat <<'EOF'

────────────────────────────────────────
Package: go-modernize 1.0.0
Duration: 69.6s
Exit code: 0
EOF
}

# Condensed timeline of the real run: elapsed seconds, tool-call count, and
# current tool exactly as the live spinner showed them.
_demo_spinner() {
  local frames='⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏'
  local -a f=($frames)
  local -a steps=(
    "2s · 1 tool calls · Bash: ls go.mod && git status --porcelain"
    "7s · 2 tool calls · Bash: go build ./... && go test ./..."
    "15s · 3 tool calls · Bash: find . -name '*.go' | head -50"
    "22s · 4 tool calls · Read: main.go"
    "27s · 5 tool calls · Read: store.go"
    "31s · 6 tool calls · Read: store_test.go"
    "42s · 7 tool calls · Bash: go vet ./... && gofmt -l ."
    "58s · 8 tool calls · Write: MODERNIZE.md"
    "69s · 8 tool calls · Write: MODERNIZE.md"
  )
  local i=0 s
  for s in "${steps[@]}"; do
    local end=$((i + 9))
    while [ $i -lt $end ]; do
      printf '\r\033[K%s claude · %s' "${f[$((i % 10))]}" "$s"
      sleep 0.09
      i=$((i + 1))
    done
  done
  printf '\r\033[K'
}

_demo_history() {
  cat <<'EOF'
TIMESTAMP            PACKAGE         VERSION  EXIT  DURATION  INSTALL ID
---------            -------         -------  ----  --------  ----------
2026-08-04 11:25:02  go-modernize    1.0.0    0     69.6s     -
2026-08-03 23:55:43  install-docker  1.0.0    0     18.0s     -
2026-08-03 17:04:27  install-htop    1.0.0    0     9.8s      -
EOF
}
