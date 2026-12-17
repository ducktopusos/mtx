package sidebar

import (
	"strings"
	"testing"

	"mtx/internal/cache"
	"mtx/internal/ui/messages"
)

func TestSidebarView(t *testing.T) {
	rooms := []RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "random", Type: "room"},
		{ID: "C3", Name: "alice", Type: "dm", Presence: "active"},
	}

	m := New(rooms)
	// The Rooms section starts collapsed by default; expand it so
	// the per-room rows show up in the rendered view.
	m.ToggleCollapse("Rooms")
	view := m.View(20, 25) // height=20, width=25

	if !strings.Contains(view, "general") {
		t.Error("expected 'general' in view")
	}
	if !strings.Contains(view, "random") {
		t.Error("expected 'random' in view")
	}
}

func TestSidebarFilter(t *testing.T) {
	rooms := []RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "random", Type: "room"},
		{ID: "C3", Name: "eng", Type: "room"},
	}

	m := New(rooms)
	m.SetFilter("gen")

	visible := m.VisibleItems()
	if len(visible) != 1 {
		t.Errorf("expected 1 filtered result, got %d", len(visible))
	}
	if visible[0].Name != "general" {
		t.Errorf("expected 'general', got %q", visible[0].Name)
	}

	m.SetFilter("")
	visible = m.VisibleItems()
	if len(visible) != 3 {
		t.Errorf("expected 3 items after clear filter, got %d", len(visible))
	}
}

// A name filter shows matches inside a collapsed section, puts the
// cursor on the first match, and clearing it leaves the cursor there.
func TestSidebarFilterRevealsCollapsedAndKeepsCursor(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room", Section: "Eng"},
		{ID: "C2", Name: "random", Type: "room", Section: "Eng"},
		{ID: "C3", Name: "ops", Type: "room", Section: "Ops"},
	})
	m.ToggleCollapse("Eng")
	m.SetFilter("rand")
	if got := m.SelectedID(); got != "C2" {
		t.Fatalf("cursor on %q, want C2 (a match in a collapsed section)", got)
	}
	m.SetFilter("")
	if len(m.VisibleItems()) != 3 {
		t.Errorf("visible = %d after clearing, want 3", len(m.VisibleItems()))
	}
	if got := m.SelectedID(); got != "C2" {
		t.Errorf("cursor on %q after clearing, want C2 (not the Eng header)", got)
	}
	if !m.IsCollapsed("Eng") {
		t.Error("clearing the filter expanded the section")
	}
	m.SetFilter("op")
	if got := m.SelectedID(); got != "C3" {
		t.Fatalf("cursor on %q, want C3", got)
	}
	m.SetFilter("")
	if got := m.SelectedID(); got != "C3" {
		t.Errorf("cursor on %q after clearing, want C3", got)
	}
}

func TestUpsertItem_AddsNewRoom(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{{ID: "C1", Name: "general", Type: "room"}})

	m.UpsertItem(RoomItem{ID: "G1", Name: "alice, bob", Type: "group_dm"})

	items := m.AllItems()
	if len(items) != 2 {
		t.Fatalf("len(items) = %d, want 2", len(items))
	}
	found := false
	for _, it := range items {
		if it.ID == "G1" && it.Type == "group_dm" {
			found = true
		}
	}
	if !found {
		t.Errorf("G1 not present after upsert: %+v", items)
	}
}

func TestUpsertItem_UpdatesExistingRoom(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{{ID: "G1", Name: "old name", Type: "group_dm"}})

	m.UpsertItem(RoomItem{ID: "G1", Name: "new name", Type: "group_dm"})

	items := m.AllItems()
	if len(items) != 1 {
		t.Fatalf("len(items) = %d, want 1", len(items))
	}
	if items[0].Name != "new name" {
		t.Errorf("Name = %q, want %q", items[0].Name, "new name")
	}
	// Read state (HasUnread, LastReadTS) used to live on RoomItem
	// and needed preservation across upserts because Matrix's mpim_open
	// / im_created / group_joined payloads don't carry it. Those
	// fields are gone now -- the read-state DB is the single source of
	// truth -- so there's nothing for UpsertItem to preserve and
	// nothing to assert here beyond the descriptive-field overwrite
	// above.
}

func TestRender_UnreadDMRow_KeepsBoldAfterPrefixReset(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{
		{ID: "D1", Name: "alice", Type: "dm", Presence: "active"},
	})
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{"D1": {HasUnread: true}}
	})

	out := m.View(20, 40)

	if !strings.Contains(out, "alice") {
		t.Fatalf("output missing room name; got: %q", out)
	}
	aliceIdx := strings.Index(out, "alice")
	prefix := out[:aliceIdx]
	lastResetIdx := strings.LastIndex(prefix, "\x1b[m")
	if lastResetIdx == -1 {
		t.Skip("no mid-label reset found before name; render path changed")
	}
	afterReset := prefix[lastResetIdx:]
	if !strings.Contains(afterReset, "\x1b[1m") {
		t.Errorf("bold attribute not re-emitted after prefix reset for unread DM row\nafterReset=%q", afterReset)
	}
}

func TestRender_ReadDMRow_DoesNotEmitBoldAfterReset(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{
		{ID: "D1", Name: "alice", Type: "dm", Presence: "active"},
	})

	out := m.View(20, 40)
	aliceIdx := strings.Index(out, "alice")
	if aliceIdx < 0 {
		t.Fatalf("output missing room name")
	}
	prefix := out[:aliceIdx]
	lastResetIdx := strings.LastIndex(prefix, "\x1b[m")
	if lastResetIdx == -1 {
		return
	}
	afterReset := prefix[lastResetIdx:]
	if strings.Contains(afterReset, "\x1b[1m") {
		t.Errorf("read DM row unexpectedly emitted bold after reset; afterReset=%q", afterReset)
	}
}

// TestRender_UnreadThreadsRow_KeepsBoldAfterPrefixReset is the Threads-row
// counterpart to TestRender_UnreadDMRow_KeepsBoldAfterPrefixReset. The ⚑
// glyph emits a mid-label ANSI reset; an unread Threads row must re-emit
// \x1b[1m so "Threads" stays bold past the reset.

func TestRender_ReadDMRow_RestoresMutedFgAfterPrefixReset(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{
		{ID: "D1", Name: "alice", Type: "dm", Presence: "active"},
	})
	out := m.View(20, 40)

	aliceIdx := strings.Index(out, "alice")
	if aliceIdx < 0 {
		t.Fatalf("output missing room name; got: %q", out)
	}
	prefix := out[:aliceIdx]
	lastResetIdx := strings.LastIndex(prefix, "\x1b[m")
	if lastResetIdx == -1 {
		t.Skip("no mid-label reset found before name; render path changed")
	}
	afterReset := prefix[lastResetIdx:]

	bright := messages.SidebarFgANSI()
	muted := messages.SidebarMutedFgANSI()
	if bright == muted {
		// Themes where SidebarText == SidebarTextMuted can't exhibit
		// the bug. The default themes have distinct values, so this
		// branch only protects against a degenerate test environment.
		t.Skip("theme has equal SidebarText / SidebarTextMuted; nothing to assert")
	}
	if strings.Contains(afterReset, bright) {
		t.Errorf("read DM row re-injected the BRIGHT SidebarFgANSI after the prefix reset; this is the bug — read DM names render brighter than read room names.\nbright=%q\nafterReset=%q", bright, afterReset)
	}
	if !strings.Contains(afterReset, muted) {
		t.Errorf("read DM row did not re-inject the muted SidebarMutedFgANSI after the prefix reset; the name will render at the terminal-default foreground.\nmuted=%q\nafterReset=%q", muted, afterReset)
	}
}

// TestRender_UnreadDMRow_RestoresBrightFgAfterPrefixReset is the
// positive case for the same fix: unread rows DO want the bright
// SidebarFgANSI re-injected after the prefix reset (matching
// RoomUnread's bright foreground), so the name pops.
func TestRender_UnreadDMRow_RestoresBrightFgAfterPrefixReset(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{
		{ID: "D1", Name: "alice", Type: "dm", Presence: "active"},
	})
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{"D1": {HasUnread: true}}
	})
	out := m.View(20, 40)

	aliceIdx := strings.Index(out, "alice")
	if aliceIdx < 0 {
		t.Fatalf("output missing room name; got: %q", out)
	}
	prefix := out[:aliceIdx]
	lastResetIdx := strings.LastIndex(prefix, "\x1b[m")
	if lastResetIdx == -1 {
		t.Skip("no mid-label reset found before name; render path changed")
	}
	afterReset := prefix[lastResetIdx:]

	bright := messages.SidebarFgANSI()
	muted := messages.SidebarMutedFgANSI()
	if bright == muted {
		t.Skip("theme has equal SidebarText / SidebarTextMuted; nothing to assert")
	}
	if !strings.Contains(afterReset, bright) {
		t.Errorf("unread DM row did not re-inject the bright SidebarFgANSI after the prefix reset; the name will render at the terminal-default foreground.\nbright=%q\nafterReset=%q", bright, afterReset)
	}
	if strings.Contains(afterReset, muted) {
		t.Errorf("unread DM row unexpectedly re-injected the muted foreground after the prefix reset\nmuted=%q\nafterReset=%q", muted, afterReset)
	}
}

// TestRender_ReadGroupDMRow_RestoresMutedFgAfterPrefixReset:
// group DMs use the same styled-prefix pattern as 1:1 DMs (a grey
// PresenceAway-colored "● "), so they hit the same bug. Lock in the
// muted re-inject for them too.
func TestRender_ReadGroupDMRow_RestoresMutedFgAfterPrefixReset(t *testing.T) {
	m := New(nil)
	m.SetItems([]RoomItem{
		{ID: "G1", Name: "design-trio", Type: "group_dm"},
	})
	out := m.View(20, 40)

	idx := strings.Index(out, "design-trio")
	if idx < 0 {
		t.Fatalf("output missing room name; got: %q", out)
	}
	prefix := out[:idx]
	lastResetIdx := strings.LastIndex(prefix, "\x1b[m")
	if lastResetIdx == -1 {
		t.Skip("no mid-label reset found before name; render path changed")
	}
	afterReset := prefix[lastResetIdx:]
	bright := messages.SidebarFgANSI()
	if bright == messages.SidebarMutedFgANSI() {
		t.Skip("theme has equal SidebarText / SidebarTextMuted")
	}
	if strings.Contains(afterReset, bright) {
		t.Errorf("read group_dm re-injected the bright SidebarFgANSI after the prefix reset\nafterReset=%q", afterReset)
	}
}

type fakeProvider struct {
	ready    bool
	sections []SectionMeta
}

func (f *fakeProvider) Ready() bool                          { return f.ready }
func (f *fakeProvider) OrderedMatrixSections() []SectionMeta { return f.sections }

func TestOrderedSections_MatrixMode_HonorsLinkedListOrder(t *testing.T) {
	items := []RoomItem{
		{ID: "C1", Name: "ch1", Type: "room", Section: "B"},
		{ID: "C2", Name: "ch2", Type: "room", Section: "A"},
		{ID: "D1", Name: "u", Type: "dm", Section: "DMS"},
	}
	provider := &fakeProvider{
		ready: true,
		sections: []SectionMeta{
			{ID: "A", Name: "Alerts", Type: "standard"},
			{ID: "B", Name: "Books", Type: "standard"},
			{ID: "DMS", Name: "Direct Messages", Type: "direct_messages"},
		},
	}
	m := New(items)
	m.SetSectionsProvider(provider)
	got := matrixModeNavHeaders(&m)
	want := []string{"A", "B", "DMS"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("[%d] = %q, want %q", i, got[i], w)
		}
	}
}

// An empty standard section keeps its header, except under a name
// filter, where it would be a header with nothing under it.
func TestMatrixMode_FilterHidesEmptyStandardSections(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "ch1", Type: "room", Section: "A"},
		{ID: "C2", Name: "ch2", Type: "room", Section: "B"},
	})
	m.SetSectionsProvider(&fakeProvider{
		ready: true,
		sections: []SectionMeta{
			{ID: "A", Name: "Alerts", Type: "standard"},
			{ID: "B", Name: "Books", Type: "standard"},
		},
	})
	m.SetFilter("ch2")
	if got := matrixModeNavHeaders(&m); len(got) != 1 || got[0] != "B" {
		t.Errorf("headers = %v, want [B]", got)
	}
	m.SetFilter("")
	if got := matrixModeNavHeaders(&m); len(got) != 2 {
		t.Errorf("headers = %v, want both after clearing", got)
	}
}

func TestMatrixMode_UnclaimedItemFallsToTypeDefault(t *testing.T) {
	// Item D1 is type "dm" with no Section; should bucket into the
	// provider's direct_messages-type section.
	items := []RoomItem{
		{ID: "C1", Name: "ch1", Type: "room", Section: "A"},
		{ID: "D1", Name: "u", Type: "dm"}, // no Section
	}
	provider := &fakeProvider{
		ready: true,
		sections: []SectionMeta{
			{ID: "A", Name: "Alerts", Type: "standard"},
			{ID: "DMS", Name: "Direct Messages", Type: "direct_messages"},
		},
	}
	m := New(items)
	m.SetSectionsProvider(provider)
	// Force the DM section open (it defaults to expanded).
	got := matrixModeNavHeaders(&m)
	if len(got) != 2 {
		t.Fatalf("got %v, want both sections present", got)
	}
	// Find the DM and confirm it's bucketed under the DMS section.
	dmIdx := -1
	for i, n := range m.nav {
		if n.kind == navRoom && m.items[m.filtered[n.fi]].ID == "D1" {
			dmIdx = i
			break
		}
	}
	if dmIdx < 0 {
		t.Fatalf("D1 not in nav: %+v", m.nav)
	}
	// Walk backwards to find the most recent header before D1.
	headerBefore := ""
	for i := dmIdx - 1; i >= 0; i-- {
		if m.nav[i].kind == navHeader {
			headerBefore = m.nav[i].header
			break
		}
	}
	if headerBefore != "DMS" {
		t.Errorf("D1 bucketed under %q, want DMS (direct_messages-type fallback)", headerBefore)
	}
}

func TestOrderedSections_ConfigMode_UnchangedWhenNoProvider(t *testing.T) {
	// Regression guard: existing config-glob behavior must be intact.
	items := []RoomItem{
		{ID: "C1", Name: "ch1", Type: "room", Section: "Custom", SectionOrder: 1},
		{ID: "C2", Name: "ch2", Type: "room"},
		{ID: "D1", Name: "u", Type: "dm"},
	}
	m := New(items)
	got := orderedSections(m.items, m.filtered)
	// Custom first, then People, then Rooms.
	want := []string{"Custom", "People", "Rooms"}
	if len(got) != len(want) {
		t.Fatalf("len = %d, want %d (%v)", len(got), len(want), got)
	}
	for i, w := range want {
		if got[i] != w {
			t.Errorf("[%d] = %q, want %q", i, got[i], w)
		}
	}
}

// matrixModeNavHeaders returns the header strings (section IDs in
// Matrix mode) currently in the model's nav list.
func matrixModeNavHeaders(m *Model) []string {
	var out []string
	for _, n := range m.nav {
		if n.kind == navHeader {
			out = append(out, n.header)
		}
	}
	return out
}

func TestSectionHeader_RendersEmojiPrefix(t *testing.T) {
	items := []RoomItem{{ID: "C1", Name: "ch1", Type: "room", Section: "A"}}
	provider := &fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "A", Name: "Alerts", Emoji: "rocket", Type: "standard"}},
	}
	m := New(items)
	m.SetSectionsProvider(provider)
	out := m.View(20, 40)
	if !strings.Contains(out, "Alerts") {
		t.Errorf("missing section name in output:\n%s", out)
	}
	// kyokomi/emoji renders :rocket: as 🚀. If unresolved (unknown
	// shortcode), the raw :rocket: stays. Either is acceptable.
	if !strings.Contains(out, "🚀") && !strings.Contains(out, ":rocket:") {
		t.Errorf("missing emoji prefix in output:\n%s", out)
	}
}

// Matrix sends the stars section with name="" (it's a built-in section,
// not user-named). The sidebar must fall back to a friendly header
// ("Favourites") rather than rendering "(unnamed)".
func TestSectionHeader_StarsSection_FallsBackToFavourites(t *testing.T) {
	items := []RoomItem{{ID: "C1", Name: "ch1", Type: "room", Section: "ST"}}
	provider := &fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "ST", Name: "", Type: "stars"}},
	}
	m := New(items)
	m.SetSectionsProvider(provider)
	out := m.View(20, 40)
	if !strings.Contains(out, "Favourites") {
		t.Errorf("stars section with empty name should fall back to \"Favourite\"; got:\n%s", out)
	}
	if strings.Contains(out, "(unnamed)") {
		t.Errorf("stars section should not render the generic \"(unnamed)\" fallback; got:\n%s", out)
	}
}

func TestCollapseByID_PreservedAcrossRename(t *testing.T) {
	items := []RoomItem{{ID: "C1", Name: "ch1", Type: "room", Section: "A"}}
	p := &fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "A", Name: "Alerts", Type: "standard"}},
	}
	m := New(items)
	m.SetSectionsProvider(p)
	m.ToggleCollapse("A")
	if !m.IsCollapsed("A") {
		t.Fatalf("collapse failed (set on A then queried A in same mode)")
	}
	// Rename: provider returns the same ID with a new name.
	p.sections = []SectionMeta{{ID: "A", Name: "Renamed", Type: "standard"}}
	m.SetSectionsProvider(p) // triggers a rebuild
	if !m.IsCollapsed("A") {
		t.Errorf("collapse state lost after rename (must key by ID, not by displayed name)")
	}
}

func TestCollapseByID_IndependentFromConfigMode(t *testing.T) {
	// Switching back from Matrix mode to config mode should fall through
	// to the name-keyed collapse map; collapseByID entries shouldn't
	// leak into config-mode behavior.
	items := []RoomItem{{ID: "C1", Name: "ch1", Type: "room", Section: "A"}}
	p := &fakeProvider{
		ready:    true,
		sections: []SectionMeta{{ID: "A", Name: "Alerts", Type: "standard"}},
	}
	m := New(items)
	m.SetSectionsProvider(p)
	m.ToggleCollapse("A")      // collapse via ID
	m.SetSectionsProvider(nil) // back to config mode
	// Now "A" is just a string in config mode; whether it's collapsed
	// depends on the name-keyed `collapsed` map (which is the default
	// state set in New). The ID-mode collapse must NOT bleed into
	// config-mode IsCollapsed lookups.
	// In config mode the default Rooms section starts collapsed,
	// but a custom "A" name has not been touched so it should be expanded.
	if m.IsCollapsed("A") {
		t.Errorf("collapse state for ID 'A' bled into config mode")
	}
}

// TestView_RendersDotFromReadStateReader confirms the unread dot
// indicator is driven by the readStateReader callback (the DB),
// not by RoomItem.UnreadCount. C1 has HasUnread=true via the
// reader so its row should render the "●" glyph; C2 has
// HasUnread=false and should not.
func TestView_RendersDotFromReadStateReader(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "general", Type: "room"},
		{ID: "C2", Name: "random", Type: "room"},
	})
	// Rooms section starts collapsed by default; expand so the
	// per-row dots are rendered (the collapsed-header aggregate
	// badge uses a different glyph "•").
	m.ToggleCollapse("Rooms")
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{
			"C1": {HasUnread: true},
			"C2": {HasUnread: false},
		}
	})

	out := m.View(20, 30)
	dotCount := strings.Count(out, "●")
	if dotCount != 1 {
		t.Errorf("expected exactly 1 unread dot, got %d. Output:\n%s", dotCount, out)
	}
}

// TestRebuildFilter_OrdersRoomsWithinSectionByRoomOrder verifies
// that within a section, rooms with an explicit RoomOrder > 0
// sort ahead of un-annotated rooms (alphabetical order), and that
// annotated rooms are themselves sorted by RoomOrder ascending.
// This is the config-mode (use_matrix_sections=false) behavior driven
// by the SectionDef "<pattern>:<N>" suffix syntax.
func TestRebuildFilter_OrdersRoomsWithinSectionByRoomOrder(t *testing.T) {
	// Inserted in deliberately scrambled input order. All in the
	// same custom section "Eng" so the section-rank tie-breaker is
	// what's being tested.
	items := []RoomItem{
		{ID: "C1", Name: "gamma", Type: "room", Section: "Eng", SectionOrder: 1, RoomOrder: 0},
		{ID: "C2", Name: "beta", Type: "room", Section: "Eng", SectionOrder: 1, RoomOrder: 2},
		{ID: "C3", Name: "alpha", Type: "room", Section: "Eng", SectionOrder: 1, RoomOrder: 0},
		{ID: "C4", Name: "delta", Type: "room", Section: "Eng", SectionOrder: 1, RoomOrder: 1},
	}
	m := New(items)

	// Collect IDs in filtered (display) order.
	var got []string
	for _, idx := range m.filtered {
		got = append(got, m.items[idx].ID)
	}

	// Expected: annotated first (C4 order=1, C2 order=2), then
	// un-annotated in alphabetical order (C3, C1).
	want := []string{"C4", "C2", "C3", "C1"}
	if len(got) != len(want) {
		t.Fatalf("filtered len = %d, want %d (got=%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d: got %q, want %q (full=%v)", i, got[i], want[i], got)
		}
	}
}

func TestRebuildFilter_NoRoomOrderSortsAlphabetically(t *testing.T) {
	items := []RoomItem{
		{ID: "C1", Name: "ui_ux", Type: "room", Section: "Eng", SectionOrder: 1},
		{ID: "C2", Name: "Zulu", Type: "room", Section: "Eng", SectionOrder: 1},
		{ID: "C3", Name: "alpha", Type: "private", Section: "Eng", SectionOrder: 1},
		{ID: "C4", Name: "Éclair", Type: "room", Section: "Eng", SectionOrder: 1},
		{ID: "C5", Name: "café", Type: "room", Section: "Eng", SectionOrder: 1},
		{ID: "C6", Name: "cafe", Type: "room", Section: "Eng", SectionOrder: 1},
	}
	m := New(items)
	var got []string
	for _, idx := range m.filtered {
		got = append(got, m.items[idx].ID)
	}
	// Éclair sorts before Zulu; café and cafe retain input order when folded names tie.
	want := []string{"C3", "C5", "C6", "C4", "C1", "C2"}
	if len(got) != len(want) {
		t.Fatalf("filtered len = %d, want %d (got=%v)", len(got), len(want), got)
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("position %d: got %q, want %q", i, got[i], want[i])
		}
	}
}

func TestRebuildFilter_AlphabeticalRoomsPreserveMatrixSectionOrder(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "ui_ux", Type: "room"},
		{ID: "S1", Name: "zebra", Type: "room", Section: "ST"},
		{ID: "C2", Name: "general", Type: "private"},
		{ID: "S2", Name: "support", Type: "room", Section: "ST"},
		{ID: "C3", Name: "announcements", Type: "room"},
	})
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{"C1": {HasUnread: true}}
	})
	m.SetSectionsProvider(&fakeProvider{
		ready: true,
		sections: []SectionMeta{
			{ID: "ST", Name: "Favourites", Type: "stars"},
			{ID: "CH", Name: "Rooms", Type: "rooms"},
		},
	})
	if got := strings.Join(matrixModeNavHeaders(&m), ","); got != "ST,CH" {
		t.Fatalf("section order = %s, want ST,CH", got)
	}
	var got []string
	for _, idx := range m.filtered {
		got = append(got, m.items[idx].ID)
	}
	// Favourite stays first even though its rooms sort after announcements.
	// ui_ux stays last in Rooms despite being unread.
	if order := strings.Join(got, ","); order != "S2,S1,C3,C2,C1" {
		t.Fatalf("room order = %s, want S2,S1,C3,C2,C1", order)
	}
}

// TestView_MutedRoomNoDot confirms that a muted room never
// renders the unread dot even when HasUnread=true. Matrix's contract:
// muted = no notification surface.
func TestView_MutedRoomNoDot(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "noisy", Type: "room", IsMuted: true},
	})
	m.ToggleCollapse("Rooms")
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{"C1": {HasUnread: true}}
	})

	out := m.View(20, 30)
	if strings.Count(out, "●") != 0 {
		t.Errorf("muted room should not show a dot. Output:\n%s", out)
	}
}

// Without a sections provider (config-glob sections), a favourite changes
// the row's flag but not its Section: there is no Favourites group to
// move it into, and the configured section must survive the star.
func TestSetItemFavourite_KeepsConfiguredSectionWithoutProvider(t *testing.T) {
	m := New([]RoomItem{
		{ID: "C1", Name: "alerts", Type: "room", Section: "Ops"},
	})
	if !m.SetItemFavourite("C1", true) {
		t.Fatal("SetItemFavourite did not find C1")
	}
	favourite, section, ok := m.ItemFavouriteState("C1")
	if !ok || !favourite {
		t.Fatalf("C1 state = favourite=%v ok=%v; want favourite", favourite, ok)
	}
	if section != "Ops" {
		t.Fatalf("C1 section = %q after starring; want the configured \"Ops\" untouched", section)
	}
	// ItemFavouriteState/SetItemFavouriteState round-trip: restoring a snapshot
	// puts both fields back.
	if !m.SetItemFavouriteState("C1", false, "Ops") {
		t.Fatal("SetItemFavouriteState did not find C1")
	}
	favourite, section, _ = m.ItemFavouriteState("C1")
	if favourite || section != "Ops" {
		t.Fatalf("C1 state after restore = favourite=%v section=%q; want unfavourited, Ops", favourite, section)
	}
}
