package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"

)

func TestStacked_WindowSplitWithThreadInFront(t *testing.T) {
	a := stackedApp(t, 150)
	updateAndRender(t, a, keyMod(tea.KeyEnter, tea.ModAlt))
	assertFront(t, a, false, true)

	bands := *a.layout
	gotBounds := a.windowBounds()
	if gotBounds.W <= 0 || gotBounds.H != 29 {
		t.Errorf("windowBounds = %+v, want positive width and H=29", gotBounds)
	}
	if *a.layout != bands {
		t.Errorf("windowBounds overwrote the hit-test bands: %+v → %+v", bands, *a.layout)
	}

	pressCtrlW(a)
	_ = press(a, 'v')
	if a.wins.Len() != 2 {
		t.Fatalf("ctrl+w v with the thread in front: %d windows, want 2", a.wins.Len())
	}
	if a.focusedPanel != PanelMessages || !a.threadVisible {
		t.Fatalf("after split: focus=%v threadVisible=%v, want channel focused, thread open", a.focusedPanel, a.threadVisible)
	}
	_ = a.View()
	assertFront(t, a, true, false)
}

func TestStacked_MouseRoutesToThePaneInFront(t *testing.T) {
	a := stackedApp(t, 120)
	updateAndRender(t, a, keyMod(tea.KeyEnter, tea.ModAlt))
	updateAndRender(t, a, keyCode(tea.KeyTab)) // thread → sidebar; thread stays in front
	assertFront(t, a, false, true)

	x, y := a.layout.sidebarEnd+5, 4
	if panel, px, py, ok := a.panelAt(x, y); !ok || panel != PanelThread || px != 4 || py != 3 {
		t.Fatalf("panelAt(%d,%d) = %v,%d,%d,%v; want PanelThread,4,3,true", x, y, panel, px, py, ok)
	}

	msgVer := a.messagepane.Version()
	updateAndRender(t, a, tea.MouseWheelMsg{X: x, Y: y, Button: tea.MouseWheelUp})
	if a.messagepane.Version() != msgVer {
		t.Error("a wheel over the thread scrolled the hidden channel pane")
	}

	updateAndRender(t, a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.focusedPanel != PanelThread {
		t.Fatalf("click over the thread focused %v, want PanelThread", a.focusedPanel)
	}

	updateAndRender(t, a, keyMod(tea.KeyTab, tea.ModShift)) // thread → channel
	assertFront(t, a, true, false)
	updateAndRender(t, a, tea.MouseClickMsg{X: x, Y: y, Button: tea.MouseLeft})
	if a.focusedPanel != PanelMessages || !a.threadVisible {
		t.Fatalf("click over the channel: focus=%v threadVisible=%v, want channel focused, thread open", a.focusedPanel, a.threadVisible)
	}
}
