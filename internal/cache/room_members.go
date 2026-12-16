package cache

import (
	"database/sql"
	"errors"
	"fmt"
)

// UpsertRoomMember inserts or updates a single membership row.
// Used by member_joined_room event deltas.
func (db *DB) UpsertRoomMember(workspaceID, roomID, userID string, updatedAt int64) error {
	_, err := db.conn.Exec(`
		INSERT INTO room_members (workspace_id, room_id, user_id, updated_at)
		VALUES (?, ?, ?, ?)
		ON CONFLICT(workspace_id, room_id, user_id) DO UPDATE SET
			updated_at=excluded.updated_at
	`, workspaceID, roomID, userID, updatedAt)
	if err != nil {
		return fmt.Errorf("upserting room member: %w", err)
	}
	return nil
}

// DeleteRoomMember removes a single membership row.
// No-op (no error) if the row doesn't exist.
func (db *DB) DeleteRoomMember(workspaceID, roomID, userID string) error {
	_, err := db.conn.Exec(`
		DELETE FROM room_members
		WHERE workspace_id = ? AND room_id = ? AND user_id = ?
	`, workspaceID, roomID, userID)
	if err != nil {
		return fmt.Errorf("deleting room member: %w", err)
	}
	return nil
}

// ListRoomMembers returns user IDs for a room, in no guaranteed order.
func (db *DB) ListRoomMembers(workspaceID, roomID string) ([]string, error) {
	rows, err := db.conn.Query(`
		SELECT user_id FROM room_members
		WHERE workspace_id = ? AND room_id = ?
	`, workspaceID, roomID)
	if err != nil {
		return nil, fmt.Errorf("listing room members: %w", err)
	}
	defer rows.Close()

	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, fmt.Errorf("scanning room member: %w", err)
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// ReplaceRoomMembers atomically replaces the full member set for a
// room and updates last_full_fetch_at in room_membership_meta.
// Used by the background full-fetch completion path. fetchedAt is a
// Unix second timestamp.
func (db *DB) ReplaceRoomMembers(workspaceID, roomID string, userIDs []string, fetchedAt int64) error {
	tx, err := db.conn.Begin()
	if err != nil {
		return fmt.Errorf("begin replace room members: %w", err)
	}
	defer tx.Rollback() //nolint:errcheck // committed below on success

	if _, err := tx.Exec(`
		DELETE FROM room_members
		WHERE workspace_id = ? AND room_id = ?
	`, workspaceID, roomID); err != nil {
		return fmt.Errorf("clearing room members: %w", err)
	}

	stmt, err := tx.Prepare(`
		INSERT INTO room_members (workspace_id, room_id, user_id, updated_at)
		VALUES (?, ?, ?, ?)
	`)
	if err != nil {
		return fmt.Errorf("prepare insert: %w", err)
	}
	defer stmt.Close()
	for _, uid := range userIDs {
		if _, err := stmt.Exec(workspaceID, roomID, uid, fetchedAt); err != nil {
			return fmt.Errorf("insert room member %s: %w", uid, err)
		}
	}

	if _, err := tx.Exec(`
		INSERT INTO room_membership_meta (workspace_id, room_id, last_full_fetch_at)
		VALUES (?, ?, ?)
		ON CONFLICT(workspace_id, room_id) DO UPDATE SET
			last_full_fetch_at=excluded.last_full_fetch_at
	`, workspaceID, roomID, fetchedAt); err != nil {
		return fmt.Errorf("upserting meta: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit replace room members: %w", err)
	}
	return nil
}

// ZeroRoomMembershipMeta sets last_full_fetch_at to 0 for a
// room without touching the room_members table. Used by
// membership.Manager.ForceStale on websocket reconnect to invalidate
// freshness without wiping the persisted member list.
//
// No-op (no error) if the meta row doesn't exist — there's nothing
// to invalidate, and the next full fetch will create the row.
func (db *DB) ZeroRoomMembershipMeta(workspaceID, roomID string) error {
	_, err := db.conn.Exec(`
		UPDATE room_membership_meta
		SET last_full_fetch_at = 0
		WHERE workspace_id = ? AND room_id = ?
	`, workspaceID, roomID)
	if err != nil {
		return fmt.Errorf("zeroing room membership meta: %w", err)
	}
	return nil
}

// GetRoomMembershipMeta returns last_full_fetch_at for a room.
// ok=false if no row exists (room never fetched).
func (db *DB) GetRoomMembershipMeta(workspaceID, roomID string) (int64, bool, error) {
	var ts int64
	err := db.conn.QueryRow(`
		SELECT last_full_fetch_at FROM room_membership_meta
		WHERE workspace_id = ? AND room_id = ?
	`, workspaceID, roomID).Scan(&ts)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return 0, false, nil
		}
		return 0, false, fmt.Errorf("getting room membership meta: %w", err)
	}
	return ts, true, nil
}
