package cache

import (
	"sort"
	"testing"
)

func TestUpsertAndListRoomMember(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	if err := db.UpsertRoomMember("T1", "C1", "U1", 100); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertRoomMember("T1", "C1", "U2", 100); err != nil {
		t.Fatal(err)
	}
	got, err := db.ListRoomMembers("T1", "C1")
	if err != nil {
		t.Fatal(err)
	}
	sort.Strings(got)
	if len(got) != 2 || got[0] != "U1" || got[1] != "U2" {
		t.Errorf("ListRoomMembers = %v, want [U1 U2]", got)
	}
}

func TestUpsertRoomMemberIdempotent(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	if err := db.UpsertRoomMember("T1", "C1", "U1", 100); err != nil {
		t.Fatal(err)
	}
	if err := db.UpsertRoomMember("T1", "C1", "U1", 200); err != nil {
		t.Fatalf("re-upsert errored: %v", err)
	}
	got, err := db.ListRoomMembers("T1", "C1")
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 1 {
		t.Errorf("expected single row after re-upsert, got %v", got)
	}
}

func TestDeleteRoomMember(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	_ = db.UpsertRoomMember("T1", "C1", "U1", 100)
	_ = db.UpsertRoomMember("T1", "C1", "U2", 100)
	if err := db.DeleteRoomMember("T1", "C1", "U1"); err != nil {
		t.Fatal(err)
	}
	got, _ := db.ListRoomMembers("T1", "C1")
	if len(got) != 1 || got[0] != "U2" {
		t.Errorf("after delete, got %v, want [U2]", got)
	}
}

func TestDeleteMissingRoomMemberIsNoop(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	if err := db.DeleteRoomMember("T1", "C1", "U_GONE"); err != nil {
		t.Errorf("deleting nonexistent row should be noop, got %v", err)
	}
}

func TestReplaceRoomMembersUpdatesMeta(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	if err := db.ReplaceRoomMembers("T1", "C1", []string{"U1", "U2", "U3"}, 12345); err != nil {
		t.Fatal(err)
	}
	got, _ := db.ListRoomMembers("T1", "C1")
	sort.Strings(got)
	if len(got) != 3 {
		t.Errorf("ListRoomMembers = %v, want 3", got)
	}
	ts, ok, err := db.GetRoomMembershipMeta("T1", "C1")
	if err != nil {
		t.Fatal(err)
	}
	if !ok || ts != 12345 {
		t.Errorf("meta = (%d, %v), want (12345, true)", ts, ok)
	}
}

func TestReplaceRoomMembersReplacesNotAppends(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	_ = db.ReplaceRoomMembers("T1", "C1", []string{"U1", "U2"}, 100)
	_ = db.ReplaceRoomMembers("T1", "C1", []string{"U2", "U3"}, 200)

	got, _ := db.ListRoomMembers("T1", "C1")
	sort.Strings(got)
	if len(got) != 2 || got[0] != "U2" || got[1] != "U3" {
		t.Errorf("ListRoomMembers after replace = %v, want [U2 U3]", got)
	}
	ts, _, _ := db.GetRoomMembershipMeta("T1", "C1")
	if ts != 200 {
		t.Errorf("meta last_full_fetch_at = %d, want 200", ts)
	}
}

func TestGetRoomMembershipMetaMissing(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	_, ok, err := db.GetRoomMembershipMeta("T1", "C_UNKNOWN")
	if err != nil {
		t.Fatal(err)
	}
	if ok {
		t.Error("expected ok=false for missing meta")
	}
}

func TestZeroRoomMembershipMetaPreservesMembers(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	_ = db.ReplaceRoomMembers("T1", "C1", []string{"U1", "U2"}, 12345)
	if err := db.ZeroRoomMembershipMeta("T1", "C1"); err != nil {
		t.Fatal(err)
	}

	// Members preserved.
	got, _ := db.ListRoomMembers("T1", "C1")
	if len(got) != 2 {
		t.Errorf("members lost: %v", got)
	}
	// Meta zeroed.
	ts, ok, _ := db.GetRoomMembershipMeta("T1", "C1")
	if !ok || ts != 0 {
		t.Errorf("meta = (%d, %v), want (0, true)", ts, ok)
	}
}

func TestZeroRoomMembershipMetaMissingIsNoop(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()

	if err := db.ZeroRoomMembershipMeta("T1", "C_NEVER_FETCHED"); err != nil {
		t.Errorf("zeroing nonexistent meta should be noop; got %v", err)
	}
}

func TestRoomMembersScopedByWorkspace(t *testing.T) {
	db := setupDBWithWorkspace(t)
	defer db.Close()
	// Add a second workspace so the FK on rooms would have somewhere to point if we used it.
	_ = db.UpsertWorkspace(Workspace{ID: "T2", Name: "Other"})

	_ = db.UpsertRoomMember("T1", "C1", "U1", 100)
	_ = db.UpsertRoomMember("T2", "C1", "U2", 100)

	got1, _ := db.ListRoomMembers("T1", "C1")
	got2, _ := db.ListRoomMembers("T2", "C1")
	if len(got1) != 1 || got1[0] != "U1" {
		t.Errorf("T1/C1 = %v, want [U1]", got1)
	}
	if len(got2) != 1 || got2[0] != "U2" {
		t.Errorf("T2/C1 = %v, want [U2]", got2)
	}
}
