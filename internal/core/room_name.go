package core

import (
	"strings"

	"mtx/internal/text"
)

// RoomNameMatcher returns the test for "is this conversation the
// room the user named": a leading "#" on name is ignored, the compare
// is case- and accent-insensitive, and only rooms and private rooms
// match (a DM named the same is not a room). A name that is empty
// once "#" is dropped matches nothing. /open, /join and the
// per-workspace default_room all resolve a typed name with it.
func RoomNameMatcher(name string) func(convType, convName string) bool {
	want := text.Fold(strings.TrimPrefix(name, "#"))
	return func(convType, convName string) bool {
		return want != "" && (convType == "room" || convType == "channel" || convType == "private") && text.Fold(convName) == want
	}
}
