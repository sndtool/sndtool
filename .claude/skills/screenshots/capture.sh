#!/bin/bash
# Capture README screenshots of the real sndtool TUI on Hyprland.
#
# Usage: capture.sh <sndtool-binary> <music-dir> <out-dir>
#
# Runs sndtool inside a detached tmux session (so keys can be scripted with
# send-keys), attaches a floating foot window to it with a Nerd Font (the tab
# ribbons need powerline glyphs), and grabs the window with grim. Writes
# library.png and queue.png to <out-dir>.
set -euo pipefail

BIN=$(realpath "${1:?usage: $0 <sndtool-binary> <music-dir> <out-dir>}")
MUSIC=$(realpath "${2:?music dir}")
OUT=$(realpath -m "${3:?out dir}")
SESSION=sndtool-shot
CLASS=sndtool-shot
SEL="class:^($CLASS)\$"
WIDTH=${WIDTH:-1240}
HEIGHT=${HEIGHT:-720}
FONT=${FONT:-JetBrainsMonoNerdFont:size=11}

mkdir -p "$OUT"

# A private tmux server keeps this away from the user's own tmux sessions.
CONF="$(dirname "$(realpath "$0")")/tmux.conf"
t() { tmux -L "$SESSION" -f "$CONF" "$@"; }

cleanup() {
	t send-keys -t "$SESSION" q 2>/dev/null || true
	sleep 0.5
	t kill-server 2>/dev/null || true
	pkill -f "app-id=$CLASS" 2>/dev/null || true
}
trap cleanup EXIT

screen() { t capture-pane -p -t "$SESSION"; }

# wait_for <text> [seconds]: poll the pane until it shows text.
wait_for() {
	local i
	for ((i = 0; i < ${2:-10} * 10; i++)); do
		# Match on a captured string: with pipefail, "screen | grep -q" can
		# fail on SIGPIPE even when the text is there.
		[[ $(screen) == *"$1"* ]] && return 0
		sleep 0.1
	done
	echo "timed out waiting for: $1" >&2
	screen >&2
	return 1
}

keys() { t send-keys -t "$SESSION" "$@"; sleep 0.2; }

# Hyprland's config is Lua, so dispatchers are hl.dsp.* expressions.
hypr() { hyprctl dispatch "$1" >/dev/null; }

geometry() {
	hyprctl clients -j | python3 -c '
import json, sys
for c in json.load(sys.stdin):
    if c["class"] == sys.argv[1]:
        print("%d,%d %dx%d" % (*c["at"], *c["size"]))
' "$CLASS"
}

# Start from a fresh database so the scan reflects the demo files.
rm -f "$MUSIC/sndtool.db"
t kill-server 2>/dev/null || true
t new-session -d -s "$SESSION" -c "$MUSIC" -x 140 -y 34 "$BIN"

# Create the library database and wait for the scan to finish. Answer the
# prompt before a terminal attaches: the terminal's startup replies would
# otherwise reach the prompt's line read ahead of the "y".
wait_for "Create library database"
keys y Enter
wait_for "Scan:" 30

setsid -f foot --app-id="$CLASS" -f "$FONT" tmux -L "$SESSION" -f "$CONF" attach -t "$SESSION" >/dev/null 2>&1
for _ in $(seq 50); do [ -n "$(geometry)" ] && break; sleep 0.1; done
hypr "hl.dsp.window.float({ action = 'enable', window = '$SEL' })"
hypr "hl.dsp.window.resize({ x = $WIDTH, y = $HEIGHT, relative = false, window = '$SEL' })"
hypr "hl.dsp.window.center({ window = '$SEL' })"
# grim captures a screen region, not a window, so the window must be the
# visible, topmost thing there: pin it to every workspace and raise it.
hypr "hl.dsp.window.pin({ action = 'enable', window = '$SEL' })"
sleep 1

# shoot <file> [text]: raise and focus the window, confirm it is active,
# optionally wait until the screen shows text, then capture right away.
shoot() {
	hypr "hl.dsp.focus({ window = '$SEL' })"
	hypr "hl.dsp.window.bring_to_top()" # acts on the focused window
	sleep 0.3
	local active
	active=$(hyprctl activewindow -j | python3 -c 'import json,sys; print(json.load(sys.stdin).get("class",""))')
	if [ "$active" != "$CLASS" ]; then
		echo "the $CLASS window is not focused (active: $active); not capturing" >&2
		return 1
	fi
	local geom
	geom=$(geometry)
	if [ -n "${2:-}" ]; then
		wait_for "$2"
	fi
	grim -g "$geom" "$1"
	echo "wrote $1"
}

# Library: track view, cursor partway down the list.
keys :
for _ in $(seq 12); do keys BSpace; done
keys track Enter
wait_for "track(s)"
for _ in $(seq 11); do keys j; done
sleep 0.5
shoot "$OUT/library.png"

# Queue: play from the cursor, switch to Queue, let the progress bar move.
keys P
keys Tab Tab
wait_for "vol:"
sleep 5
# The playing row's speaker icon blinks; capture while it is shown.
shoot "$OUT/queue.png" "🔊"
