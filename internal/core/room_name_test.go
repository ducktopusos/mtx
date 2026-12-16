package core

import "testing"

func TestRoomNameMatcher(t *testing.T) {
	m := RoomNameMatcher("#Général")
	for _, tc := range []struct {
		typ, name string
		want      bool
	}{
		{"room", "general", true},
		{"private", "GENERAL", true},
		{"dm", "general", false},
		{"group_dm", "general", false},
		{"room", "general-2", false},
	} {
		if got := m(tc.typ, tc.name); got != tc.want {
			t.Errorf("match(%q, %q) = %v, want %v", tc.typ, tc.name, got, tc.want)
		}
	}
}

// "#" alone, or nothing, is no name: it never matches, not even an
// unnamed row.
func TestRoomNameMatcherEmpty(t *testing.T) {
	for _, name := range []string{"", "#"} {
		if RoomNameMatcher(name)("room", "") {
			t.Errorf("RoomNameMatcher(%q) matched an unnamed room", name)
		}
	}
}
