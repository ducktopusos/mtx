package compose

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"
	"mtx/internal/bubbles/roompicker"
	"mtx/internal/ui/mentionpicker"
)

func chans() []roompicker.Room {
	return []roompicker.Room{
		{ID: "C111", Name: "general", Type: "room"},
		{ID: "C222", Name: "general-help", Type: "room"},
		{ID: "C333", Name: "engineering", Type: "room"},
		{ID: "C444", Name: "secrets", Type: "private"},
	}
}

func typeText(m Model, s string) Model {
	for _, r := range s {
		var code rune = r
		if r == '\n' {
			code = tea.KeyEnter
		}
		m, _ = m.Update(tea.KeyPressMsg{Code: code, Text: string(r)})
	}
	return m
}

func TestRoomTriggersOnHashAtWordBoundary(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m, _ = m.Update(tea.KeyPressMsg{Code: '#', Text: "#"})
	if !m.IsRoomActive() {
		t.Error("expected room picker to activate after # at start of input")
	}
}

func TestRoomTriggersAfterSpace(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "see ")
	m, _ = m.Update(tea.KeyPressMsg{Code: '#', Text: "#"})
	if !m.IsRoomActive() {
		t.Error("expected room picker to activate after space + #")
	}
}

func TestRoomDoesNotTriggerMidWord(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "issue")
	m, _ = m.Update(tea.KeyPressMsg{Code: '#', Text: "#"})
	if m.IsRoomActive() {
		t.Error("expected room picker NOT to activate inside a word (issue#42)")
	}
}

func TestRoomQueryFilters(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#gen")
	if !m.IsRoomActive() {
		t.Fatal("expected picker active after #gen")
	}
	filtered := m.roomPicker.Filtered()
	if len(filtered) != 2 {
		t.Errorf("expected 2 matches for 'gen', got %d", len(filtered))
	}
}

func TestRoomEscDismisses(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#")
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEscape})
	if m.IsRoomActive() {
		t.Error("Esc should close the room picker")
	}
}

func TestRoomBackspaceCancelsBeforeHash(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#g")
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace}) // delete 'g'
	if !m.IsRoomActive() {
		t.Fatal("picker should still be active after deleting query but not the trigger")
	}
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyBackspace}) // delete '#'
	if m.IsRoomActive() {
		t.Error("picker should close once backspace removes the # trigger")
	}
}

func TestRoomEnterInsertsName(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#gen")
	m, _ = m.Update(tea.KeyPressMsg{Code: tea.KeyEnter})
	if m.IsRoomActive() {
		t.Error("picker should close after Enter")
	}
	got := m.Value()
	if !strings.HasPrefix(got, "#general ") {
		t.Errorf("expected value to start with '#general ', got %q", got)
	}
}

func TestCloseRoom(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#")
	m.CloseRoom()
	if m.IsRoomActive() {
		t.Error("CloseRoom should dismiss the picker")
	}
}

func TestRoomPickerViewWhenNotActive(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	if m.RoomPickerView(40) != "" {
		t.Error("RoomPickerView should be empty when picker is not active")
	}
}

func TestTranslateRooms(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())

	in := "see #general for details"
	out := m.TranslateMentionsForSend(in)
	want := "see <#C111|general> for details"
	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}
}

func TestTranslateRoomLongestNameFirst(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())

	// #general-help must not get mangled by a partial #general match.
	in := "ping #general-help please"
	out := m.TranslateMentionsForSend(in)
	want := "ping <#C222|general-help> please"
	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}
}

func TestTranslateRoomWordBoundary(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())

	// '-' is intentionally NOT in the word-boundary set, mirroring the
	// existing @mention behavior. So a bare #general followed by
	// "-help" must NOT translate (it'd be the wrong room anyway --
	// the user meant #general-help, which is a separate entry).
	in := "see #general-help and #general now"
	out := m.TranslateMentionsForSend(in)
	want := "see <#C222|general-help> and <#C111|general> now"
	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}
}

func TestTranslateUserAndRoomTogether(t *testing.T) {
	m := New("general")
	m.SetUsers([]mentionpicker.User{
		{ID: "U1", DisplayName: "Alice", Username: "alice"},
	})
	m.SetRooms(chans())

	in := "@Alice see #engineering"
	out := m.TranslateMentionsForSend(in)
	want := "<@U1> see <#C333|engineering>"
	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}
}

func TestTranslatePrivateRoom(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())

	in := "see #secrets"
	out := m.TranslateMentionsForSend(in)
	want := "see <#C444|secrets>"
	if out != want {
		t.Errorf("expected %q, got %q", want, out)
	}
}

func TestResetClearsRoomPicker(t *testing.T) {
	m := New("general")
	m.SetRooms(chans())
	m.SetWidth(80)
	m.Focus()

	m = typeText(m, "#")
	if !m.IsRoomActive() {
		t.Fatal("setup: picker should be active")
	}
	m.Reset()
	if m.IsRoomActive() {
		t.Error("Reset should close the room picker")
	}
}
