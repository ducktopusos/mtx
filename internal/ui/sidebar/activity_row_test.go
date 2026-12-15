package sidebar

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// labelColumn returns the display column at which label starts on the
// first rendered line containing it.
func labelColumn(t *testing.T, view, label string) int {
	t.Helper()
	for _, line := range strings.Split(view, "\n") {
		plain := ansi.Strip(line)
		if i := strings.Index(plain, label); i >= 0 {
			return ansi.StringWidth(plain[:i])
		}
	}
	t.Fatalf("%q not rendered:\n%s", label, ansi.Strip(view))
	return -1
}

// "Activity" and "Threads" start in the same column whichever row the
// cursor is on. A two-column glyph (the 🔔 emoji) pushed Activity one
// column right of Threads.
