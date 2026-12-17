package cache

import (
	"database/sql"
	"fmt"
)

type Room struct {
	ID          string
	WorkspaceID string
	Name        string
	Type        string // room, dm, group_dm, private
	Topic       string
	IsMember    bool
	IsFavourite bool
	UpdatedAt   int64
}

func (db *DB) UpsertRoom(ch Room) error {
	_, err := db.conn.Exec(`
		INSERT INTO rooms (id, workspace_id, name, type, topic, is_member, is_favourite, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name,
			type=excluded.type,
			topic=excluded.topic,
			is_member=excluded.is_member,
			is_favourite=excluded.is_favourite,
			updated_at=excluded.updated_at
	`, ch.ID, ch.WorkspaceID, ch.Name, ch.Type, ch.Topic,
		boolToInt(ch.IsMember), boolToInt(ch.IsFavourite), ch.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upserting room: %w", err)
	}
	return nil
}

// UpsertRoomMetadata caches a conversations.info result without changing an
// existing row's membership or star. A workspace never rewrites another's row.
func (db *DB) UpsertRoomMetadata(ch Room) error {
	_, err := db.conn.Exec(`
		INSERT INTO rooms (id, workspace_id, name, type, topic, is_member, updated_at)
		VALUES (?, ?, ?, ?, ?, ?, ?)
		ON CONFLICT(id) DO UPDATE SET
			name=excluded.name,
			type=excluded.type,
			topic=excluded.topic,
			updated_at=excluded.updated_at
		WHERE rooms.workspace_id = excluded.workspace_id
	`, ch.ID, ch.WorkspaceID, ch.Name, ch.Type, ch.Topic,
		boolToInt(ch.IsMember), ch.UpdatedAt)
	if err != nil {
		return fmt.Errorf("upserting room metadata: %w", err)
	}
	return nil
}

func (db *DB) GetRoom(id string) (Room, error) {
	var ch Room
	var isMember, isFavourite int
	err := db.conn.QueryRow(`
		SELECT id, workspace_id, name, type, topic, is_member, is_favourite, updated_at
		FROM rooms WHERE id = ?
	`, id).Scan(&ch.ID, &ch.WorkspaceID, &ch.Name, &ch.Type, &ch.Topic,
		&isMember, &isFavourite, &ch.UpdatedAt)
	if err != nil {
		return ch, fmt.Errorf("getting room: %w", err)
	}
	ch.IsMember = isMember == 1
	ch.IsFavourite = isFavourite == 1
	return ch, nil
}

// SetRoomFavourite caches a favourite change Matrix accepted, without
// rewriting anything else on the row. Implemented as an UPDATE so it
// only touches an existing row; the star call's caller has the
// conversation in the sidebar, so the row exists. Returns false when
// no row matched, so the caller can log rather than silently lose the
// state.
func (db *DB) SetRoomFavourite(workspaceID, roomID string, favourite bool) (bool, error) {
	res, err := db.conn.Exec(`
		UPDATE rooms SET is_favourite = ? WHERE id = ? AND workspace_id = ?
	`, boolToInt(favourite), roomID, workspaceID)
	if err != nil {
		return false, fmt.Errorf("setting favourite state: %w", err)
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, fmt.Errorf("setting favourite state: rows affected: %w", err)
	}
	return n > 0, nil
}

func (db *DB) ListRooms(workspaceID string, membersOnly bool) ([]Room, error) {
	query := `
		SELECT id, workspace_id, name, type, topic, is_member, is_favourite, updated_at
		FROM rooms WHERE workspace_id = ?`
	args := []any{workspaceID}

	if membersOnly {
		query += " AND is_member = 1"
	}
	query += " ORDER BY name"

	rows, err := db.conn.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("listing rooms: %w", err)
	}
	defer rows.Close()

	var rooms []Room
	for rows.Next() {
		var ch Room
		var isMember, isFavourite int
		if err := rows.Scan(&ch.ID, &ch.WorkspaceID, &ch.Name, &ch.Type, &ch.Topic,
			&isMember, &isFavourite, &ch.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scanning room: %w", err)
		}
		ch.IsMember = isMember == 1
		ch.IsFavourite = isFavourite == 1
		rooms = append(rooms, ch)
	}
	return rooms, rows.Err()
}

// SetRoomSyncedAt stores the unix timestamp (seconds) at which the
// room's message cache was last authoritatively replaced from the
// network. Implemented as an UPDATE so it only touches existing rows;
// callers must have UpsertRoom'd the room first, otherwise this
// is a silent no-op (rows-affected is not checked).
func (db *DB) SetRoomSyncedAt(roomID string, unixSec int64) error {
	_, err := db.conn.Exec(`UPDATE rooms SET synced_at = ? WHERE id = ?`, unixSec, roomID)
	if err != nil {
		return fmt.Errorf("setting room synced_at: %w", err)
	}
	return nil
}

// MarkRoomsStale zeroes synced_at for every room in the
// workspace except keepRoomID, so each one refetches the next time
// it is opened.
//
// This is what makes reconnect cost a constant number of requests. mtx
// used to answer a reconnect by fetching conversations.history for
// every room it had ever cached — 288 calls in one measured
// three-minute session, 250 of them (86%) returning zero messages —
// and it ran from OnConnect, so every laptop sleep, wifi change and VPN
// flap replayed the whole sweep. Marking the cache stale defers that
// work to the moment a room is actually looked at, where it is one
// request the user is waiting for rather than hundreds nobody asked
// for.
//
// keepRoomID is normally the room on screen, which the caller
// has just refreshed for real; pass "" when there is none. Zero is the
// same value GetRoomSyncedAt returns for a room it has never
// seen, so readers need no new state to understand it.
func (db *DB) MarkRoomsStale(workspaceID, keepRoomID string) error {
	_, err := db.conn.Exec(
		`UPDATE rooms SET synced_at = 0 WHERE workspace_id = ? AND id != ?`,
		workspaceID, keepRoomID,
	)
	if err != nil {
		return fmt.Errorf("marking rooms stale: %w", err)
	}
	return nil
}

// GetRoomSyncedAt returns the unix timestamp recorded by
// SetRoomSyncedAt, or 0 if the room row is missing or the column
// was never set. The zero return doubles as the "never synced" signal
// the UI layer uses to fall into the spinner-only display tier.
func (db *DB) GetRoomSyncedAt(roomID string) int64 {
	var syncedAt int64
	err := db.conn.QueryRow(`SELECT synced_at FROM rooms WHERE id = ?`, roomID).Scan(&syncedAt)
	if err != nil {
		return 0
	}
	return syncedAt
}

// SetRoomLatestSyncedTS stores a Matrix message timestamp (string
// form, e.g. "1700000000.000123") that represents the watermark of
// "we have no gaps in this room above this ts." Unlike synced_at,
// this is a Matrix-domain value, not a wall-clock timestamp.
//
// Implemented as an UPDATE so it only touches existing rows; callers
// must have UpsertRoom'd the room first. Rows-affected is not
// checked — a missing row is a silent no-op, matching the established
// pattern in SetRoomSyncedAt.
func (db *DB) SetRoomLatestSyncedTS(roomID, ts string) error {
	_, err := db.conn.Exec(
		`UPDATE rooms SET latest_synced_ts = ? WHERE id = ?`,
		ts, roomID,
	)
	if err != nil {
		return fmt.Errorf("setting room latest_synced_ts: %w", err)
	}
	return nil
}

// GetRoomLatestSyncedTS returns the watermark set by
// SetRoomLatestSyncedTS, or "" if the room row is missing or the
// column was never written. The empty return doubles as the
// "no prior sync" signal that backfill uses to decide between
// pagination from a known cursor vs. a one-shot "fetch latest page"
// request.
func (db *DB) GetRoomLatestSyncedTS(roomID string) string {
	var ts string
	err := db.conn.QueryRow(
		`SELECT latest_synced_ts FROM rooms WHERE id = ?`,
		roomID,
	).Scan(&ts)
	if err != nil {
		return ""
	}
	return ts
}

// AdvanceRoomLatestSyncedTS sets latest_synced_ts to ts only if ts
// is lexicographically greater than the current value. Matrix ts
// strings (e.g., "1700000000.123456") sort lexicographically the same
// way they sort numerically when both are normalized to the same
// decimal width, which Matrix always emits, so string compare is safe.
//
// This is the operation real-time WS message handlers should use: a
// WS-delivered message is always newer than any prior WS-delivered
// message on the same connection, but during reconnect or a race we
// may briefly process an event with ts older than our recorded
// watermark (e.g., a delayed thread reply that we already backfilled).
// In that case we must NOT regress the watermark.
//
// Returns the resulting watermark (either the new ts or the
// pre-existing value) and any error from the database. A missing row
// behaves as if the watermark was empty: the new ts is written.
func (db *DB) AdvanceRoomLatestSyncedTS(roomID, ts string) (string, error) {
	if ts == "" {
		return db.GetRoomLatestSyncedTS(roomID), nil
	}
	// UPDATE ... WHERE ts > existing returns rows-affected=0 if the
	// proposed ts is not strictly greater; that is the no-regress case.
	_, err := db.conn.Exec(
		`UPDATE rooms
		 SET latest_synced_ts = ?
		 WHERE id = ? AND ? > latest_synced_ts`,
		ts, roomID, ts,
	)
	if err != nil {
		return "", fmt.Errorf("advancing room latest_synced_ts: %w", err)
	}
	return db.GetRoomLatestSyncedTS(roomID), nil
}

// MaxMessageTSForRoom returns the highest message ts stored for
// the given room, or "" if the room has no cached messages.
// Used by GetRoomWatermark as the fallback when latest_synced_ts
// has never been written (i.e., this is a pre-migration room whose
// cache predates the latest_synced_ts column).
//
// The query uses idx_messages_room(room_id, ts) and is a
// straight index lookup — it does not scan the table.
func (db *DB) MaxMessageTSForRoom(roomID string) (string, error) {
	var ts sql.NullString
	err := db.conn.QueryRow(
		`SELECT MAX(ts) FROM messages WHERE room_id = ?`,
		roomID,
	).Scan(&ts)
	if err != nil {
		return "", fmt.Errorf("max message ts: %w", err)
	}
	if !ts.Valid {
		return "", nil
	}
	return ts.String, nil
}

// GetRoomWatermark returns the per-room sync watermark used by
// the reconnect backfill. It prefers the explicit latest_synced_ts
// column (set by real-time WS handlers and completed backfill batches)
// and falls back to MAX(ts) FROM messages for rooms whose cache
// predates the latest_synced_ts migration. Returns "" only if both
// sources are empty, which means "no prior sync — fetch the latest
// page only."
func (db *DB) GetRoomWatermark(roomID string) (string, error) {
	if v := db.GetRoomLatestSyncedTS(roomID); v != "" {
		return v, nil
	}
	return db.MaxMessageTSForRoom(roomID)
}

func boolToInt(b bool) int {
	if b {
		return 1
	}
	return 0
}
