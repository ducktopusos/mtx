package sidebar

import (
	"strings"
	"testing"

	"charm.land/lipgloss/v2"

	"mtx/internal/cache"
)


func TestChannelIndent_Clamped(t *testing.T) {
	m := New(nil)
	m.SetChannelIndent(40)
	if m.channelIndent != maxChannelIndent {
		t.Errorf("indent = %d, want clamp to %d", m.channelIndent, maxChannelIndent)
	}
	m.SetChannelIndent(-2)
	if m.channelIndent != 0 {
		t.Errorf("indent = %d, want 0", m.channelIndent)
	}
}

// TestChannelIndent_NarrowRowStaysOneRow: at a narrow width the indent
// gives way before the name's 5-cell floor pushes the badge off the row.
func TestChannelIndent_NarrowRowStaysOneRow(t *testing.T) {
	m := New([]ChannelItem{{ID: "C1", Name: "a_rather_long_channel_name", Type: "channel"}})
	m.SetReadStateReader(func() map[string]cache.ReadState {
		return map[string]cache.ReadState{"C1": {HasUnread: true, MentionCount: 120}}
	})
	m.ToggleCollapse("Channels")
	m.SetChannelIndent(6)
	row := ansiRe.ReplaceAllString(rowFor(t, m.View(12, 20), "a_ra"), "")
	if !strings.HasSuffix(row, "99+  ") || lipgloss.Width(row) > 20 {
		t.Errorf("row wrapped or overflowed 20 cells (%d): %q", lipgloss.Width(row), row)
	}
}

// TestPrivateGlyph_WideGlyphStaysInTheRow: a glyph wider than the
// default's 2 cells is charged to the name. An overflow by one cell
// doesn't always wrap: lipgloss may eat the row's right padding instead,
// so the row must still end with the badge and that padding.
func TestPrivateGlyph_WideGlyphStaysInTheRow(t *testing.T) {
	for _, glyph := range []string{"[priv]", "🔒"} {
		m := New([]ChannelItem{{ID: "G1", Name: "a_rather_long_private_name", Type: "private"}})
		m.SetReadStateReader(func() map[string]cache.ReadState {
			return map[string]cache.ReadState{"G1": {HasUnread: true, MentionCount: 120}}
		})
		m.ToggleCollapse("Channels")
		m.SetPrivateGlyph(glyph)
		view := m.View(12, 30)
		row := ansiRe.ReplaceAllString(rowFor(t, view, glyph), "")
		if !strings.HasSuffix(row, "99+  ") || lipgloss.Width(row) > 30 || strings.Count(view, "\n") != 11 {
			t.Errorf("%q: row overflowed (width %d, want the badge then its padding): %q", glyph, lipgloss.Width(row), row)
		}
	}
}
