#!/bin/sh
# Install the latest clawx release from GitHub.
#
#   curl -fsSL https://raw.githubusercontent.com/debarshibasak/clawx/master/install.sh | sh
#
# Environment overrides:
#   CLAWX_VERSION      release tag to install (default: latest release)
#   CLAWX_INSTALL_DIR  destination directory (default: /usr/local/bin, falling
#                      back to ~/.local/bin when /usr/local/bin is not writable)
#   NO_COLOR           disable colour, spinner and progress bar (also implied
#                      when stdout is not a terminal)
set -eu

REPO="debarshibasak/clawx"
BINARY="clawx"
STEPS=5
step=0
step_msg=""
tmp=""

# ---------------------------------------------------------------- presentation

if [ -t 1 ] && [ -z "${NO_COLOR:-}" ] && [ "${TERM:-dumb}" != "dumb" ]; then
	FANCY=1
else
	FANCY=0
fi

C_RESET='' C_DIM='' C_BOLD='' C_CYAN='' C_GREEN='' C_RED='' C_YELLOW=''
if [ "$FANCY" -eq 1 ]; then
	C_RESET=$(printf '\033[0m')
	C_DIM=$(printf '\033[2m')
	C_BOLD=$(printf '\033[1m')
	C_CYAN=$(printf '\033[36m')
	C_GREEN=$(printf '\033[32m')
	C_RED=$(printf '\033[31m')
	C_YELLOW=$(printf '\033[33m')
fi

UNICODE=0
if [ "$FANCY" -eq 1 ]; then
	case "${LC_ALL:-${LC_CTYPE:-${LANG:-}}}" in
	*UTF-8* | *UTF8* | *utf-8* | *utf8*) UNICODE=1 ;;
	esac
fi

if [ "$UNICODE" -eq 1 ]; then
	G_OK='✔' G_FAIL='✖' G_WARN='▲' G_STEP='▸' G_SEP='·' G_FILL='█' G_EMPTY='░'
	SPINNER='⠋ ⠙ ⠹ ⠸ ⠼ ⠴ ⠦ ⠧ ⠇ ⠏'
else
	G_OK='+' G_FAIL='x' G_WARN='!' G_STEP='>' G_SEP='-' G_FILL='#' G_EMPTY='.'
	SPINNER='| / - \'
fi

# Sub-second sleep is not in POSIX; fall back to a 1s tick if it is rejected.
TICK=1
if [ "$FANCY" -eq 1 ] && sleep 0.1 2>/dev/null; then
	TICK=0.1
fi

# The animated line is repainted in place, so it must never wrap.
COLS=80
if [ "$FANCY" -eq 1 ]; then
	COLS=$(tput cols 2>/dev/null || printf '80')
	case "$COLS" in
	'' | *[!0-9]*) COLS=80 ;;
	esac
fi
BAR_WIDTH=22
[ "$COLS" -lt 76 ] && BAR_WIDTH=12
[ "$COLS" -lt 56 ] && BAR_WIDTH=0

cleanup() {
	# Preserve the real exit status: a trap that returns 0 would mask an abort.
	cleanup_status=$?
	[ "$FANCY" -eq 1 ] && printf '\033[?25h'
	[ -n "$tmp" ] && rm -rf "$tmp"
	exit "$cleanup_status"
}
trap cleanup EXIT
trap 'exit 130' INT
trap 'exit 143' TERM

fail() {
	[ "$FANCY" -eq 1 ] && printf '\r\033[2K'
	printf '%s%s%s %s\n' "$C_RED" "$G_FAIL" "$C_RESET" "error: $*" >&2
	exit 1
}

# curl writes to stderr, which would land in the middle of the animated line, so
# it is captured and replayed as part of the failure message instead.
err_hint() {
	[ -n "$tmp" ] && [ -s "$tmp/curl.err" ] || return 0
	printf ' (%s)' "$(tr -d '\r' <"$tmp/curl.err" | tail -n 1)"
}

banner() {
	if [ "$FANCY" -eq 0 ]; then
		printf 'clawx installer\n'
		return 0
	fi
	printf '\n%s%s' "$C_CYAN" "$C_BOLD"
	if [ "$UNICODE" -eq 1 ]; then
		printf '   ██████╗██╗      █████╗ ██╗    ██╗██╗  ██╗\n'
		printf '  ██╔════╝██║     ██╔══██╗██║    ██║╚██╗██╔╝\n'
		printf '  ██║     ██║     ███████║██║ █╗ ██║ ╚███╔╝ \n'
		printf '  ██║     ██║     ██╔══██║██║███╗██║ ██╔██╗ \n'
		printf '  ╚██████╗███████╗██║  ██║╚███╔███╔╝██╔╝ ██╗\n'
		printf '   ╚═════╝╚══════╝╚═╝  ╚═╝ ╚══╝╚══╝ ╚═╝  ╚═╝\n'
	else
		printf '  clawx\n'
	fi
	printf '%s%s    agent-driven package manager%s\n\n' "$C_RESET" "$C_DIM" "$C_RESET"
}

# render <glyph> [detail] — repaint the current step line in place. The message
# is padded to a fixed width so the detail column does not jitter between steps.
render() {
	[ "$FANCY" -eq 1 ] || return 0
	printf '\r\033[2K  %s[%d/%d]%s %s %-20s%s' \
		"$C_DIM" "$step" "$STEPS" "$C_RESET" "$1" "$step_msg" \
		"${2:+ $C_DIM$2$C_RESET}"
}

start_step() {
	step=$((step + 1))
	step_msg=$1
	render "$C_CYAN$G_STEP$C_RESET" ""
}

end_step() {
	if [ "$FANCY" -eq 1 ]; then
		render "$C_GREEN$G_OK$C_RESET" "${1:-}"
		printf '\n'
	else
		printf '[%d/%d] %s%s\n' "$step" "$STEPS" "$step_msg" "${1:+ (${1})}"
	fi
}

# human <bytes>
human() {
	if [ "$1" -ge 1048576 ]; then
		printf '%d.%dM' "$(($1 / 1048576))" "$((($1 % 1048576) * 10 / 1048576))"
	elif [ "$1" -ge 1024 ]; then
		printf '%dK' "$(($1 / 1024))"
	else
		printf '%dB' "$1"
	fi
}

# bar <bytes-so-far> <total-bytes>
bar() {
	bar_now=$1
	bar_total=$2
	case "$bar_total" in
	'' | *[!0-9]*) bar_total=0 ;;
	esac
	if [ "$bar_total" -le 0 ]; then
		human "$bar_now"
		return 0
	fi
	bar_pct=$((bar_now * 100 / bar_total))
	[ "$bar_pct" -gt 100 ] && bar_pct=100
	bar_filled=$((bar_pct * BAR_WIDTH / 100))
	bar_str=''
	bar_i=0
	while [ "$bar_i" -lt "$bar_filled" ]; do
		bar_str="$bar_str$G_FILL"
		bar_i=$((bar_i + 1))
	done
	while [ "$bar_i" -lt "$BAR_WIDTH" ]; do
		bar_str="$bar_str$G_EMPTY"
		bar_i=$((bar_i + 1))
	done
	printf '%s%3d%%  %s/%s' "${bar_str:+$bar_str }" "$bar_pct" "$(human "$bar_now")" "$(human "$bar_total")"
}

cursor() { # on | off
	[ "$FANCY" -eq 1 ] || return 0
	case "$1" in
	off) printf '\033[?25l' ;;
	on) printf '\033[?25h' ;;
	esac
}

# spin <detail> <command...> — run a command, animating the step line until it exits.
spin() {
	spin_detail=$1
	shift
	if [ "$FANCY" -eq 0 ]; then
		"$@"
		return $?
	fi
	cursor off
	"$@" &
	spin_pid=$!
	while kill -0 "$spin_pid" 2>/dev/null; do
		for spin_frame in $SPINNER; do
			kill -0 "$spin_pid" 2>/dev/null || break
			render "$C_CYAN$spin_frame$C_RESET" "$spin_detail"
			sleep "$TICK"
		done
	done
	spin_status=0
	wait "$spin_pid" || spin_status=$?
	cursor on
	return "$spin_status"
}

# download <url> <dest> — fetch a file, animating a real progress bar while it lands.
download() {
	dl_url=$1
	dl_dest=$2
	if [ "$FANCY" -eq 0 ]; then
		curl -fsSL -o "$dl_dest" "$dl_url" 2>"$tmp/curl.err"
		return $?
	fi
	dl_total=$(curl -fsSLI "$dl_url" 2>/dev/null |
		awk 'tolower($1) ~ /^content-length:/ { v = $2 } END { gsub(/\r/, "", v); print v }' ||
		printf '')
	cursor off
	curl -fsSL -o "$dl_dest" "$dl_url" 2>"$tmp/curl.err" &
	dl_pid=$!
	while kill -0 "$dl_pid" 2>/dev/null; do
		for dl_frame in $SPINNER; do
			kill -0 "$dl_pid" 2>/dev/null || break
			dl_now=0
			[ -f "$dl_dest" ] && dl_now=$(wc -c <"$dl_dest" | tr -d ' ')
			render "$C_CYAN$dl_frame$C_RESET" "$(bar "$dl_now" "$dl_total")"
			sleep "$TICK"
		done
	done
	dl_status=0
	wait "$dl_pid" || dl_status=$?
	cursor on
	return "$dl_status"
}

# ----------------------------------------------------------------------- flow

banner

# 1 — platform
start_step "Detecting platform"
os=$(uname -s)
case "$os" in
Darwin) os=darwin ;;
Linux) os=linux ;;
*) fail "unsupported OS '$os' — download an archive manually from https://github.com/$REPO/releases" ;;
esac

arch=$(uname -m)
case "$arch" in
x86_64) arch=amd64 ;;
arm64 | aarch64) arch=arm64 ;;
*) fail "unsupported architecture '$arch'" ;;
esac
end_step "$os/$arch"

tmp=$(mktemp -d)

# 2 — release tag
start_step "Resolving release"
version=${CLAWX_VERSION:-}
if [ -n "$version" ]; then
	end_step "$version (pinned)"
else
	fetch_latest() {
		curl -fsSL -o "$tmp/latest.json" \
			"https://api.github.com/repos/$REPO/releases/latest" 2>"$tmp/curl.err"
	}
	spin "querying the GitHub API" fetch_latest ||
		fail "could not resolve the latest release from the GitHub API$(err_hint)"
	version=$(sed -n 's/.*"tag_name"[[:space:]]*:[[:space:]]*"\([^"]*\)".*/\1/p' "$tmp/latest.json" | head -n 1)
	[ -n "$version" ] || fail "could not resolve the latest release tag from the GitHub API"
	end_step "$version"
fi

archive="${BINARY}_${version}_${os}_${arch}.tar.gz"
base="https://github.com/$REPO/releases/download/$version"

# 3 — archive
start_step "Downloading release"
download "$base/$archive" "$tmp/$archive" ||
	fail "could not download $archive$(err_hint) - does $version ship a $os/$arch archive?"
end_step "$archive $G_SEP $(human "$(wc -c <"$tmp/$archive" | tr -d ' ')")"

# 4 — checksum
start_step "Verifying checksum"
verify() {
	curl -fsSL -o "$tmp/checksums.txt" "$base/checksums.txt" 2>"$tmp/curl.err" || return 1
	grep " $archive\$" "$tmp/checksums.txt" >"$tmp/checksum.txt" || return 2
	if command -v sha256sum >/dev/null 2>&1; then
		(cd "$tmp" && sha256sum -c checksum.txt >/dev/null) || return 3
	else
		(cd "$tmp" && shasum -a 256 -c checksum.txt >/dev/null) || return 3
	fi
}
status=0
spin "sha256" verify || status=$?
case "$status" in
0) ;;
1) fail "could not download checksums.txt for $version$(err_hint)" ;;
2) fail "$archive not found in checksums.txt" ;;
*) fail "SHA256 verification failed for $archive — do not run this binary" ;;
esac
sha=$(cut -d' ' -f1 "$tmp/checksum.txt" | cut -c1-12)
end_step "sha256:${sha}"

# 5 — install
start_step "Installing"
tar -xzf "$tmp/$archive" -C "$tmp" || fail "could not extract $archive"

dest=${CLAWX_INSTALL_DIR:-}
sudo=""
if [ -z "$dest" ]; then
	if [ -w /usr/local/bin ]; then
		dest=/usr/local/bin
	elif command -v sudo >/dev/null 2>&1 && [ -t 0 ]; then
		dest=/usr/local/bin
		sudo=sudo
	else
		dest="$HOME/.local/bin"
	fi
fi
[ "$FANCY" -eq 1 ] && [ -n "$sudo" ] && printf '\n'
mkdir -p "$dest" 2>/dev/null || $sudo mkdir -p "$dest"
$sudo install -m 0755 "$tmp/$BINARY" "$dest/$BINARY" || fail "could not install to $dest"
end_step "$dest/$BINARY"

# --------------------------------------------------------------------- summary

if [ "$FANCY" -eq 0 ]; then
	printf 'installed %s %s to %s/%s\n' "$BINARY" "$version" "$dest" "$BINARY"
else
	printf '\n  %s%s%s  %s%s %s%s  %s%s  %s%s\n\n' \
		"$C_GREEN" "$G_OK" "$C_RESET" \
		"$C_BOLD" "$BINARY" "$version" "$C_RESET" \
		"$C_DIM$G_SEP" "$C_RESET" \
		"$C_DIM$dest/$BINARY" "$C_RESET"
	printf '  %sGet started%s\n' "$C_DIM" "$C_RESET"
	printf '    %sclawx list%s                browse the catalog\n' "$C_CYAN" "$C_RESET"
	printf '    %sclawx search docker%s       find a package\n' "$C_CYAN" "$C_RESET"
	printf '    %sclawx run go-modernize%s    fetch %s verify %s approve %s execute\n' \
		"$C_CYAN" "$C_RESET" "$G_SEP" "$G_SEP" "$G_SEP"
	printf '    %sclawx help%s                the full guide\n\n' "$C_CYAN" "$C_RESET"
fi

case ":$PATH:" in
*":$dest:"*) ;;
*)
	printf '%s%s%s %s is not on your PATH. Add it with:\n' "$C_YELLOW" "$G_WARN" "$C_RESET" "$dest" >&2
	printf '    export PATH="%s:$PATH"\n' "$dest" >&2
	;;
esac
