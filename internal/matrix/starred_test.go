//go:build goolm && sqlite_fts5

package matrix

import (
	"context"
	"path/filepath"
	"testing"

	"github.com/rs/zerolog"
	"go.mau.fi/gomuks/pkg/hicli/database"
	"maunium.net/go/mautrix/id"
)

func TestStarredRoomsPersistAndLoad(t *testing.T) {
	ctx := context.Background()
	b, err := Open(filepath.Join(t.TempDir(), "matrix.db"), []byte("0123456789abcdef0123456789abcdef"), zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	defer b.cli.DB.Close()

	if err := b.ensureStarredTable(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.cli.DB.Exec(ctx, `INSERT OR IGNORE INTO mtx_starred (room_id) VALUES (?)`, "!r:example.com"); err != nil {
		t.Fatal(err)
	}
	if err := b.loadStarred(ctx); err != nil {
		t.Fatal(err)
	}

	if !b.isStarred(id.RoomID("!r:example.com")) {
		t.Fatal("expected room to be starred")
	}
	if b.isStarred(id.RoomID("!other:example.com")) {
		t.Fatal("expected room to not be starred")
	}

	name := "general"
	room := &database.Room{ID: id.RoomID("!r:example.com"), Name: &name}
	item, ok := b.channelItem(room)
	if !ok {
		t.Fatal("expected channel item")
	}
	if !item.IsStarred {
		t.Fatal("expected channel item to be starred")
	}
}
