package core

// IsSystemNoticeSubtype reports whether subtype is a system message
// (join/leave or similar notice) as opposed to an authored chat message.
func IsSystemNoticeSubtype(subtype string) bool {
	switch subtype {
	case "channel_join", "channel_leave", "group_join", "group_leave",
		"tabbed_canvas_updated", "display_name_change", "room_create", "room_name", "room_topic":
		return true
	}
	return false
}
