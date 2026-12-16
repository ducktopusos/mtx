package ui

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
	"mtx/internal/core"
	"mtx/internal/ids"
	"mtx/internal/ui/sidebar"
	"mtx/internal/ui/wintree"
)

func newWideTestApp(t *testing.T) *App {
	t.Helper()
	return newTestApp(t, withSize(200, 50))
}

// sidebarSplitApp returns an app with window 1 on C1 (general) and
// window 2 (focused) on C2 (ops), the sidebar also holding C3 (random).
func sidebarSplitApp(t *testing.T) (*App, wintree.LeafID) {
	t.Helper()
	a := newTestApp(t, withSize(200, 50), withRooms(
		sidebar.RoomItem{ID: "C1", Name: "general", Type: "room"},
		sidebar.RoomItem{ID: "C2", Name: "ops", Type: "room"},
		sidebar.RoomItem{ID: "C3", Name: "random", Type: "room"},
	))
	a.sidebar.ToggleCollapse("Rooms")

	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	w1 := a.focusedWin
	_ = a.splitWindow(wintree.SplitSideBySide)
	_, _ = a.Update(RoomSelectedMsg{ID: "C2", Name: "ops", Type: "room"})
	return a, w1
}

func TestFocusWindow_SidebarCursorFollowsFromTheRoomLeft(t *testing.T) {
	a, w1 := sidebarSplitApp(t)
	a.sidebar.SelectByID("C2")

	_ = a.focusWindow(w1)

	if got := a.sidebar.SelectedID(); got != "C1" {
		t.Fatalf("sidebar cursor = %q, want C1, the newly focused window's room", got)
	}
}

func TestFocusWindow_SidebarCursorStaysElsewhere(t *testing.T) {
	a, w1 := sidebarSplitApp(t)
	a.sidebar.SelectByID("C3")

	_ = a.focusWindow(w1)

	if got := a.sidebar.SelectedID(); got != "C3" {
		t.Fatalf("sidebar cursor = %q, want C3, where the user left it", got)
	}
}

func TestFocusWindow_MovesSidebarActiveMarker(t *testing.T) {
	a, w1 := sidebarSplitApp(t)

	_ = a.focusWindow(w1)
	a.sidebar.SelectByID("C3")

	var barred []string
	for _, line := range strings.Split(ansi.Strip(a.sidebar.View(20, 30)), "\n") {
		if strings.Contains(line, "▌") {
			barred = append(barred, strings.TrimSpace(line))
		}
	}

	if len(barred) != 2 || !strings.Contains(barred[0], "general") || !strings.Contains(barred[1], "random") {
		t.Fatalf("rows with a bar = %q, want the focused window's general and the cursor's random", barred)
	}
}

func TestSplitWindow_CreatesAndFocusesNewWindow(t *testing.T) {
	a := newWideTestApp(t)
	if cmd := a.splitWindow(wintree.SplitSideBySide); cmd != nil {
		t.Fatal("successful split should not toast")
	}
	if a.wins.Len() != 2 {
		t.Fatalf("Len = %d, want 2", a.wins.Len())
	}
	if got := a.wins.Leaves(); a.focusedWin != got[1] {
		t.Fatalf("focusedWin = %v, want new window %v", a.focusedWin, got[1])
	}
	if a.focusedPanel != PanelMessages {
		t.Fatalf("focusedPanel = %v, want PanelMessages", a.focusedPanel)
	}
}

func TestSplitWindow_NoRoomToasts(t *testing.T) {
	a := NewApp()
	a.width = 60 // messages region too narrow for two columns
	a.height = 50
	cmd := a.splitWindow(wintree.SplitSideBySide)
	if cmd == nil {
		t.Fatal("expected toast-clear cmd")
	}
	if a.wins.Len() != 1 {
		t.Fatalf("Len = %d, want 1 (split refused)", a.wins.Len())
	}
	if out := a.statusbar.View(120); !strings.Contains(out, "Not enough room") {
		t.Fatalf("expected 'Not enough room' toast:\n%s", out)
	}
}

func TestCloseWindow_LastWindowToasts(t *testing.T) {
	a := newWideTestApp(t)
	cmd := a.closeWindow()
	if cmd == nil {
		t.Fatal("expected toast-clear cmd")
	}
	if out := a.statusbar.View(120); !strings.Contains(out, "Cannot close last window") {
		t.Fatalf("expected 'Cannot close last window' toast:\n%s", out)
	}
}

func TestCloseWindow_FocusFallsToNeighbor(t *testing.T) {
	a := newWideTestApp(t)
	first := a.focusedWin
	_ = a.splitWindow(wintree.SplitSideBySide)
	_ = a.closeWindow()
	if a.wins.Len() != 1 {
		t.Fatalf("Len = %d, want 1", a.wins.Len())
	}
	if a.focusedWin != first {
		t.Fatalf("focusedWin = %v, want %v", a.focusedWin, first)
	}
}

func TestRoomSelected_UpdatesFocusedWindowRoom(t *testing.T) {
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C9", Name: "incidents", Type: "room"})
	ch, ok := a.wins.Room(a.focusedWin)
	if !ok || ch.ID != "C9" || ch.Name != "incidents" {
		t.Fatalf("focused window room = %+v, want C9/incidents", ch)
	}
}

// composeDisabled is per-active-room state, not per-window; a window
// focus switch must not leak an app DM's disabled compose into an
// unrelated window's normal room, and must restore it when focus
// returns to the app DM.
func TestFocusWindow_ComposeDisabledDoesNotLeakAcrossWindows(t *testing.T) {
	a := newWideTestApp(t)
	setRoomFuncsForTest(a, core.RoomServiceFuncs{
		MessagingCapability: func(roomID ids.RoomID) core.Cmd {
			return func() core.Msg {
				return RoomMessagingCapabilityMsg{RoomID: string(roomID), CanSend: false}
			}
		},
	})

	a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	first := a.focusedWin

	_ = a.splitWindow(wintree.SplitSideBySide)
	second := a.focusedWin
	_, cmd := a.Update(RoomSelectedMsg{ID: "D1", Name: "some-bot", Type: "app"})
	for _, msg := range drainCmd(cmd) {
		a.Update(msg)
	}
	if !a.composeDisabled {
		t.Fatal("test setup: expected composeDisabled after selecting an unsendable app DM")
	}

	for _, msg := range drainCmd(a.focusWindow(first)) {
		a.Update(msg)
	}
	if a.composeDisabled {
		t.Error("composeDisabled leaked into window 1's normal room after a focus switch")
	}

	for _, msg := range drainCmd(a.focusWindow(second)) {
		a.Update(msg)
	}
	if !a.composeDisabled {
		t.Error("composeDisabled not restored after refocusing the app-DM window")
	}
}

func TestWorkspaceSwitch_ResetsWindowTree(t *testing.T) {
	a := newWideTestApp(t)
	_, _ = a.Update(RoomSelectedMsg{ID: "C1", Name: "general", Type: "room"})
	_ = a.splitWindow(wintree.SplitSideBySide)
	if a.wins.Len() != 2 {
		t.Fatalf("Len = %d, want 2", a.wins.Len())
	}
	// Simulate a workspace switch with the minimal msg the reducer
	// accepts (nil Rooms takes the empty-workspace branch; all
	// other nil slices/maps are tolerated — see app_test.go's
	// TestApp_WorkspaceSwitchResetsView).
	_, _ = a.Update(WorkspaceSwitchedMsg{TeamID: "T2", TeamName: "Other", Rooms: nil})
	if a.wins.Len() != 1 {
		t.Fatalf("Len = %d, want 1 (tree must reset on workspace switch)", a.wins.Len())
	}
	if ch, _ := a.wins.Room(a.focusedWin); ch.ID != "" {
		t.Fatalf("root window room = %+v, want empty after reset", ch)
	}
}

func TestCommands_SpVspQOnly(t *testing.T) {
	a := newWideTestApp(t)
	_ = executeCommand(a, "vsp")
	if a.wins.Len() != 2 {
		t.Fatalf("after :vsp Len = %d, want 2", a.wins.Len())
	}
	_ = executeCommand(a, "sp")
	if a.wins.Len() != 3 {
		t.Fatalf("after :sp Len = %d, want 3", a.wins.Len())
	}
	_ = executeCommand(a, "q")
	if a.wins.Len() != 2 {
		t.Fatalf("after :q Len = %d, want 2", a.wins.Len())
	}
	_ = executeCommand(a, "only")
	if a.wins.Len() != 1 {
		t.Fatalf("after :only Len = %d, want 1", a.wins.Len())
	}
	_ = executeCommand(a, "vsp")
	_ = executeCommand(a, "only")
	if a.wins.Len() != 1 {
		t.Fatalf("after :only Len = %d, want 1", a.wins.Len())
	}
}
