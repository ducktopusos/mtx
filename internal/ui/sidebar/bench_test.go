package sidebar

import (
	"fmt"
	"testing"
)

// BenchmarkViewScroll simulates rapid j/k scrolling through the room list
// where only m.selected changes between View() calls.
func BenchmarkViewScroll(b *testing.B) {
	rooms := make([]RoomItem, 100)
	for i := range rooms {
		rooms[i] = RoomItem{
			ID:   fmt.Sprintf("C%d", i),
			Name: fmt.Sprintf("room-%d", i),
			Type: "room",
		}
		if i%10 == 0 {
			rooms[i].Type = "dm"
			rooms[i].Presence = "active"
			rooms[i].DMUserID = fmt.Sprintf("U%d", i)
		}
	}
	m := New(rooms)

	// Prime cache.
	_ = m.View(40, 30)

	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if i%2 == 0 {
			m.MoveDown()
		} else {
			m.MoveUp()
		}
		_ = m.View(40, 30)
	}
}
