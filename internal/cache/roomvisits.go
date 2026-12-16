package cache

import (
	"fmt"
	"time"
)

// RecordRoomVisit upserts the (workspace_id, room_id) row to the
// current unix timestamp. Used by the App when the user navigates to a
// room so the Ctrl+T finder can order entries by recency.
func (db *DB) RecordRoomVisit(workspaceID, roomID string) error {
	now := time.Now().Unix()
	_, err := db.conn.Exec(`
		INSERT INTO room_visits (workspace_id, room_id, last_visited)
		VALUES (?, ?, ?)
		ON CONFLICT(workspace_id, room_id)
		DO UPDATE SET last_visited = excluded.last_visited`,
		workspaceID, roomID, now,
	)
	if err != nil {
		return fmt.Errorf("recording room visit: %w", err)
	}
	return nil
}

// GetRoomVisits returns a map of room_id -> last_visited (unix
// seconds) for the given workspace. Used at workspace-connect time to
// seed the in-memory map that the room finder consults for sorting.
func (db *DB) GetRoomVisits(workspaceID string) (map[string]int64, error) {
	// A Grid shared DM has one rooms row but can be visited from more
	// than one member workspace. Include the DM's visit regardless of
	// which workspace recorded it, taking the latest; rooms stay
	// workspace-local.
	rows, err := db.conn.Query(`
		SELECT v.room_id, MAX(v.last_visited)
		FROM room_visits v
		LEFT JOIN rooms c ON c.id = v.room_id
		WHERE v.workspace_id = ? OR c.type IN ('dm', 'group_dm')
		GROUP BY v.room_id`,
		workspaceID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying room visits: %w", err)
	}
	defer rows.Close()

	out := make(map[string]int64)
	for rows.Next() {
		var roomID string
		var lastVisited int64
		if err := rows.Scan(&roomID, &lastVisited); err != nil {
			return nil, fmt.Errorf("scanning room visit: %w", err)
		}
		out[roomID] = lastVisited
	}
	return out, rows.Err()
}
