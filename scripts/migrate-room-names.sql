-- One-time migration: channel/star naming -> room/favourite naming.
-- Usage:
--   cp ~/.local/share/mtx/state.db ~/.local/share/mtx/state.db.bak
--   sqlite3 ~/.local/share/mtx/state.db < scripts/migrate-room-names.sql
-- Safe to inspect first; run against a backup.
BEGIN;

ALTER TABLE channels RENAME TO rooms;
ALTER TABLE rooms RENAME COLUMN channel_id TO room_id;
ALTER TABLE rooms RENAME COLUMN is_starred TO is_favourite;

ALTER TABLE channel_members RENAME TO room_members;
ALTER TABLE room_members RENAME COLUMN channel_id TO room_id;

ALTER TABLE channel_membership_meta RENAME TO room_membership_meta;
ALTER TABLE room_membership_meta RENAME COLUMN channel_id TO room_id;

ALTER TABLE channel_visits RENAME TO room_visits;
ALTER TABLE room_visits RENAME COLUMN channel_id TO room_id;

ALTER TABLE messages RENAME COLUMN channel_id TO room_id;
ALTER TABLE drafts RENAME COLUMN channel_id TO room_id;
ALTER TABLE pending_sends RENAME COLUMN channel_id TO room_id;
ALTER TABLE dismissed_prompts RENAME COLUMN channel_id TO room_id;
ALTER TABLE thread_subscriptions RENAME COLUMN channel_id TO room_id;

UPDATE rooms SET type = 'room' WHERE type = 'channel';

DROP INDEX IF EXISTS idx_channels_workspace;
CREATE INDEX IF NOT EXISTS idx_rooms_workspace ON rooms(workspace_id);
DROP INDEX IF EXISTS idx_messages_channel;
CREATE INDEX IF NOT EXISTS idx_messages_room ON messages(room_id);
DROP INDEX IF EXISTS idx_channel_visits_recent;
CREATE INDEX IF NOT EXISTS idx_room_visits_recent ON room_visits(user_id, last_visited DESC);

COMMIT;
