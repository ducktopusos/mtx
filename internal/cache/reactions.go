package cache

import (
	"encoding/json"
	"fmt"
)

type ReactionRow struct {
	Emoji   string
	UserIDs []string
	Count   int
}

func (db *DB) UpsertReaction(messageTS, roomID, emoji string, userIDs []string, count int) error {
	userIDsJSON, err := json.Marshal(userIDs)
	if err != nil {
		return fmt.Errorf("marshal user_ids: %w", err)
	}

	_, err = db.conn.Exec(`
		INSERT INTO reactions (message_ts, room_id, emoji, user_ids, count)
		VALUES (?, ?, ?, ?, ?)
		ON CONFLICT(message_ts, room_id, emoji)
		DO UPDATE SET user_ids = excluded.user_ids, count = excluded.count`,
		messageTS, roomID, emoji, string(userIDsJSON), count,
	)
	if err != nil {
		return fmt.Errorf("upserting reaction: %w", err)
	}
	return nil
}

func (db *DB) GetReactions(messageTS, roomID string) ([]ReactionRow, error) {
	rows, err := db.conn.Query(`
		SELECT emoji, user_ids, count
		FROM reactions
		WHERE message_ts = ? AND room_id = ?`,
		messageTS, roomID,
	)
	if err != nil {
		return nil, fmt.Errorf("querying reactions: %w", err)
	}
	defer rows.Close()

	var result []ReactionRow
	for rows.Next() {
		var r ReactionRow
		var userIDsJSON string
		if err := rows.Scan(&r.Emoji, &userIDsJSON, &r.Count); err != nil {
			return nil, fmt.Errorf("scanning reaction row: %w", err)
		}
		if err := json.Unmarshal([]byte(userIDsJSON), &r.UserIDs); err != nil {
			return nil, fmt.Errorf("unmarshal user_ids: %w", err)
		}
		result = append(result, r)
	}
	return result, rows.Err()
}

func (db *DB) DeleteReaction(messageTS, roomID, emoji string) error {
	_, err := db.conn.Exec(`
		DELETE FROM reactions
		WHERE message_ts = ? AND room_id = ? AND emoji = ?`,
		messageTS, roomID, emoji,
	)
	if err != nil {
		return fmt.Errorf("deleting reaction: %w", err)
	}
	return nil
}
