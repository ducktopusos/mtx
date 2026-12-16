package compose

import (
	"testing"

	"mtx/internal/core"
	"mtx/internal/ui/styles"
)

// A theme change pushed through RefreshStyles must reach the room
// picker popup, and a fresh composer must already be themed.
func TestRefreshStylesReachesRoomPicker(t *testing.T) {
	t.Cleanup(func() { styles.Apply("dark", core.Theme{}) })
	styles.Apply("dark", core.Theme{})

	m := New("general")
	m.SetRooms(chans())
	m.roomActive = true
	m.roomPicker.Open()

	before := m.RoomPickerView(40)
	if before == "" {
		t.Fatal("expected a rendered popup")
	}

	styles.Apply("light", core.Theme{})
	if got := m.RoomPickerView(40); got != before {
		t.Fatal("popup changed before RefreshStyles pushed the new theme")
	}
	m.RefreshStyles()
	if got := m.RoomPickerView(40); got == before {
		t.Fatal("RefreshStyles did not reach the room picker")
	}
}
