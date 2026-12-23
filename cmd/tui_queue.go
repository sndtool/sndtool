package main

import (
	"fmt"
	"path/filepath"
	"strings"
	"time"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
)

// queueCursor is a separate cursor field for the queue view so it doesn't
// conflict with the file browser cursor.  We store it in tagsModel via a
// dedicated field added to the struct by Task 7; if that field doesn't exist
// yet we use the model's main cursor. We store it as queueCursor int in
// tagsModel — if the field is missing the compiler will catch it.

// updateQueue handles keyboard input when viewMode == viewQueue.
func (m tagsModel) updateQueue(msg tea.Msg) (tea.Model, tea.Cmd) {
	keyMsg, ok := msg.(tea.KeyMsg)
	if !ok {
		return m, nil
	}

	tracks := m.queue.Tracks()
	n := len(tracks)

	switch keyMsg.String() {
	case "q":
		m.saveAndCloseDB()
		m.stopPlayback()
		m.quitting = true
		return m, tea.Quit

	case "tab":
		m.cycleView(1)
		return m, nil

	case "shift+tab":
		m.cycleView(-1)
		return m, nil

	case "up", "k":
		if m.queueCursor > 0 {
			m.queueCursor--
			m = m.clampQueueScroll()
		}

	case "down", "j":
		if m.queueCursor < n-1 {
			m.queueCursor++
			m = m.clampQueueScroll()
		}

	case "pgdown", "ctrl+f":
		vis := m.visibleQueueRows()
		m.queueCursor += vis
		if m.queueCursor >= n {
			m.queueCursor = n - 1
		}
		if m.queueCursor < 0 {
			m.queueCursor = 0
		}
		m = m.clampQueueScroll()

	case "pgup", "ctrl+b":
		vis := m.visibleQueueRows()
		m.queueCursor -= vis
		if m.queueCursor < 0 {
			m.queueCursor = 0
		}
		m = m.clampQueueScroll()

	case " ":
		// Mark/unmark selected queue entry
		if n > 0 {
			if m.queueMarked == nil {
				m.queueMarked = make(map[int]bool)
			}
			if m.queueMarked[m.queueCursor] {
				delete(m.queueMarked, m.queueCursor)
			} else {
				m.queueMarked[m.queueCursor] = true
			}
			if m.queueCursor < n-1 {
				m.queueCursor++
				m = m.clampQueueScroll()
			}
		}

	case "d":
		// Remove marked tracks, or current track if none marked
		if n > 0 {
			toRemove := make(map[int]bool)
			if len(m.queueMarked) > 0 {
				toRemove = m.queueMarked
			} else {
				toRemove[m.queueCursor] = true
			}
			m.queue.Remove(toRemove)
			m.queueMarked = nil
			newLen := m.queue.Len()
			if m.queueCursor >= newLen && m.queueCursor > 0 {
				m.queueCursor = newLen - 1
			}
			m = m.clampQueueScroll()
			m.statusMsg = fmt.Sprintf("Removed %d track(s) from queue", len(toRemove))
		}

	case "enter", "l":
		// Show tag details for selected track
		if n > 0 {
			t := tracks[m.queueCursor]
			m.viewEntry = tagEntry{
				path:   t.Path,
				name:   filepath.Base(t.Path),
				artist: t.Artist,
				album:  t.Album,
				title:  t.Title,
				year:   t.Year,
			}
			m.mode = modeDetail
		}
		return m, nil

	case "F":
		// Open track directory in file view
		if n > 0 && tracks[m.queueCursor].Path != "" {
			return m.openInFileView(tracks[m.queueCursor].Path)
		}

	case "P":
		// Jump playback to selected track
		if n > 0 {
			m.queue.JumpTo(m.queueCursor)
			track := m.queue.Current()
			return m.startPlayback(track.Path)
		}

	case "a":
		if m.db == nil {
			m.statusMsg = "No library database"
			return m, nil
		}
		var paths []string
		for _, t := range tracks {
			paths = append(paths, t.Path)
		}
		if len(paths) == 0 {
			m.statusMsg = "Queue is empty"
			return m, nil
		}
		m = m.openPlaylistPicker(paths)
		return m, nil

	case "S":
		if m.playCmd != nil && m.mpvSocket != "" {
			sendMpvCommand(m.mpvSocket, "cycle", "pause")
			m.playPaused = !m.playPaused
		}

	case "shift+right":
		if m.playCmd != nil && m.mpvSocket != "" {
			sendMpvCommand(m.mpvSocket, "seek", 10.0)
		}

	case "shift+left":
		if m.playCmd != nil && m.mpvSocket != "" {
			sendMpvCommand(m.mpvSocket, "seek", -10.0)
		}

	case "shift+up":
		if m.queue.CurrentIndex() > 0 {
			m.queue.JumpTo(m.queue.CurrentIndex() - 1)
			track := m.queue.Current()
			return m.startPlayback(track.Path)
		}

	case "shift+down":
		if m.queue.CurrentIndex()+1 < m.queue.Len() {
			m.queue.JumpTo(m.queue.CurrentIndex() + 1)
			track := m.queue.Current()
			return m.startPlayback(track.Path)
		}

	case "+", "=":
		if m.playCmd != nil && m.mpvSocket != "" {
			sendMpvCommand(m.mpvSocket, "add", "volume", 5.0)
		}

	case "-":
		if m.playCmd != nil && m.mpvSocket != "" {
			sendMpvCommand(m.mpvSocket, "add", "volume", -5.0)
		}
	}

	return m, nil
}

// followIdleThreshold is how long the user must be idle before the queue
// cursor follows playback to a new track on its own. Within the window the
// user is presumed to be navigating, so the cursor stays where they put it.
const followIdleThreshold = 3 * time.Second

// shouldFollow reports whether the queue cursor should move to the playing
// track after msg. It follows when the user starts or resumes playback with
// a key, and when playback moves to a new track by itself (auto-advance,
// media keys) while the user has been idle.
func (m tagsModel) shouldFollow(msg tea.Msg, prevPlaying string, prevPaused bool) bool {
	if m.playingPath == "" {
		return false
	}
	started := m.playingPath != prevPlaying
	resumed := prevPaused && !m.playPaused
	if !started && !resumed {
		return false
	}
	if _, ok := msg.(tea.KeyMsg); ok {
		return true
	}
	return started && time.Since(m.lastKeypress) >= followIdleThreshold
}

// followPlaying moves the queue cursor to the playing track, centering it
// when it is off screen.
func (m tagsModel) followPlaying() tagsModel {
	idx := m.queue.CurrentIndex()
	tracks := m.queue.Tracks()
	if idx < 0 || idx >= len(tracks) || tracks[idx].Path != m.playingPath {
		return m
	}
	m.queueCursor = idx
	vis := m.visibleQueueRows()
	if idx < m.queueOffset || idx >= m.queueOffset+vis {
		m.queueOffset = idx - vis/2
		if maxOff := len(tracks) - vis; m.queueOffset > maxOff {
			m.queueOffset = maxOff
		}
		if m.queueOffset < 0 {
			m.queueOffset = 0
		}
	}
	return m
}

// clampQueueScroll adjusts queueOffset so queueCursor stays visible.
func (m tagsModel) clampQueueScroll() tagsModel {
	vis := m.visibleQueueRows()
	if m.queueCursor < m.queueOffset {
		m.queueOffset = m.queueCursor
	}
	if m.queueCursor >= m.queueOffset+vis {
		m.queueOffset = m.queueCursor - vis + 1
	}
	return m
}

// visibleQueueRows returns how many track rows fit in the queue view.
func (m tagsModel) visibleQueueRows() int {
	// Header(1) + help(1) + blank(1) + col heading(1) = 4 chrome
	// Footer: pagination(2) + status(1) = 3
	chrome := 6 + helpLines(queueHelp, m.width)
	if m.playingPath == "" && m.statusMsg == "" {
		chrome-- // no status line
	}
	rows := m.height - chrome
	if rows < 1 {
		rows = 1
	}
	return rows
}

// viewQueue renders the queue view.
func (m tagsModel) viewQueue() string {
	var b strings.Builder

	b.WriteString(m.renderTabBar() + "\n")
	b.WriteString(renderHelp(wrapHelp(queueHelp, m.width)) + "\n\n")

	tracks := m.queue.Tracks()
	n := len(tracks)

	if n == 0 {
		b.WriteString(dimStyle.Render("  Queue is empty. Press P on a track to start playing.") + "\n")
		if m.statusMsg != "" {
			b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Render("  "+m.statusMsg))
		}
		return b.String()
	}

	// Column widths: #(3) + gap(2) + artist + gap + album + gap + title
	const colGap = "  "
	fixedOverhead := 3 + 2 + 2 + 2 + 4 // num + gaps + cursor/mark overhead
	avail := m.width - fixedOverhead
	if avail < 40 {
		avail = 40
	}
	colArtist := avail * 25 / 100
	colAlbum := avail * 30 / 100
	colTitle := avail - colArtist - colAlbum

	headFmt := fmt.Sprintf("   %%3s%s%%-%ds%s%%-%ds%s%%s",
		colGap, colArtist, colGap, colAlbum, colGap)
	heading := fmt.Sprintf(headFmt, "#", "Artist", "Album", "Title")
	b.WriteString(headerStyle.Render(heading) + "\n")

	vis := m.visibleQueueRows()
	end := m.queueOffset + vis
	if end > n {
		end = n
	}

	currentIdx := m.queue.CurrentIndex()

	for i := m.queueOffset; i < end; i++ {
		t := tracks[i]

		isPlaying := m.playingPath != "" && t.Path == m.playingPath
		isCurrent := i == currentIdx && m.playingPath != ""

		// Cursor indicator
		cursor := "  "
		var style lipgloss.Style
		if isPlaying || isCurrent {
			if m.playBlink {
				cursor = "🔊"
			} else {
				cursor = "  "
			}
			if i == m.queueCursor {
				style = selectedStyle
			} else {
				style = playStyle
			}
		} else if i == m.queueCursor {
			cursor = "> "
			style = selectedStyle
		} else {
			style = lipgloss.NewStyle()
		}

		mark := " "
		if m.queueMarked != nil && m.queueMarked[i] {
			mark = "*"
		}

		artist := truncate(t.Artist, colArtist)
		album := truncate(t.Album, colAlbum)
		title := truncate(t.Title, colTitle)
		if title == "" {
			title = truncate(filepath.Base(t.Path), colTitle)
		}

		num := fmt.Sprintf("%3d", i+1)
		if style.GetBold() { // cursor or playing row: one color
			line := cursor + mark + num + colGap + padRight(artist, colArtist) + colGap +
				padRight(album, colAlbum) + colGap + title
			b.WriteString(style.Render(line) + "\n")
			continue
		}
		b.WriteString(cursor + mark +
			dimStyle.Render(num) + colGap +
			artistStyle.Render(padRight(artist, colArtist)) + colGap +
			albumStyle.Render(padRight(album, colAlbum)) + colGap +
			title + "\n")
	}

	if n > vis {
		b.WriteString(dimStyle.Render(fmt.Sprintf("\n  [%d/%d]", m.queueCursor+1, n)))
	}

	if m.playingPath != "" {
		b.WriteString("\n" + m.renderPlaybackStatus())
	} else if m.statusMsg != "" {
		b.WriteString("\n" + lipgloss.NewStyle().Foreground(lipgloss.Color("11")).Render("  "+m.statusMsg))
	}

	return b.String()
}
