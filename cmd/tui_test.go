package main

import (
	"fmt"
	"github.com/charmbracelet/x/ansi"
	"strings"
	"testing"
	"time"

	tea "github.com/charmbracelet/bubbletea"
)

func newTestModel(t *testing.T) tagsModel {
	t.Helper()
	db, err := OpenDB(":memory:")
	if err != nil {
		t.Fatalf("OpenDB: %v", err)
	}

	tracks := []TrackRecord{
		{Path: "/music/smith/sermons2024/hope.mp3", Artist: "Smith", Album: "Sermons 2024", Title: "Hope", Year: "2024", Mtime: 1, Duration: 120},
		{Path: "/music/smith/sermons2024/faith.mp3", Artist: "Smith", Album: "Sermons 2024", Title: "Faith", Year: "2024", Mtime: 1, Duration: 90},
		{Path: "/music/jones/hymns/grace.mp3", Artist: "Jones", Album: "Hymns", Title: "Grace", Year: "2025", Mtime: 1, Duration: 180},
	}
	for _, tr := range tracks {
		UpsertTrack(db, tr)
	}

	return tagsModel{
		db:       db,
		hasDB:    true,
		viewMode: viewFiles,
		mode:     modeBrowse,
		queue:    &PlayQueue{},
		width:    80,
		height:   24,
		startDir: "/music",
		dir:      "/music",
	}
}

func sendKey(m tagsModel, key string) tagsModel {
	var msg tea.Msg
	if len(key) == 1 {
		msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
	} else {
		switch key {
		case "enter":
			msg = tea.KeyMsg{Type: tea.KeyEnter}
		case "esc":
			msg = tea.KeyMsg{Type: tea.KeyEsc}
		case "backspace":
			msg = tea.KeyMsg{Type: tea.KeyBackspace}
		default:
			msg = tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(key)}
		}
	}
	newM, _ := m.Update(msg)
	return newM.(tagsModel)
}

// TestModeCycling verifies tab cycles Files→Library→Playlists→Queue→Files (with DB).
func TestModeCycling(t *testing.T) {
	m := newTestModel(t)

	if m.viewMode != viewFiles {
		t.Fatalf("initial viewMode = %q, want %q", m.viewMode, viewFiles)
	}

	for i, want := range []string{viewLibrary, viewPlaylists, viewQueue, viewFiles} {
		m = sendKey(m, "tab")
		if m.viewMode != want {
			t.Errorf("after tab %d: viewMode = %q, want %q", i+1, m.viewMode, want)
		}
	}
}

// TestModeCycling_ShiftTab verifies shift+tab cycles in reverse: Files→Queue→Playlists→Library→Files.
func TestModeCycling_ShiftTab(t *testing.T) {
	m := newTestModel(t)

	if m.viewMode != viewFiles {
		t.Fatalf("initial viewMode = %q, want %q", m.viewMode, viewFiles)
	}

	for i, want := range []string{viewQueue, viewPlaylists, viewLibrary, viewFiles} {
		m = sendKey(m, "shift+tab")
		if m.viewMode != want {
			t.Errorf("after shift+tab %d: viewMode = %q, want %q", i+1, m.viewMode, want)
		}
	}
}

// TestPlaylistsTabKeepsLibraryState verifies the Library and Playlists tabs
// keep separate queries.
func TestPlaylistsTabKeepsLibraryState(t *testing.T) {
	m := newTestModel(t)
	m = sendKey(m, "tab") // Library
	m.libQuery = "artist"
	m = sendKey(m, "tab") // Playlists
	if m.libQuery != "playlist" {
		t.Errorf("playlists tab query = %q, want %q", m.libQuery, "playlist")
	}
	m = sendKey(m, "shift+tab") // Library
	if m.libQuery != "artist" {
		t.Errorf("library tab query = %q, want %q", m.libQuery, "artist")
	}
}

// TestModeCycling_NoDB verifies that without a DB, tab toggles Files↔Queue (skips library).
func TestModeCycling_NoDB(t *testing.T) {
	m := newTestModel(t)
	m.db = nil
	m.hasDB = false

	if m.viewMode != viewFiles {
		t.Fatalf("initial viewMode = %q, want %q", m.viewMode, viewFiles)
	}

	m = sendKey(m, "tab")
	if m.viewMode != viewQueue {
		t.Errorf("after 1st tab (no DB): viewMode = %q, want %q", m.viewMode, viewQueue)
	}

	m = sendKey(m, "tab")
	if m.viewMode != viewFiles {
		t.Errorf("after 2nd tab (no DB): viewMode = %q, want %q", m.viewMode, viewFiles)
	}

	// Shift+tab reverse without DB
	m = sendKey(m, "shift+tab")
	if m.viewMode != viewQueue {
		t.Errorf("shift+tab from files (no DB): viewMode = %q, want %q", m.viewMode, viewQueue)
	}

	m = sendKey(m, "shift+tab")
	if m.viewMode != viewFiles {
		t.Errorf("shift+tab from queue (no DB): viewMode = %q, want %q", m.viewMode, viewFiles)
	}
}

// TestLibraryQuery_Albums verifies that querying "album" returns 2 albums.
func TestLibraryQuery_Albums(t *testing.T) {
	m := newTestModel(t)
	m.viewMode = viewLibrary
	m.libQuery = "album"
	m.executeLibraryQuery()

	if len(m.libResults) != 2 {
		t.Errorf("libResults len = %d, want 2", len(m.libResults))
	}
	for _, r := range m.libResults {
		if r.entryType != libEntryAlbum {
			t.Errorf("unexpected entry type %v, want libEntryAlbum", r.entryType)
		}
	}
}

// TestLibraryQuery_MixedSearch verifies that querying "smith" returns artist and track entries.
// Note: QueryAlbums filters by album name column only, so "smith" won't match album names
// ("Sermons 2024", "Hymns") — only artist and track results are expected.
func TestLibraryQuery_MixedSearch(t *testing.T) {
	m := newTestModel(t)
	m.viewMode = viewLibrary
	m.libQuery = "smith"
	m.executeLibraryQuery()

	types := map[libEntryType]bool{}
	for _, r := range m.libResults {
		types[r.entryType] = true
	}

	if !types[libEntryArtist] {
		t.Error("expected artist entry in mixed search results for 'smith'")
	}
	if !types[libEntryTrack] {
		t.Error("expected track entry in mixed search results for 'smith'")
	}

	// Verify all Smith tracks appear
	trackCount := 0
	for _, r := range m.libResults {
		if r.entryType == libEntryTrack && r.artist == "Smith" {
			trackCount++
		}
	}
	if trackCount != 2 {
		t.Errorf("expected 2 Smith tracks in results, got %d", trackCount)
	}
}

// TestLibraryQuery_FilteredAlbums verifies that "album sermon" only returns matching albums.
func TestLibraryQuery_FilteredAlbums(t *testing.T) {
	m := newTestModel(t)
	m.viewMode = viewLibrary
	m.libQuery = "album sermon"
	m.executeLibraryQuery()

	if len(m.libResults) == 0 {
		t.Fatal("expected at least one album result for 'album sermon'")
	}
	for _, r := range m.libResults {
		if r.entryType != libEntryAlbum {
			t.Errorf("unexpected entry type %v in filtered album results", r.entryType)
		}
	}
	// Should only match "Sermons 2024", not "Hymns"
	for _, r := range m.libResults {
		if r.label == "Hymns" {
			t.Errorf("unexpected 'Hymns' album in filtered results for 'album sermon'")
		}
	}
}

// TestQueueReplace verifies queue.Replace sets Len and Current correctly.
func TestQueueReplace(t *testing.T) {
	q := &PlayQueue{}

	tracks := []QueueTrack{
		{Path: "/music/a.mp3", Title: "A"},
		{Path: "/music/b.mp3", Title: "B"},
		{Path: "/music/c.mp3", Title: "C"},
	}
	q.Replace(tracks, 1)

	if q.Len() != 3 {
		t.Errorf("Len = %d, want 3", q.Len())
	}
	cur := q.Current()
	if cur == nil {
		t.Fatal("Current() = nil, want track at index 1")
	}
	if cur.Path != "/music/b.mp3" {
		t.Errorf("Current().Path = %q, want %q", cur.Path, "/music/b.mp3")
	}
}

// TestQueueAppend verifies queue.Append adds items and sets current on first append.
func TestQueueAppend(t *testing.T) {
	q := &PlayQueue{}

	first := []QueueTrack{
		{Path: "/music/x.mp3", Title: "X"},
	}
	q.Append(first)

	if q.Len() != 1 {
		t.Errorf("after first Append: Len = %d, want 1", q.Len())
	}
	if q.CurrentIndex() != 0 {
		t.Errorf("after first Append: CurrentIndex = %d, want 0", q.CurrentIndex())
	}

	second := []QueueTrack{
		{Path: "/music/y.mp3", Title: "Y"},
		{Path: "/music/z.mp3", Title: "Z"},
	}
	q.Append(second)

	if q.Len() != 3 {
		t.Errorf("after second Append: Len = %d, want 3", q.Len())
	}
	// current should remain at 0 since queue was not empty
	if q.CurrentIndex() != 0 {
		t.Errorf("after second Append: CurrentIndex = %d, want 0", q.CurrentIndex())
	}
}

// TestLibraryEditingTyping verifies that pressing ':' enters editing mode
// and subsequent character keys are inserted into the query input.
func TestLibraryEditingTyping(t *testing.T) {
	m := newTestModel(t)
	m.viewMode = viewLibrary
	m.libQuery = "album"
	m.executeLibraryQuery()

	// Press ':' to enter editing mode
	m = sendKey(m, ":")
	if !m.libEditing {
		t.Fatal("expected libEditing=true after pressing ':'")
	}
	if string(m.libQueryInput) != "album" {
		t.Fatalf("libQueryInput = %q, want %q", string(m.libQueryInput), "album")
	}

	// Type ' ' (using real KeySpace type, as Bubble Tea sends) then 's'
	m2, _ := m.Update(tea.KeyMsg{Type: tea.KeySpace, Runes: []rune{' '}})
	m = m2.(tagsModel)
	if string(m.libQueryInput) != "album " {
		t.Errorf("after space: libQueryInput = %q, want %q", string(m.libQueryInput), "album ")
	}
	m = sendKey(m, "s")
	if string(m.libQueryInput) != "album s" {
		t.Errorf("after 's': libQueryInput = %q, want %q", string(m.libQueryInput), "album s")
	}
	if !m.libEditing {
		t.Error("expected libEditing still true after typing")
	}
}

// TestQueueViewFitsHeight verifies the queue view, with its wrapped help
// line, never renders more lines than the terminal height.
func TestQueueViewFitsHeight(t *testing.T) {
	m := newTestModel(t)
	var tracks []QueueTrack
	for i := 0; i < 50; i++ {
		tracks = append(tracks, QueueTrack{Path: fmt.Sprintf("/x/%d.mp3", i), Artist: "Émile Waldteufel 日本語の作曲家の名前", Album: "Album\r\nwith newline", Title: "Title\nline two 🎵🎵🎵 long title that needs truncation here"})
	}
	m.queue.Replace(tracks, 0)
	m.viewMode = viewQueue
	m.playingPath = "/x/0.mp3"
	for _, w := range []int{60, 80, 100, 120, 200} {
		m.width, m.height = w, 20
		if n := strings.Count(m.View(), "\n") + 1; n > m.height {
			t.Errorf("width %d: %d lines, height %d", w, n, m.height)
		}
		for _, line := range strings.Split(m.View(), "\n") {
			if strings.Contains(line, "⇧") && ansi.StringWidth(line) > w-helpMargin {
				t.Errorf("width %d: help line too wide to tolerate wide arrows: %q", w, ansi.Strip(line))
			}
		}
		if !strings.Contains(m.View(), "[sndtool]") {
			t.Errorf("width %d: tab bar missing", w)
		}
	}
}

// TestQueueFollowsPlaying verifies the queue cursor follows the playing
// track on resume and on auto-advance, but not while the user is navigating.
func TestQueueFollowsPlaying(t *testing.T) {
	m := newTestModel(t)
	m.width, m.height = 100, 20
	var tracks []QueueTrack
	for i := 0; i < 100; i++ {
		tracks = append(tracks, QueueTrack{Path: fmt.Sprintf("/x/%d.mp3", i)})
	}
	m.queue.Replace(tracks, 60)
	m.viewMode = viewQueue

	// Resuming with a key jumps to the playing track and centers it.
	m.playingPath, m.playPaused = "/x/60.mp3", false
	if !m.shouldFollow(tea.KeyMsg{}, "/x/60.mp3", true) {
		t.Fatal("resume by key should follow")
	}
	m = m.followPlaying()
	if m.queueCursor != 60 || m.queueOffset > 60 || 60 >= m.queueOffset+m.visibleQueueRows() {
		t.Errorf("cursor %d offset %d: playing track not shown", m.queueCursor, m.queueOffset)
	}

	// Auto-advance while the user is active leaves the cursor alone.
	m.queue.JumpTo(61)
	m.playingPath = "/x/61.mp3"
	m.lastKeypress = time.Now()
	if m.shouldFollow(tickMsg{}, "/x/60.mp3", false) {
		t.Error("should not follow while the user is navigating")
	}

	// After the user is idle, auto-advance follows.
	m.lastKeypress = time.Now().Add(-followIdleThreshold)
	if !m.shouldFollow(tickMsg{}, "/x/60.mp3", false) {
		t.Error("should follow when idle")
	}
}
