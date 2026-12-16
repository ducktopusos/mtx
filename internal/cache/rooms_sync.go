package cache

import "fmt"

// RoomSyncRow is a (roomID, synced_at) pair describing what the
// cache holds for a room.
//
// It used to drive the reconnect backfill's per-room
// conversations.history fan-out; that caller is gone (see
// DB.MarkRoomsStale for what replaced it) and this is now a plain
// query with no fan-out semantics attached.
//
// SyncedAt is the unix-second timestamp recorded by
// SetRoomSyncedAt; 0 means the room row is missing or the
// column was never set (treat as "no prior sync — fetch latest page
// only" upstream).
type RoomSyncRow struct {
	RoomID   string
	SyncedAt int64
}

// RoomsWithMessages returns one RoomSyncRow per distinct
// room_id in the messages table for the given workspace. Rooms
// without any cached messages are excluded — they were either never
// visited in mtx or never received a WS message event, so there is
// nothing to "catch up on" via reconnect backfill.
//
// The LEFT JOIN against rooms means messages whose room row
// was never UpsertRoom'd still appear (with SyncedAt=0). This
// happens when WS pushes a message for a room mtx hadn't
// discovered via conversations.list yet.
func (db *DB) RoomsWithMessages(workspaceID string) ([]RoomSyncRow, error) {
	const q = `
SELECT DISTINCT m.room_id, COALESCE(c.synced_at, 0) AS synced_at
FROM messages m
LEFT JOIN rooms c ON c.id = m.room_id
WHERE m.workspace_id = ?
ORDER BY m.room_id
`
	rows, err := db.conn.Query(q, workspaceID)
	if err != nil {
		return nil, fmt.Errorf("listing rooms with messages: %w", err)
	}
	defer rows.Close()

	var out []RoomSyncRow
	for rows.Next() {
		var r RoomSyncRow
		if err := rows.Scan(&r.RoomID, &r.SyncedAt); err != nil {
			return nil, fmt.Errorf("scanning rooms_sync row: %w", err)
		}
		out = append(out, r)
	}
	return out, rows.Err()
}
