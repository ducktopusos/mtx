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

func TestFavouriteRoomsPersistAndLoad(t *testing.T) {
	ctx := context.Background()
	b, err := Open(filepath.Join(t.TempDir(), "matrix.db"), []byte("0123456789abcdef0123456789abcdef"), zerolog.Nop())
	if err != nil {
		t.Fatal(err)
	}
	defer b.cli.DB.Close()

	if err := b.ensureFavouritesTable(ctx); err != nil {
		t.Fatal(err)
	}
	if _, err := b.cli.DB.Exec(ctx, `INSERT OR IGNORE INTO mtx_favourite (room_id) VALUES (?)`, "!r:example.com"); err != nil {
		t.Fatal(err)
	}
	if err := b.loadFavourites(ctx); err != nil {
		t.Fatal(err)
	}

	if !b.isFavourite(id.RoomID("!r:example.com")) {
		t.Fatal("expected room to be favourite")
	}
	if b.isFavourite(id.RoomID("!other:example.com")) {
		t.Fatal("expected room to not be favourite")
	}

	name := "general"
	room := &database.Room{ID: id.RoomID("!r:example.com"), Name: &name}
	item, ok := b.roomItem(room)
	if !ok {
		t.Fatal("expected room item")
	}
	if !item.IsFavourite {
		t.Fatal("expected room item to be favourite")
	}
}
