package sidebar

import (
	"strings"
	"testing"

	"mtx/internal/cache"
)

func TestNew_DefaultCollapsesRoomsSection(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "D1", Name: "alice", Type: "dm"},
	})
	if !m.IsCollapsed("Rooms") {
		t.Errorf("Rooms section should be collapsed by default")
	}
	if m.IsCollapsed("People") {
		t.Errorf("People section should be expanded by default")
	}
	view := m.View(20, 30)
	if strings.Contains(view, "general") {
		t.Errorf("collapsed Rooms section should hide its rows; view contained 'general':\n%s", view)
	}
	if !strings.Contains(view, "alice") {
		t.Errorf("expanded People section should show its rows; view did not contain 'alice':\n%s", view)
	}
}

func TestNavigation_SkipsCollapsedSectionItems(t *testing.T) {
	// Two sections both with rooms. Collapse one and verify j/k
	// never lands on its hidden children.
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "random", Type: "room"},
		{ID: "D1", Name: "alice", Type: "dm"},
	})
	// Default: Rooms collapsed, DM expanded.
	// Walk from Threads forward and collect all room IDs we land on.
	visited := map[string]bool{}
	for i := 0; i < 20; i++ {
		if id := m.SelectedID(); id != "" {
			visited[id] = true
		}
		m.MoveDown()
	}
	if visited["C1"] || visited["C2"] {
		t.Errorf("collapsed Rooms section's items should not be visited; got %v", visited)
	}
	if !visited["D1"] {
		t.Errorf("expanded DM section's item should be reachable; got %v", visited)
	}
}

func TestCollapsedHeader_ShowsAggregateUnreadBadge(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "random", Type: "room"},
	})
	// After the read-state sync rewrite, the aggregate counts
	// rooms-with-unreads (not the sum of per-room counts), and
	// the DB (read via readStateReader) is the source of truth.
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{
			"C1": {HasUnread: true},
			"C2": {HasUnread: true},
		}
	})
	// Rooms is collapsed by default; aggregate badge should count 2.
	view := m.View(15, 30)
	if !strings.Contains(view, "•2") {
		t.Errorf("collapsed header should show aggregate badge •2, got:\n%s", view)
	}
	// Expand, the badge disappears (per-room dots take over).
	m.ToggleCollapse("Rooms")
	view = m.View(15, 30)
	if strings.Contains(view, "•2") {
		t.Errorf("expanded header should not carry an aggregate badge:\n%s", view)
	}
}

// Opening a room inside a collapsed section shows that row alone
// under the header; the section stays collapsed.
func TestSelectByID_RevealsOnlyThatRow(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "deploys", Type: "room"},
	})
	m.SelectByID("C1")
	if !m.IsCollapsed("Rooms") {
		t.Error("SelectByID should not expand the collapsed section")
	}
	if m.SelectedID() != "C1" {
		t.Errorf("SelectByID should land the cursor on C1, got %q", m.SelectedID())
	}
	view := m.View(20, 30)
	if !strings.Contains(view, "general") || strings.Contains(view, "deploys") {
		t.Errorf("only the opened room should show:\n%s", view)
	}
	// Once active it stays, and the previous active one hides again.
	m.SetActiveRoomID("C1")
	m.SelectByID("C2")
	m.SetActiveRoomID("C2")
	view = m.View(20, 30)
	if strings.Contains(view, "general") || !strings.Contains(view, "deploys") {
		t.Errorf("only the active room should show:\n%s", view)
	}
}

// TestSelectByID_RevealsInCollapsedSection_MatrixMode regresses a bug
// where SelectByID consulted the name-keyed `collapsed` map directly
// instead of routing through IsCollapsed, which dispatches by mode. In
// Matrix mode the collapse state lives in `collapseByID`, so Ctrl+T into
// a collapsed Matrix section did nothing.
func TestSelectByID_RevealsInCollapsedSection_MatrixMode(t *testing.T) {
	items := []RoomItem{{ID: "C1", Name: "general", Type: "room", Section: "A"}}
	provider := &fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "A", Name: "Alerts", Type: "standard"}},
	}
	m := New(items)
	m.SetSectionsProvider(provider)
	m.ToggleCollapse("A") // Matrix-mode toggle writes collapseByID["A"]=true
	if !m.IsCollapsed("A") {
		t.Fatal("precondition: section A should be collapsed in Matrix mode")
	}

	m.SelectByID("C1")

	if !m.IsCollapsed("A") {
		t.Errorf("SelectByID should not expand the collapsed Matrix-mode section")
	}
	if m.SelectedID() != "C1" {
		t.Errorf("SelectByID should land the cursor on C1, got %q", m.SelectedID())
	}
}

func TestStartCollapsed(t *testing.T) {
	items := []RoomItem{
		{ID: "D1", Name: "alice", Type: "dm"},
		{ID: "C1", Name: "general", Type: "room", Section: "A"},
	}
	m := New(items)
	m.SetStartCollapsed(true)
	if !m.IsCollapsed("People") {
		t.Error("config mode: DMs should start collapsed")
	}
	m.ToggleCollapse("People")
	if m.IsCollapsed("People") {
		t.Error("first toggle should expand a section that started collapsed")
	}

	s := New(items)
	s.SetStartCollapsed(true)
	s.SetSectionsProvider(&fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "A", Name: "Alerts", Type: "standard"}},
	})
	if !s.IsCollapsed("A") {
		t.Error("Matrix mode: section A should start collapsed")
	}
	if view := s.View(20, 30); strings.Contains(view, "general") {
		t.Errorf("collapsed section should hide its rows:\n%s", view)
	}
}

func TestShowUnreadInCollapsed(t *testing.T) {
	state := map[string]cache.ReadState{}
	newModel := func(show bool) Model {
		m := New([]RoomItem{
			{ID: "C1", Name: "general", Type: "room"},
			{ID: "C2", Name: "deploys", Type: "room"},
			{ID: "C3", Name: "quiet", Type: "room", IsMuted: true},
		})
		m.SetReadStateReader(func() map[string]cache.ReadState { return state })
		m.SetShowUnreadInCollapsed(show)
		return m
	}
	state["C2"] = cache.ReadState{HasUnread: true}
	state["C3"] = cache.ReadState{HasUnread: true}

	off := newModel(false)
	if view := off.View(20, 30); strings.Contains(view, "deploys") {
		t.Errorf("option off: collapsed section should hide unread 'deploys':\n%s", view)
	}

	m := newModel(true)
	view := m.View(20, 30)
	if !strings.Contains(view, "deploys") {
		t.Errorf("unread 'deploys' should show in collapsed Rooms:\n%s", view)
	}
	if strings.Contains(view, "general") || strings.Contains(view, "quiet") {
		t.Errorf("read and muted rooms should stay hidden:\n%s", view)
	}
	// The row is navigable, and selecting it does not expand the section.
	m.SelectByID("C2")
	if m.SelectedID() != "C2" || !m.IsCollapsed("Rooms") {
		t.Errorf("SelectByID: selected=%q collapsed=%v", m.SelectedID(), m.IsCollapsed("Rooms"))
	}

	// Read state flips arrive through Invalidate; the row follows them.
	state["C1"] = cache.ReadState{HasUnread: true}
	state["C2"] = cache.ReadState{}
	m.SetActiveRoomID("C2") // being read: stays shown
	m.Invalidate()
	view = m.View(20, 30)
	if !strings.Contains(view, "general") || !strings.Contains(view, "deploys") {
		t.Errorf("new unread 'general' and active 'deploys' should show:\n%s", view)
	}
	m.SetActiveRoomID("C1")
	if view = m.View(20, 30); strings.Contains(view, "deploys") {
		t.Errorf("read, inactive 'deploys' should hide again:\n%s", view)
	}
}

// A redraw that sees read state nav has not caught up with yet must not
// draw a row the user cannot select.
func TestShowUnreadInCollapsed_DrawsOnlyNavRows(t *testing.T) {
	state := map[string]cache.ReadState{}
	m := New([]RoomItem{{ID: "C1", Name: "general", Type: "room"}})
	m.SetReadStateReader(func() map[string]cache.ReadState { return state })
	m.SetShowUnreadInCollapsed(true)
	_ = m.View(20, 30)

	state["C1"] = cache.ReadState{HasUnread: true}
	m.InvalidateCache() // a redraw for another reason, before Invalidate
	if view := m.View(20, 30); strings.Contains(view, "general") {
		t.Errorf("row not in nav should not be drawn yet:\n%s", view)
	}
	m.Invalidate()
	if view := m.View(20, 30); !strings.Contains(view, "general") {
		t.Errorf("row should show once nav is rebuilt:\n%s", view)
	}
}

func TestShowUnreadInCollapsed_CursorFallsBackToHeader(t *testing.T) {
	state := map[string]cache.ReadState{"C2": {HasUnread: true}}
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "deploys", Type: "room"},
	})
	m.SetReadStateReader(func() map[string]cache.ReadState { return state })
	m.SetShowUnreadInCollapsed(true)
	m.SelectByID("C2")
	if m.SelectedID() != "C2" {
		t.Fatalf("precondition: C2 selected, got %q", m.SelectedID())
	}

	state["C2"] = cache.ReadState{} // read elsewhere
	m.Invalidate()
	if name, ok := m.IsSectionHeaderSelected(); !ok || name != "Rooms" {
		t.Errorf("cursor should fall back to the Rooms header, got name=%q ok=%v", name, ok)
	}
}
