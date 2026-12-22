//go:build linux

package main

import (
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"sync"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/godbus/dbus/v5"
	"github.com/godbus/dbus/v5/prop"
)

const (
	mprisPath   = "/org/mpris/MediaPlayer2"
	mprisRoot   = "org.mpris.MediaPlayer2"
	mprisPlayer = "org.mpris.MediaPlayer2.Player"
)

// mediaServer exposes sndtool as an MPRIS player on the D-Bus session bus,
// so media keys and tools such as playerctl can control playback.
type mediaServer struct {
	mu      sync.Mutex
	program *tea.Program
	conn    *dbus.Conn
	props   *prop.Properties
	last    mediaState
}

func newMediaServer() *mediaServer { return &mediaServer{} }

// start connects to the session bus. Errors are not fatal: sndtool works
// without desktop media controls.
func (s *mediaServer) start(p *tea.Program) error {
	s.program = p
	conn, err := dbus.ConnectSessionBus()
	if err != nil {
		return err
	}

	player := &mprisPlayerObj{s: s}
	if err := conn.Export(&mprisRootObj{s: s}, mprisPath, mprisRoot); err != nil {
		conn.Close()
		return err
	}
	if err := conn.ExportWithMap(player, map[string]string{"SeekBy": "Seek"}, mprisPath, mprisPlayer); err != nil {
		conn.Close()
		return err
	}

	ro := func(v interface{}) *prop.Prop {
		return &prop.Prop{Value: v, Emit: prop.EmitTrue}
	}
	props, err := prop.Export(conn, mprisPath, prop.Map{
		mprisRoot: {
			"CanQuit":             ro(true),
			"CanRaise":            ro(false),
			"HasTrackList":        ro(false),
			"Identity":            ro("sndtool"),
			"SupportedUriSchemes": ro([]string{"file"}),
			"SupportedMimeTypes":  ro([]string{"audio/mpeg", "audio/flac", "audio/ogg", "audio/x-wav", "audio/mp4"}),
		},
		mprisPlayer: {
			"PlaybackStatus": ro("Stopped"),
			"LoopStatus":     ro("None"),
			"Rate":           ro(1.0),
			"Shuffle":        ro(false),
			"Metadata":       ro(map[string]dbus.Variant{}),
			"Volume":         ro(1.0),
			"Position":       {Value: int64(0), Emit: prop.EmitFalse},
			"MinimumRate":    ro(1.0),
			"MaximumRate":    ro(1.0),
			"CanGoNext":      ro(false),
			"CanGoPrevious":  ro(false),
			"CanPlay":        ro(true),
			"CanPause":       ro(true),
			"CanSeek":        ro(true),
			"CanControl":     {Value: true, Emit: prop.EmitFalse},
		},
	})
	if err != nil {
		conn.Close()
		return err
	}

	name := mprisRoot + ".sndtool"
	reply, err := conn.RequestName(name, dbus.NameFlagDoNotQueue)
	if err == nil && reply != dbus.RequestNameReplyPrimaryOwner {
		// Another sndtool already owns the name.
		name = fmt.Sprintf("%s.instance%d", name, os.Getpid())
		reply, err = conn.RequestName(name, dbus.NameFlagDoNotQueue)
	}
	if err != nil || reply != dbus.RequestNameReplyPrimaryOwner {
		conn.Close()
		if err == nil {
			err = fmt.Errorf("could not own bus name %s", name)
		}
		return err
	}

	s.mu.Lock()
	s.conn = conn
	s.props = props
	s.mu.Unlock()
	return nil
}

func (s *mediaServer) close() {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.conn != nil {
		s.conn.Close()
		s.conn = nil
	}
}

func (s *mediaServer) send(msg mediaMsg) {
	if s.program != nil {
		go s.program.Send(msg)
	}
}

// update publishes playback state, emitting change signals only for values
// that changed.
func (s *mediaServer) update(st mediaState) {
	if s == nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.props == nil {
		return
	}
	last := s.last
	s.last = st

	s.props.SetMust(mprisPlayer, "Position", int64(st.position*1e6))
	if st.status != last.status {
		s.props.SetMust(mprisPlayer, "PlaybackStatus", st.status)
	}
	if st.track != last.track || int64(st.duration) != int64(last.duration) {
		s.props.SetMust(mprisPlayer, "Metadata", mprisMetadata(st))
	}
	if st.volume != last.volume {
		s.props.SetMust(mprisPlayer, "Volume", st.volume/100)
	}
	if st.canNext != last.canNext {
		s.props.SetMust(mprisPlayer, "CanGoNext", st.canNext)
	}
	if st.canPrev != last.canPrev {
		s.props.SetMust(mprisPlayer, "CanGoPrevious", st.canPrev)
	}
}

func mprisMetadata(st mediaState) map[string]dbus.Variant {
	md := map[string]dbus.Variant{}
	if st.track.Path == "" {
		md["mpris:trackid"] = dbus.MakeVariant(dbus.ObjectPath("/org/mpris/MediaPlayer2/TrackList/NoTrack"))
		return md
	}
	md["mpris:trackid"] = dbus.MakeVariant(dbus.ObjectPath("/org/sndtool/track/current"))
	title := st.track.Title
	if title == "" {
		title = filepath.Base(st.track.Path)
	}
	md["xesam:title"] = dbus.MakeVariant(title)
	if st.track.Artist != "" {
		md["xesam:artist"] = dbus.MakeVariant([]string{st.track.Artist})
	}
	if st.track.Album != "" {
		md["xesam:album"] = dbus.MakeVariant(st.track.Album)
	}
	if st.duration > 0 {
		md["mpris:length"] = dbus.MakeVariant(int64(st.duration * 1e6))
	}
	u := url.URL{Scheme: "file", Path: st.track.Path}
	md["xesam:url"] = dbus.MakeVariant(u.String())
	return md
}

type mprisRootObj struct{ s *mediaServer }

func (o *mprisRootObj) Raise() *dbus.Error { return nil }
func (o *mprisRootObj) Quit() *dbus.Error {
	o.s.send(mediaMsg{action: "quit"})
	return nil
}

type mprisPlayerObj struct{ s *mediaServer }

func (o *mprisPlayerObj) Next() *dbus.Error      { o.s.send(mediaMsg{action: "next"}); return nil }
func (o *mprisPlayerObj) Previous() *dbus.Error  { o.s.send(mediaMsg{action: "previous"}); return nil }
func (o *mprisPlayerObj) Pause() *dbus.Error     { o.s.send(mediaMsg{action: "pause"}); return nil }
func (o *mprisPlayerObj) PlayPause() *dbus.Error { o.s.send(mediaMsg{action: "playpause"}); return nil }
func (o *mprisPlayerObj) Stop() *dbus.Error      { o.s.send(mediaMsg{action: "stop"}); return nil }
func (o *mprisPlayerObj) Play() *dbus.Error      { o.s.send(mediaMsg{action: "play"}); return nil }

// SeekBy (D-Bus Seek) moves by offset microseconds.
func (o *mprisPlayerObj) SeekBy(offset int64) *dbus.Error {
	o.s.send(mediaMsg{action: "seek", offset: float64(offset) / 1e6})
	return nil
}

// SetPosition moves to an absolute position in microseconds.
func (o *mprisPlayerObj) SetPosition(_ dbus.ObjectPath, pos int64) *dbus.Error {
	o.s.send(mediaMsg{action: "seekto", offset: float64(pos) / 1e6})
	return nil
}

func (o *mprisPlayerObj) OpenUri(string) *dbus.Error { return nil }
