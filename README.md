<picture>
  <source media="(prefers-color-scheme: dark)" srcset="sndtool-logo-dark.svg">
  <source media="(prefers-color-scheme: light)" srcset="sndtool-logo.svg">
  <img alt="sndtool" src="sndtool-logo.svg">
</picture>

A terminal-based audio swiss army knife — browse, tag, merge, and manipulate
audio files from the comfort of your terminal.

## 🔭 Vision

Most audio file management tools are either heavyweight GUI applications or
bare-bones CLI utilities with no interactivity. sndtool fills the gap: a
**fast**, keyboard-driven TUI (terminal UI) for everyday audio tasks, with CLI
subcommands for scripting and automation.

Think [lazygit](https://github.com/jesseduffield/lazygit) but for audio files.

> **Demo video** — click to watch on YouTube

[![sndtool demo](https://img.youtube.com/vi/dBeRCrXV70Y/maxresdefault.jpg)](https://youtu.be/dBeRCrXV70Y)

### Screenshots

Library view, listing tracks:

![Library view](docs/screenshots/library.png)

Play queue with a track playing:

![Queue view](docs/screenshots/queue.png)

## ✨ Features

### Available now

- **Merge MP3 files** — combine a directory of MP3s into a single file with
  proper VBR headers for accurate seeking and duration
- **Auto-tagging** — automatically set ID3 tags (artist, album, title, year)
  from structured filenames
- **Tag browser** — TUI for browsing ID3 tags across a directory of audio files
- **Tag editing** — edit ID3 tags inline from the TUI (single file or batch
  across a directory)
- **File operations** — mark, copy, cut/move, paste, rename, and delete files
  from the TUI
- **Audio playback** — play files directly from the TUI using
  [mpv](https://mpv.io/) with pause/resume, seeking, prev/next track, and volume
  control
- **Media keys** — on Linux, the keyboard's play/pause, next, and previous keys
  (and tools like `playerctl`) control sndtool, and the desktop shows the
  current track

### Planned

- **Format conversion** — transcode between MP3, FLAC, OGG, WAV, and other
  formats
- **Audio splitting** — split files by silence detection, chapter markers, or
  fixed intervals
- **Normalization** — loudness normalization (ReplayGain / EBU R128)
- **Waveform preview** — visualize audio waveforms in the terminal
- **File renaming** — rename files based on tag metadata (and vice versa)
- **Metadata cleanup** — strip or repair broken tags, embedded artwork
  management

## 📦 Installation

1. Download the latest release for your platform from
   [GitHub Releases](https://github.com/sndtool/sndtool/releases)
2. Place the binary in a directory on your `PATH`
3. Run `sndtool` from a terminal

### Linux / macOS

Place the binary in `/usr/local/bin` or `~/.local/bin`.

### Windows

**Note, the Windows version needs some work with MPV interaction**

1. Create a directory such as `C:\Tools`
2. Move `sndtool.exe` into that directory
3. Add the directory to your `PATH`:
   - Open **Settings → System → About → Advanced system settings**
   - Click **Environment Variables**
   - Under **User variables**, select `Path` and click **Edit**
   - Click **New** and add `C:\Tools`
   - Click **OK** to save
4. Open a new Command Prompt or PowerShell window and run `sndtool`

### Updating

sndtool can update itself to the latest release:

```
sndtool update
```

This downloads the latest binary from GitHub Releases and replaces the current
executable in place.

## 🚀 Usage

Open a terminal and run:

```
sndtool [directory]    Launch TUI (default: current directory)
sndtool <command> [options]

Commands:
  merge    Merge MP3 files in a directory into a single file
  update   Update sndtool to the latest version
  version  Display version information
```

### TUI

```
sndtool [directory]
```

The tab bar uses powerline glyphs, so use a [Nerd Font](https://www.nerdfonts.com/)
in your terminal for the rounded tab ribbons.

Opens a TUI (terminal UI) to browse and edit ID3 tags for all audio files in the
directory (defaults to current directory) as well a file management operations.

| Key              | Action                                              |
| ---------------- | --------------------------------------------------- |
| `j`/`k`, `↑`/`↓` | Navigate                                            |
| `enter`          | Open directory / view file tags                     |
| `l`, `→`         | Enter directory                                     |
| `h`, `backspace` | Parent directory                                    |
| `e`              | Edit name and tags (file: single, directory: batch) |
| `d`              | Delete with confirmation                            |
| `space`          | Mark/unmark for batch operations                    |
| `c`              | Copy current or marked items                        |
| `x`              | Cut (mark for move)                                 |
| `p`              | Paste (copy or move)                                |
| `m`              | Merge MP3s in directory                             |
| `r`              | Rename                                              |
| `/`              | Filter (filters list live)                          |
| `f`              | Find (recursive search from start dir)              |
| `b`              | Back to previous directory (before jump)            |
| `~`              | Home (return to start directory)                    |
| `Q`              | Quality check — find files with missing tags        |
| `P`              | Play file with mpv (shows progress bar)             |
| `S`              | Pause/resume playback                               |
| `Shift+←`/`→`    | Seek backward/forward 10 seconds                    |
| `Shift+↑`/`↓`    | Previous/next song                                  |
| `A`              | Append tracks to play queue                         |
| `tab`            | Next view (Library/Playlists/Queue/Files)           |
| `shift+tab`      | Previous view                                       |
| `+`/`-`          | Volume up/down                                      |
| `PgDn`/`Ctrl-f`  | Page down                                           |
| `PgUp`/`Ctrl-b`  | Page up                                             |
| `←`/`→`          | Horizontal scroll                                   |
| `esc`            | Clear filter (if active), otherwise quit            |
| `q`              | Quit                                                |

### Library Mode

Press `tab` to switch to Library view (requires `sndtool.db`). Use `:` to open
the query prompt and search your music library.

**Query syntax:** `[view] [terms...] [field terms...]`

- Views: `album`, `artist`, `track`, `year`, `genre`, `playlist`
- Fields: `artist`, `album`, `year`, `genre` (filter within a view)
- Examples: `album sermon`, `artist johnson`, `track artist smith year 2025`

| Key               | Action                                       |
| ----------------- | -------------------------------------------- |
| `:`               | Open query prompt                            |
| `enter`           | Drill into group / play track                |
| `h`/`backspace`   | Go back one drill level                      |
| `j`/`k`           | Navigate results                             |
| `space`           | Mark/unmark                                  |
| `P`               | Play track or drill into group               |
| `A`               | Append to queue                              |
| `a`               | Add to playlist                              |
| `d`               | Delete playlist / remove track from playlist |
| `tab`             | Accept completion (in query prompt)          |
| `tab`/`shift+tab` | Next/previous view                           |
| `esc`             | Clear query                                  |

### Play Queue

The play queue is an independent playback list that persists as you switch
between view modes. Use `P` to replace the queue with the current selection and
start playing, or `A` to append tracks without interrupting playback.
`Shift+↑`/`↓` skips to the previous/next track in the queue regardless of which
view you are in.

Switch to Queue view (`tab` from Playlists, or `shift+tab` from Files) to see the
full queue as a columnar track list with a playing indicator. From Queue view:

| Key     | Action                             |
| ------- | ---------------------------------- |
| `j`/`k` | Navigate                           |
| `space` | Mark/unmark                        |
| `d`     | Remove track(s) from queue         |
| `P`     | Jump to and play highlighted track |

The cursor follows the playing track. Starting or resuming playback (`S`, `P`,
`Shift+↑`/`↓`) jumps to it, and when the next track starts on its own the cursor
moves to it once you have been idle for a few seconds.

### Media Keys

On Linux, sndtool registers with the desktop as a media player (MPRIS), so the
keyboard's play/pause, next, previous, and stop keys control the play queue
even when the terminal is not focused. Desktop widgets and `playerctl` see the
current track, artist, album, and position:

```
playerctl -p sndtool play-pause
playerctl -p sndtool next
```

### Playlists

Playlists are stored in `sndtool.db` alongside track metadata. The Playlists
tab lists them all; `enter` opens one and `esc` returns to the list. The
Library tab keeps its own query, so switching tabs does not lose your place.
You can also list playlists from Library view with `:playlist`.

| Action                     | How                                                 |
| -------------------------- | --------------------------------------------------- |
| Add track to playlist      | `a` on a track in Library view                      |
| Remove track from playlist | `d` inside an open playlist                         |
| Delete a playlist          | `d` on a playlist in the playlist list              |
| Create a new playlist      | Choose "New playlist…" in the playlist picker (`a`) |

### Library Database and Background Scanner

When you open a directory that contains a `sndtool.db` file, or confirm creation
of one on first launch, sndtool opens the SQLite database and starts a
background scanner. The scanner walks the directory tree, reads ID3 tags from
every audio file, and stores the metadata in the database.

The database is created at `sndtool.db` inside the target directory. It contains
two kinds of data:

- **Tracks** — path, artist, album, title, year, genre, duration
- **Playlists** — named ordered lists of tracks

The scanner runs in the background and updates the library as files are added,
changed, or removed. You can use Library view (`v`) immediately; results refine
as scanning completes.

### Merge

```
sndtool merge <directory>
```

Merges all MP3 files in `<directory>` (sorted alphabetically) into a single
output file. The output filename is derived from the directory name. ID3 tags
are set automatically if the directory name matches the pattern
`YYYY-MM-DD_author_title`. Renaming the directory before the merge operation is
recommended.

## 🔨 Building

```
go build -o sndtool .
```

## 🛠️ Tech

- [Go](https://go.dev)
- [Bubble Tea](https://github.com/charmbracelet/bubbletea) — TUI framework
- [Lip Gloss](https://github.com/charmbracelet/lipgloss) — terminal styling
- [id3v2](https://github.com/bogem/id3v2) — ID3 tag reading/writing
- [mp3lib](https://github.com/dmulholl/mp3lib) — MP3 frame-level processing
- [modernc.org/sqlite](https://pkg.go.dev/modernc.org/sqlite) — SQLite (pure Go,
  no cgo)
- [mpv](https://mpv.io/) — audio playback (optional, required for `P` play)
- [godbus](https://github.com/godbus/dbus) — D-Bus, for media key support
  (MPRIS) on Linux

## Other projects

- [cliamp](https://github.com/bjarneo/cliamp)

## 💬 Contributing

Contributions and ideas are welcome! Open an
[Issue](https://github.com/sndtool/sndtool/issues) or
[Pull Request](https://github.com/sndtool/sndtool/pulls). If you use sndtool,
let us know in the
[Discussions](https://github.com/sndtool/sndtool/discussions)!
