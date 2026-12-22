package main

import tea "github.com/charmbracelet/bubbletea"

// mediaMsg is a playback command from the desktop (media keys, playerctl).
type mediaMsg struct {
	action string  // playpause, play, pause, stop, next, previous, seek, seekto, quit
	offset float64 // seconds: relative for seek, absolute for seekto
}

// mediaState is the playback state published to the desktop.
type mediaState struct {
	status   string // Playing, Paused, Stopped
	track    QueueTrack
	position float64
	duration float64
	volume   float64
	canPrev  bool
	canNext  bool
}

func (m tagsModel) mediaState() mediaState {
	st := mediaState{status: "Stopped", volume: m.playVolume}
	if m.playingPath != "" {
		st.status = "Playing"
		if m.playPaused {
			st.status = "Paused"
		}
		if cur := m.queue.Current(); cur != nil && cur.Path == m.playingPath {
			st.track = *cur
		} else {
			st.track = QueueTrack{Path: m.playingPath}
		}
		st.position = m.playPosition
		st.duration = m.playDuration
		if st.duration == 0 {
			st.duration = st.track.Duration
		}
	}
	st.canPrev = m.queue.CurrentIndex() > 0
	st.canNext = m.queue.CurrentIndex()+1 < m.queue.Len()
	return st
}

// handleMedia applies a desktop playback command.
func (m tagsModel) handleMedia(msg mediaMsg) (tea.Model, tea.Cmd) {
	playing := m.playCmd != nil && m.mpvSocket != ""
	switch msg.action {
	case "playpause":
		if playing {
			sendMpvCommand(m.mpvSocket, "cycle", "pause")
			m.playPaused = !m.playPaused
		} else if cur := m.queue.Current(); cur != nil && cur.Path != "" {
			return m.startPlayback(cur.Path)
		}
	case "play":
		if playing {
			if m.playPaused {
				sendMpvCommand(m.mpvSocket, "set_property", "pause", false)
				m.playPaused = false
			}
		} else if cur := m.queue.Current(); cur != nil && cur.Path != "" {
			return m.startPlayback(cur.Path)
		}
	case "pause":
		if playing && !m.playPaused {
			sendMpvCommand(m.mpvSocket, "set_property", "pause", true)
			m.playPaused = true
		}
	case "stop":
		m.stopPlayback()
	case "next":
		if m.queue.CurrentIndex()+1 < m.queue.Len() {
			m.queue.JumpTo(m.queue.CurrentIndex() + 1)
			return m.startPlayback(m.queue.Current().Path)
		}
	case "previous":
		if m.queue.CurrentIndex() > 0 {
			m.queue.JumpTo(m.queue.CurrentIndex() - 1)
			return m.startPlayback(m.queue.Current().Path)
		}
	case "seek":
		if playing {
			sendMpvCommand(m.mpvSocket, "seek", msg.offset)
		}
	case "seekto":
		if playing {
			sendMpvCommand(m.mpvSocket, "seek", msg.offset, "absolute")
		}
	case "quit":
		m.saveAndCloseDB()
		m.stopPlayback()
		m.quitting = true
		return m, tea.Quit
	}
	return m, nil
}
