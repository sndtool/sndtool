---
name: screenshots
description: Capture README screenshots of the real sndtool TUI (Library and Queue views) in a floating foot window on Hyprland, using a generated demo music library. Use when asked to take, update, or refresh screenshots after UI changes.
---

# Capturing sndtool screenshots

Screenshots come from the real app in a real terminal, not an ANSI-to-HTML
render, so they show the user's terminal colors and the Nerd Font tab ribbons.

## Steps

1. Build the binary: `go build -o sndtool ./cmd`
2. Build the demo library once (silent MP3s tagged with public-domain classical
   works; existing files are kept):

   ```
   .claude/skills/screenshots/make-demo-library.sh "$SCRATCH/demo/Music"
   ```

3. Capture. A floating window opens briefly, pinned to every workspace, and
   takes focus while each shot is taken:

   ```
   .claude/skills/screenshots/capture.sh ./sndtool "$SCRATCH/demo/Music" "$SCRATCH/shots"
   ```

   Use the session scratchpad for `$SCRATCH`. `WIDTH`, `HEIGHT` (window
   pixels, default 1240x720) and `FONT` (default `JetBrainsMonoNerdFont:size=11`)
   can be set in the environment.

4. Look at each PNG with the Read tool before using it. Check that the tab
   ribbons render, the playing row shows the speaker icon, and nothing is cut
   off. `grim` captures a screen region, so a shot that shows anything other
   than sndtool is part of the user's desktop: delete it right away and do not
   use or describe it.
5. Copy the PNGs to `docs/screenshots/` (referenced from the README
   Screenshots section) and add a CHANGELOG entry under `## Unreleased`.

## To capture a different view

Edit the key sequence in `capture.sh`. Drive the app with `keys` (tmux
send-keys) and wait for screen text with `wait_for` rather than fixed sleeps.
`screen` prints the current pane as text, which is the quickest way to check
state before calling `grim`.

## Requirements and notes

Each of these caused a failed or wrong capture before the script handled it:

- tmux runs on a private socket (`tmux -L sndtool-shot`) with the skill's own
  `tmux.conf`, so the user's tmux sessions are never touched and their config
  (mouse mode, which can leave a copy-mode selection in the shot) does not
  apply. Never run a bare `tmux kill-server`.
- The "Create library database? (y/n)" prompt is answered before the terminal
  attaches; foot's startup replies would otherwise be read as the answer.
- The window is pinned, focused, raised, and confirmed as the active window
  before each `grim`; otherwise the region can show another workspace or
  monitor.
- Screen-text checks capture to a string first. With `pipefail`,
  `screen | grep -q` can fail on SIGPIPE even when the text is present.
- The playing row's speaker icon blinks, so the Queue shot waits for it after
  focusing and captures immediately.

Other requirements:

- Hyprland with `hyprctl`, `foot`, `grim`, `tmux`, `ffmpeg`, `mpv`, and a Nerd
  Font (JetBrainsMono Nerd Font is installed).
- Hyprland here is configured in Lua: dispatchers are `hl.dsp.*` expressions,
  e.g. `hyprctl dispatch "hl.dsp.window.float({ action = 'enable', window = 'class:^(x)$' })"`.
  The old `hyprctl dispatch setfloating ...` form is rejected.
  `hyprctl dispatch exec` does not launch apps; start them with `setsid -f`.
- `sndtool` takes no directory argument (it treats it as a subcommand); start
  it from inside the music directory.
- The library loads before the first scan finishes, so `capture.sh` reruns
  the query after the scan. The album view shows `0:00` durations because the
  scanner does not record durations yet, so the Library shot uses the track
  view.
- The demo audio is silent, so playback during capture makes no sound.
