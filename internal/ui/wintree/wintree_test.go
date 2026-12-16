package wintree

import (
	"reflect"
	"testing"
)

func TestNew_SingleLeaf(t *testing.T) {
	tr, id := New(Room{ID: "C1", Name: "general", Type: "room"})
	if got := tr.Leaves(); !reflect.DeepEqual(got, []LeafID{id}) {
		t.Fatalf("Leaves() = %v, want [%v]", got, id)
	}
	if tr.Len() != 1 {
		t.Fatalf("Len() = %d, want 1", tr.Len())
	}
	ch, ok := tr.Room(id)
	if !ok || ch.Name != "general" {
		t.Fatalf("Room(%v) = %+v, %v", id, ch, ok)
	}
}

func TestSetRoom(t *testing.T) {
	tr, id := New(Room{ID: "C1", Name: "general"})
	if !tr.SetRoom(id, Room{ID: "C2", Name: "ops"}) {
		t.Fatal("SetRoom returned false for existing leaf")
	}
	if ch, _ := tr.Room(id); ch.ID != "C2" {
		t.Fatalf("room = %+v, want C2", ch)
	}
	if tr.SetRoom(LeafID(999), Room{}) {
		t.Fatal("SetRoom should return false for unknown leaf")
	}
}

func TestComputeRects_SingleWindowFillsBounds(t *testing.T) {
	tr, id := New(Room{})
	bounds := Rect{X: 0, Y: 0, W: 120, H: 40}
	rects := tr.ComputeRects(bounds)
	if rects[id] != bounds {
		t.Fatalf("rect = %+v, want %+v", rects[id], bounds)
	}
}
