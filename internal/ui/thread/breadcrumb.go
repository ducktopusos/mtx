package thread

import (
	"fmt"
	"strings"

	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	emojiutil "mtx/internal/emoji"
	"mtx/internal/ui/messages"
	"mtx/internal/ui/styles"
)

// breadcrumbHint is the right-aligned close hint on the breadcrumb row.
const breadcrumbHint = "esc close"

// breadcrumbHintGap is the minimum run of spaces before the hint.
const breadcrumbHintGap = 2

// renderBreadcrumb renders the thread header row at exactly width
// cells:
//
//	# general › Thread from alice · 2 replies        esc close
//
// When width is short, parts drop in a fixed order: the hint, then
// "from <author>", then the room name is truncated with "…". An
// empty roomName omits the room and its separator; an empty
// author omits "from". "Thread · N replies" is always kept and is only
// hard-truncated when width is narrower than it.
func renderBreadcrumb(width int, roomName, roomType, author string, replyCount int) (string, int) {
	if width <= 0 {
		return "", 0
	}
	label := "replies"
	if replyCount == 1 {
		label = "reply"
	}
	const (
		sep    = " › "
		thread = "Thread"
	)
	count := fmt.Sprintf(" · %d %s", replyCount, label)
	room := ""
	if roomName != "" {
		room = messages.RoomGlyph(roomType) + " " + roomName
	}
	from := ""
	if author != "" {
		from = " from " + author
	}
	leftWidth := func() int {
		w := emojiutil.Width(thread + from + count)
		if room != "" {
			w += emojiutil.Width(room + sep)
		}
		return w
	}

	showHint := leftWidth()+breadcrumbHintGap+emojiutil.Width(breadcrumbHint) <= width
	if leftWidth() > width {
		from = ""
	}
	if room != "" && leftWidth() > width {
		avail := width - emojiutil.Width(sep+thread+count)
		if avail < 2 {
			room = ""
		} else {
			room = ansi.Truncate(room, avail, "…")
		}
	}

	// roomCols is the room label's width in cells, measured after all truncation - the click router turns the span [0, roomCols) on the breadcrumb row into the go-up-a-level target. 0 when the room is omitted.
	roomCols := emojiutil.Width(room)
	bg := lipgloss.NewStyle().Background(styles.Background)
	var b strings.Builder
	if room != "" {
		b.WriteString(bg.Foreground(styles.TextMuted).Render(room + sep))
	}
	b.WriteString(bg.Foreground(styles.Accent).Bold(true).Render(thread + from))
	b.WriteString(bg.Foreground(styles.TextPrimary).Render(count))
	left := b.String()
	// left carries ANSI styling from Render above; emojiutil.Width
	// strips escapes before measuring (like ansi.StringWidth), so it
	// is safe to measure directly here.
	if emojiutil.Width(left) > width {
		left = ansi.Truncate(left, width, "")
	}
	used := emojiutil.Width(left)
	if showHint {
		gap := width - used - emojiutil.Width(breadcrumbHint)
		return left + bg.Render(strings.Repeat(" ", gap)) +
			bg.Foreground(styles.TextMuted).Render(breadcrumbHint), roomCols
	}
	return left + bg.Render(strings.Repeat(" ", width-used)), roomCols
}
