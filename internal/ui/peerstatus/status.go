// Package peerstatus holds a user's custom status and DND state and
// decides how they render. The sidebar, message headers, channel finder
// and DM header all show the same state, so expiry and glyph resolution
// are decided here once.
package peerstatus

import (
	"strings"
	"time"

	"mtx/internal/emoji"
)

// DNDGlyph marks a user in Do Not Disturb. It is a single symbol so it
// can replace the one-glyph presence dot without shifting the row.
const DNDGlyph = "⊘"

// FallbackGlyph stands in for a status emoji that has no Unicode glyph
// (a custom workspace emoji) and for a status with text but no emoji.
const FallbackGlyph = "💬"

// fallbackShortcode names FallbackGlyph for GlyphShortcode.
const fallbackShortcode = "speech_balloon"

// Status is a user's custom status and DND state.
type Status struct {
	// Emoji is Matrix's shortcode, colons included, e.g. ":calendar:".
	Emoji string
	Text  string
	// Expires is when the custom status ends; zero means never.
	Expires time.Time
	DND     bool
	// DNDEnd is when DND ends; zero means unknown.
	DNDEnd time.Time
}

// WithStatus returns s with its custom status replaced.
func (s Status) WithStatus(emoji, text string, expires time.Time) Status {
	s.Emoji, s.Text, s.Expires = emoji, text, expires
	return s
}

// WithDND returns s with its DND state replaced.
func (s Status) WithDND(on bool, end time.Time) Status {
	s.DND, s.DNDEnd = on, end
	if !on {
		s.DNDEnd = time.Time{}
	}
	return s
}

// HasStatus reports whether a custom status is set and unexpired at now.
func (s Status) HasStatus(now time.Time) bool {
	if s.Emoji == "" && s.Text == "" {
		return false
	}
	return s.Expires.IsZero() || now.Before(s.Expires)
}

// InDND reports whether the user is in DND at now.
func (s Status) InDND(now time.Time) bool {
	return s.DND && (s.DNDEnd.IsZero() || now.Before(s.DNDEnd))
}

// Glyph returns the one glyph shown next to the user's name: the status
// emoji, else "".
func (s Status) Glyph(now time.Time) string {
	return s.StatusGlyph(now)
}

// StatusGlyph is the custom status emoji as a terminal glyph, or "" when
// there is no live custom status.
// so callers that need the status glyph
// active (e.g. the user-profile modal's status block, which shows both
// facets on separate lines) can use it directly.
func (s Status) StatusGlyph(now time.Time) string {
	if !s.HasStatus(now) {
		return ""
	}
	if g := shortcodeGlyph(s.Emoji); g != "" {
		return g
	}
	return FallbackGlyph
}

// GlyphShortcode names the emoji Glyph(now) stands for, without colons.
func (s Status) GlyphShortcode(now time.Time) string {
	return s.StatusShortcode(now)
}

// StatusShortcode names the emoji StatusGlyph(now) stands for, without
// colons: the status shortcode as Matrix sent it, "speech_balloon" for a
// status with text but no emoji, "" when there is no live status. Like
// StatusGlyph.
func (s Status) StatusShortcode(now time.Time) string {
	if !s.HasStatus(now) {
		return ""
	}
	if name := strings.Trim(s.Emoji, ":"); name != "" {
		return name
	}
	return fallbackShortcode
}

// GlyphWidth is the cell width of Glyph(now), 0 when there is none.
func (s Status) GlyphWidth(now time.Time) int {
	g := s.Glyph(now)
	if g == "" {
		return 0
	}
	return emoji.Width(g)
}

// Summary is the one-line form for a DM header: the glyph and status
// text, then DND with its end time when known, formatted with layout.
// It is "" when there is nothing to show.
func (s Status) Summary(now time.Time, layout string) string {
	return s.SummaryWith(now, layout, nil)
}

// SummaryWith is Summary with the status emoji drawn by emoji, which is
// given the emoji's shortcode (no colons) and its glyph and returns what
// to draw, e.g. an image placement. A nil emoji draws the glyph, which is
// Summary. The DND glyph is always drawn as is.
func (s Status) SummaryWith(now time.Time, layout string, emoji func(shortcode, glyph string) string) string {
	var parts []string
	if s.HasStatus(now) {
		if emoji == nil {
			parts = append(parts, strings.TrimSpace(s.StatusGlyph(now)+" "+s.Text))
		} else {
			part := emoji(s.StatusShortcode(now), s.StatusGlyph(now))
			if s.Text != "" {
				part += " " + s.Text
			}
			parts = append(parts, part)
		}
	}
	if s.InDND(now) {
		dnd := DNDGlyph + " Do not disturb"
		if !s.DNDEnd.IsZero() {
			dnd += " until " + s.DNDEnd.Local().Format(layout)
		}
		parts = append(parts, dnd)
	}
	return strings.Join(parts, " · ")
}

// Expired reports whether a deadline in s has passed by now, so a render
// made earlier shows state that is no longer true.
func (s Status) Expired(now time.Time) bool {
	statusGone := (s.Emoji != "" || s.Text != "") && !s.Expires.IsZero() && !now.Before(s.Expires)
	dndGone := s.DND && !s.DNDEnd.IsZero() && !now.Before(s.DNDEnd)
	return statusGone || dndGone
}

// HasDeadline reports whether s holds a status or DND that ends at a
// known time, so something must re-check it later.
func (s Status) HasDeadline() bool {
	return (!s.Expires.IsZero() && (s.Emoji != "" || s.Text != "")) ||
		(s.DND && !s.DNDEnd.IsZero())
}

// Clear returns s with every part whose deadline has passed removed.
func (s Status) Clear(now time.Time) Status {
	if !s.Expires.IsZero() && !now.Before(s.Expires) {
		s = s.WithStatus("", "", time.Time{})
	}
	if s.DND && !s.DNDEnd.IsZero() && !now.Before(s.DNDEnd) {
		s = s.WithDND(false, time.Time{})
	}
	return s
}

func shortcodeGlyph(code string) string {
	name := strings.Trim(code, ":")
	if name == "" {
		return ""
	}
	return emoji.CodeMap()[":"+emoji.StripSkinTone(name)+":"]
}
