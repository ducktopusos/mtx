package ui

import (
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/core"
	"mtx/internal/ids"
	"mtx/internal/ui/sidebar"
)

// ---------------------------------------------------------------------
// handleRoomFinderMode (mode_room_finder.go:21) -- the ctrl+t
// overlay.
//
// The handler owns four outcomes, all decided from what
// roomfinder.HandleKey did with the NORMALISED key:
//
//	result != nil  -> close + ModeNormal, then route by Type/Joined
//	                  (threads view / already-joined switch / join)
//	finder closed  -> ModeNormal (this is how Esc surfaces)
//	query changed  -> debounced server-side search
//	otherwise      -> nil
//
// This is one of the three modes sharing normalizeFinderKey, and one of
// the TWO where every arm of it is load-bearing -- handleWorkspaceSearchMode
// is the other, and mode_workspace_search_test.go ships rows for all five
// arms as well. (handleSearchMode is the odd one out: only its backspace
// arm has an effect.)
//
// Load-bearing because roomfinder matches the bare strings
// "enter"/"esc"/"up"/"down"/"backspace" (roomfinder/model.go:272-306)
// and its printable-key filter is BYTE-based
// (roomfinder/model.go:311: `len(keyStr) == 1 && keyStr[0] >= 32 &&
// keyStr[0] <= 126`), so an un-normalised "shift+down" is neither
// matched nor typed. Each modified-key row below therefore fails
// outright if its arm is removed -- the finder would stay open and the
// mode would not change.
// ---------------------------------------------------------------------

// roomFinderItems is the fixture list. LastVisited is set explicitly
// on the joined pair because the empty-query sort is Joined first, then
// LastVisited DESC (roomfinder/model.go:339 ff.); leaving both at 0
// would fall through to name ASC and make the row order depend on a
// tiebreak two levels down.
//
// NewApp already registers synthetic "Threads" and "Drafts" destinations
// and SetItems preserves them, so the finder holds FIVE rows, not three,
// and the empty-query order is: Threads, Drafts (synthetics, pinned in
// registration order), general (joined, newest), random (joined),
// design (not joined).
func roomFinderItems() []core.RoomFinderItem {
	return []core.RoomFinderItem{
		{ID: "C1", Name: "general", Type: "room", Joined: true, LastVisited: 300},
		{ID: "C2", Name: "random", Type: "room", Joined: true, LastVisited: 200},
		{ID: "C3", Name: "design", Type: "room", Joined: false},
	}
}

// joinedMsg is what the test's JoinRoomFunc returns, so running the
// handler's cmd proves which room the join was aimed at.
type joinedMsg struct {
	id   ids.RoomID
	name string
}

// roomFinderOpts opens the finder over the fixture list and wires a
// recording join service. The sidebar is seeded with a DIFFERENT
// room selected (C2) so the "enter on a joined room calls
// SelectByID" row has something to observe: if the handler skipped the
// call, SelectedID would still read C2.
func roomFinderOpts() []testOpt {
	return []testOpt{
		withRooms(
			sidebar.RoomItem{ID: "C1", Name: "general", Type: "room"},
			sidebar.RoomItem{ID: "C2", Name: "random", Type: "room"},
			sidebar.RoomItem{ID: "C3", Name: "design", Type: "room"},
		),
		withRoomService(core.RoomServiceFuncs{
			Join: func(id ids.RoomID, name string) core.Msg {
				return joinedMsg{id: id, name: name}
			},
		}),
		withRoomFinderOpen(roomFinderItems()...),
	}
}

// assertFinderOpen asserts the fixture actually took: the overlay is
// visible, the query is empty, and the highlighted row is the one the
// tables below assume. Every row here is about moving or acting on that
// highlight, so a wrong starting row would silently retarget them.
func assertFinderOpen(t *testing.T, a *App) {
	t.Helper()
	if !a.roomFinder.IsVisible() {
		t.Fatal("precondition: room finder is not visible")
	}
	if got := a.roomFinder.Query(); got != "" {
		t.Fatalf("precondition: finder query = %q, want empty", got)
	}
	if got := len(a.roomFinder.FilteredItems()); got != 4 {
		t.Fatalf("precondition: %d filtered items, want 4 (3 rooms + the synthetic Threads row)", got)
	}
	if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "Threads") {
		t.Fatalf("precondition: highlighted row = %q, want it to contain %q", got, "Threads")
	}
	a.sidebar.SelectByID("C2")
	if got := a.sidebar.SelectedID(); got != "C2" {
		t.Fatalf("precondition: sidebar SelectedID = %q, want C2", got)
	}
}

// parkOnGeneral moves the highlight off the pinned synthetic rows onto
// the first real room, and asserts it landed.
func parkOnGeneral(t *testing.T, a *App) {
	t.Helper()
	assertFinderOpen(t, a)
	a.roomFinder.HandleKey("down") // general
	if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "general") {
		t.Fatalf("precondition: highlighted row = %q, want it parked on %q", got, "general")
	}
}

// typeFinderQuery drives characters through the finder's own HandleKey
// (not through the mode handler), so the row under test starts from a
// filtered list without that typing counting as the dispatch.
func typeFinderQuery(q string, wantFiltered int) func(*testing.T, *App) {
	return func(t *testing.T, a *App) {
		t.Helper()
		assertFinderOpen(t, a)
		for _, r := range q {
			a.roomFinder.HandleKey(string(r))
		}
		if got := a.roomFinder.Query(); got != q {
			t.Fatalf("precondition: finder query = %q, want %q", got, q)
		}
		if got := len(a.roomFinder.FilteredItems()); got != wantFiltered {
			t.Fatalf("precondition: %d filtered items for query %q, want %d", got, q, wantFiltered)
		}
	}
}

func TestRoomFinderModeKeys(t *testing.T) {
	runKeyCases(t, ModeRoomFinder, []keyCase{
		// ---- Esc ---------------------------------------------------
		{
			// Esc is not handled by the mode at all: roomfinder
			// closes itself, and the handler notices by polling
			// IsVisible (mode_room_finder.go:51).
			name:     "esc closes the finder, and the handler notices via IsVisible",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyCode(tea.KeyEscape),
			wantMode: ModeNormal,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if a.roomFinder.IsVisible() {
					t.Error("finder still visible after esc")
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil", cmd)
				}
			},
		},
		{
			// Load-bearing normalisation: Keystroke() renders this as
			// "shift+esc", which roomfinder does not match and its
			// printable-rune filter drops (9 runes). Without
			// normalizeFinderKey's KeyEscape arm the finder would stay
			// open and the mode would stay ModeRoomFinder.
			name:     "shift+esc still closes: normalizeFinderKey strips the modifier",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyMod(tea.KeyEscape, tea.ModShift),
			wantMode: ModeNormal,
			assert: func(t *testing.T, a *App, _ tea.Cmd) {
				if a.roomFinder.IsVisible() {
					t.Error("finder still visible after shift+esc: the esc arm did not normalise")
				}
			},
		},

		// ---- Enter: already-joined room -------------------------
		{
			name:     "enter on a joined room selects it in the sidebar and emits RoomSelectedMsg",
			opts:     roomFinderOpts(),
			setup:    parkOnGeneral,
			key:      keyCode(tea.KeyEnter),
			wantMode: ModeNormal,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if a.roomFinder.IsVisible() {
					t.Error("finder still visible after a selection")
				}
				if got := a.sidebar.SelectedID(); got != "C1" {
					t.Errorf("sidebar SelectedID = %q, want C1 (SelectByID was not called)", got)
				}
				if cmd == nil {
					t.Fatal("cmd = nil, want a RoomSelectedMsg cmd")
				}
				sel, ok := cmd().(RoomSelectedMsg)
				if !ok {
					t.Fatalf("cmd() = %T, want RoomSelectedMsg", cmd())
				}
				if sel.ID != "C1" || sel.Name != "general" || sel.Type != "room" {
					t.Errorf("RoomSelectedMsg = %+v, want {ID:C1 Name:general Type:room}", sel)
				}
			},
		},
		{
			// The Enter counterpart of the shift+esc row: without the
			// KeyEnter arm the finder sees "shift+enter", drops it, and
			// returns nil -- no selection, no mode change.
			name:     "shift+enter still selects: normalizeFinderKey strips the modifier",
			opts:     roomFinderOpts(),
			setup:    parkOnGeneral,
			key:      keyMod(tea.KeyEnter, tea.ModShift),
			wantMode: ModeNormal,
			assert: func(t *testing.T, _ *App, cmd tea.Cmd) {
				if cmd == nil {
					t.Fatal("cmd = nil: the enter arm did not normalise")
				}
				if sel, ok := cmd().(RoomSelectedMsg); !ok || sel.ID != "C1" {
					t.Errorf("cmd() = %#v, want RoomSelectedMsg for C1", cmd())
				}
			},
		},

		// ---- Enter: not-yet-joined room -------------------------
		{
			// Row 3 (design) is the only non-joined fixture item, so
			// the query narrows to it rather than moving the cursor
			// three times.
			name:     "enter on a room the user has not joined fires the join service",
			opts:     roomFinderOpts(),
			setup:    typeFinderQuery("design", 1),
			key:      keyCode(tea.KeyEnter),
			wantMode: ModeNormal,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if a.roomFinder.IsVisible() {
					t.Error("finder still visible after a selection")
				}
				// The join path deliberately does NOT touch the sidebar
				// -- RoomJoinedMsg folds the room in later
				// (mode_room_finder.go:34-36).
				if got := a.sidebar.SelectedID(); got != "C2" {
					t.Errorf("sidebar SelectedID = %q, want C2 unchanged on the join path", got)
				}
				if cmd == nil {
					t.Fatal("cmd = nil, want the join cmd")
				}
				j, ok := cmd().(joinedMsg)
				if !ok {
					t.Fatalf("cmd() = %T, want the core.RoomService's join result", cmd())
				}
				if j.id != "C3" || j.name != "design" {
					t.Errorf("join called with (%q, %q), want (C3, design)", j.id, j.name)
				}
			},
		},

		// ---- Enter: synthetic destination --------------------------
		{
			// The synthetic row is pinned to the top under an empty
			// query, so it is what the default highlight sits on.
			name:     "enter on the synthetic Threads row activates the threads view instead of a room",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyCode(tea.KeyEnter),
			wantMode: ModeNormal,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if a.roomFinder.IsVisible() {
					t.Error("finder still visible after a selection")
				}
				if got := a.sidebar.SelectedID(); got != "C2" {
					t.Errorf("sidebar SelectedID = %q, want C2 unchanged for a synthetic destination", got)
				}
				if cmd == nil {
					t.Fatal("cmd = nil, want ThreadsViewActivatedMsg")
				}
				if _, ok := cmd().(ThreadsViewActivatedMsg); !ok {
					t.Errorf("cmd() = %T, want ThreadsViewActivatedMsg", cmd())
				}
			},
		},
		{
			// With every item filtered out, HandleKey("enter") returns
			// nil and the finder stays open: the handler must NOT drop
			// to Normal, or the overlay would be stranded on screen
			// with no mode routing keys to it.
			name:     "enter with nothing matching leaves the finder open and the mode unchanged",
			opts:     roomFinderOpts(),
			setup:    typeFinderQuery("zzz", 0),
			key:      keyCode(tea.KeyEnter),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if !a.roomFinder.IsVisible() {
					t.Error("finder closed on an empty-result enter")
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil", cmd)
				}
			},
		},

		// ---- navigation --------------------------------------------
		{
			name:     "down moves the highlight to the next row",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyCode(tea.KeyDown),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "general") {
					t.Errorf("highlighted row = %q, want it to contain %q", got, "general")
				}
				// Navigation does not change the query, so no server
				// search is scheduled.
				if cmd != nil {
					t.Errorf("cmd = %T, want nil (navigation must not schedule a search)", cmd)
				}
			},
		},
		{
			// Proves the "down" arm end to end: the normalised key has
			// to reach the widget for the highlight to move, and the
			// unnormalised "shift+down" would be dropped as a 10-rune
			// non-printable.
			name:     "shift+down moves the highlight: normalizeFinderKey strips the modifier",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyMod(tea.KeyDown, tea.ModShift),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, _ tea.Cmd) {
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "general") {
					t.Errorf("highlighted row = %q, want %q: the down arm did not normalise", got, "general")
				}
			},
		},
		{
			// Same for "up", from a cursor deliberately parked on the
			// first room (under the pinned synthetic rows) so the
			// move is observable. An up row starting at the top would
			// be inert and could not tell normalisation from a dropped
			// key.
			name:     "shift+up moves the highlight back: normalizeFinderKey strips the modifier",
			opts:     roomFinderOpts(),
			setup:    parkOnGeneral,
			key:      keyMod(tea.KeyUp, tea.ModShift),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, _ tea.Cmd) {
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "Threads") {
					t.Errorf("highlighted row = %q, want %q: the up arm did not normalise", got, "Threads")
				}
			},
		},
		{
			// The `m.selected > 0` guard (roomfinder/model.go:296).
			//
			// Honest limit, same as the unbound-ctrl-chord row below:
			// a pinned-and-unmoved highlight is also what a key that
			// never reached the widget produces, so the assertions
			// alone do not prove dispatch. What they DO catch is the
			// guard's removal -- `m.selected--` would run to -1, and
			// the render no longer highlights the Threads row. The
			// preceding shift+up row is what pins the "up" arm proper.
			name:     "up at the top row is inert but keeps the finder open",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyCode(tea.KeyUp),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "Threads") {
					t.Errorf("highlighted row = %q, want it to stay on %q", got, "Threads")
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil", cmd)
				}
			},
		},

		// ---- query editing + debounced server search ---------------
		{
			// The local filter runs synchronously inside HandleKey; only
			// the server query is deferred, so both effects are asserted
			// here. A 1ms debounce makes running the tick cheap enough
			// to prove the query is carried into the message.
			// "de" is pre-typed through the widget so the dispatched
			// key narrows to exactly one row. A bare "d" would not:
			// it matches Drafts and design as a prefix, and is a
			// subsequence of "Threads" and "random" too.
			name: "a printable rune filters locally and schedules a debounced server search",
			opts: roomFinderOpts(),
			setup: func(t *testing.T, a *App) {
				typeFinderQuery("de", 1)(t, a)
				a.roomSearchDebounce = time.Millisecond
			},
			key:      keyPress('s'),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "des" {
					t.Errorf("finder query = %q, want %q", got, "des")
				}
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "design") {
					t.Errorf("highlighted row = %q, want the local filter to have run", got)
				}
				if a.pendingRoomSearchGen != 1 {
					t.Errorf("pendingRoomSearchGen = %d, want 1", a.pendingRoomSearchGen)
				}
				if cmd == nil {
					t.Fatal("cmd = nil, want the debounce tick")
				}
				got, ok := cmd().(roomSearchDebounceMsg)
				if !ok {
					t.Fatalf("cmd() = %T, want roomSearchDebounceMsg", cmd())
				}
				if got.query != "des" || got.gen != 1 {
					t.Errorf("debounce msg = %+v, want {query:des gen:1}", got)
				}
			},
		},
		{
			// The last normalizeFinderKey arm. Unmodified Backspace
			// already stringifies to "backspace", so only the modified
			// form separates live normalisation from dead code.
			name: "shift+backspace edits the query: normalizeFinderKey strips the modifier",
			opts: roomFinderOpts(),
			setup: func(t *testing.T, a *App) {
				typeFinderQuery("de", 1)(t, a)
			},
			key:      keyMod(tea.KeyBackspace, tea.ModShift),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "d" {
					t.Errorf("finder query = %q, want %q: the backspace arm did not normalise", got, "d")
				}
				if cmd == nil {
					t.Error("cmd = nil, want a rescheduled search for the shortened query")
				}
			},
		},
		{
			// Backspacing to empty still counts as a query change, so
			// the generation is bumped (invalidating any in-flight
			// search) even though scheduleRoomSearch returns nil for
			// an empty query (app.go:3443-3445).
			name: "backspace to an empty query bumps the generation but schedules nothing",
			opts: roomFinderOpts(),
			setup: func(t *testing.T, a *App) {
				// "d" matches design, Threads and random.
				typeFinderQuery("d", 3)(t, a)
			},
			key:      keyCode(tea.KeyBackspace),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "" {
					t.Errorf("finder query = %q, want empty", got)
				}
				if a.pendingRoomSearchGen != 1 {
					t.Errorf("pendingRoomSearchGen = %d, want 1 (bumped before the empty-query bail)", a.pendingRoomSearchGen)
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil for an empty query", cmd)
				}
			},
		},
		{
			// Backspace on an already-empty query leaves everything
			// alone, including the generation counter -- the "did the
			// query change" guard (mode_room_finder.go:59) is what
			// prevents a pointless reschedule.
			name:     "backspace on an empty query changes nothing at all",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyCode(tea.KeyBackspace),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "" {
					t.Errorf("finder query = %q, want empty", got)
				}
				if a.pendingRoomSearchGen != 0 {
					t.Errorf("pendingRoomSearchGen = %d, want 0 (no query change, no reschedule)", a.pendingRoomSearchGen)
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil", cmd)
				}
			},
		},
		{
			// UNBOUND is the operative word: roomfinder DOES bind two
			// ctrl chords -- "ctrl+n" alongside "down" and "ctrl+p"
			// alongside "up" (roomfinder/model.go:289, :295) -- so
			// "a ctrl chord does nothing" would be false as a general
			// claim. ctrl+x hits neither, falls past the switch, and is
			// then rejected by the printable filter at :311 because
			// "ctrl+x" is six bytes long.
			//
			// Pinned because a naive query append would insert the
			// literal "ctrl+x" into the filter.
			//
			// Honest limit: the assertions here would also hold if the
			// key never reached the widget. What establishes that it
			// does is a mutation -- dropping `len(keyStr) == 1` from
			// :311 makes the query read "ctrl+x" and this row fail.
			name:     "an unbound ctrl chord neither types nor navigates",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyMod('x', tea.ModCtrl),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "" {
					t.Errorf("finder query = %q, want empty", got)
				}
				if got := modalHighlightedRow(t, a.roomFinder.View(120)); !strings.Contains(got, "Threads") {
					t.Errorf("highlighted row = %q, want it to stay on %q", got, "Threads")
				}
				if cmd != nil {
					t.Errorf("cmd = %T, want nil", cmd)
				}
			},
		},
		{
			// The printable filter counts runes, not bytes (#187), so a
			// non-ASCII rune reaches the query. Fold strips the accent,
			// so "é" matches the rows containing an "e": general,
			// design and Threads, not random.
			name:     "a non-ASCII rune reaches the query",
			opts:     roomFinderOpts(),
			setup:    assertFinderOpen,
			key:      keyPress('é'),
			wantMode: ModeRoomFinder,
			assert: func(t *testing.T, a *App, cmd tea.Cmd) {
				if got := a.roomFinder.Query(); got != "é" {
					t.Errorf("finder query = %q, want %q", got, "é")
				}
				if got := len(a.roomFinder.FilteredItems()); got != 3 {
					t.Errorf("%d filtered items, want 3", got)
				}
				if cmd == nil {
					t.Error("cmd = nil, want the reschedule for the query change")
				}
			},
		},
	})
}

// The Switch Room picker lists Drafts under Threads, the same way the
// sidebar does. A draft count is inventory: it never badges or bolds the
// picker row.

// Typing a prefix of "Drafts" surfaces it, the same way "thr" surfaces Threads.

// Selecting the Drafts row opens the Drafts view, the same way Enter on
// the sidebar's Drafts row does.
