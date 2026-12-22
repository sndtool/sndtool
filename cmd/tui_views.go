package main

// libState is the per-tab state of the library browser. The Library and
// Playlists tabs share the same browser code; the inactive tab's state is
// kept in tagsModel.libStash.
type libState struct {
	query       string
	queryInput  []rune
	queryPos    int
	editing     bool
	results     []libEntry
	cursor      int
	offset      int
	drillStack  []libDrill
	completions []string
	compIdx     int
}

func (m *tagsModel) saveLibState() libState {
	return libState{
		query:       m.libQuery,
		queryInput:  m.libQueryInput,
		queryPos:    m.libQueryPos,
		editing:     m.libEditing,
		results:     m.libResults,
		cursor:      m.libCursor,
		offset:      m.libOffset,
		drillStack:  m.libDrillStack,
		completions: m.libCompletions,
		compIdx:     m.libCompIdx,
	}
}

func (m *tagsModel) loadLibState(s libState) {
	m.libQuery = s.query
	m.libQueryInput = s.queryInput
	m.libQueryPos = s.queryPos
	m.libEditing = s.editing
	m.libResults = s.results
	m.libCursor = s.cursor
	m.libOffset = s.offset
	m.libDrillStack = s.drillStack
	m.libCompletions = s.completions
	m.libCompIdx = s.compIdx
}

// isLibraryView reports whether v is rendered by the library browser.
func isLibraryView(v string) bool {
	return v == viewLibrary || v == viewPlaylists
}

// viewOrder returns the tabs in display order.
func (m tagsModel) viewOrder() []string {
	if m.hasDB {
		return []string{viewLibrary, viewPlaylists, viewQueue, viewFiles}
	}
	return []string{viewQueue, viewFiles}
}

// setView switches to view v, swapping in that tab's library state.
func (m *tagsModel) setView(v string) {
	if isLibraryView(v) && m.libLoaded != v {
		cur := m.saveLibState()
		m.loadLibState(m.libStash)
		m.libStash = cur
		m.libLoaded = v
		m.marked = nil // marks index into the other tab's results
	}
	m.viewMode = v
	if v == viewPlaylists && len(m.libDrillStack) == 0 && !m.libEditing {
		// Refresh the top-level list so new or deleted playlists show up.
		m.showPlaylists()
	}
}

// showPlaylists lists all playlists, keeping the cursor where it was.
func (m *tagsModel) showPlaylists() {
	cursor, offset := m.libCursor, m.libOffset
	if m.libQuery == "" {
		m.libQuery = "playlist"
		cursor, offset = 0, 0
	}
	m.executeLibraryQuery()
	if cursor < len(m.libResults) {
		m.libCursor, m.libOffset = cursor, offset
	}
}

// cycleView moves to the next (dir=1) or previous (dir=-1) tab.
func (m *tagsModel) cycleView(dir int) {
	order := m.viewOrder()
	idx := 0
	for i, v := range order {
		if v == m.viewMode {
			idx = i
			break
		}
	}
	idx = (idx + dir + len(order)) % len(order)
	m.setView(order[idx])
}
