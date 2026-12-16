package messages

import (
	"strings"
	"testing"

	"github.com/charmbracelet/x/ansi"
)

// Broadcast mentions (<!here>, <!room>, <!everyone>, optionally
// labeled <!room|@room>) must render as @here/@room/@everyone
// in the styled message view and the CommonMark export — the snippet
// flattener and notifications already handle them; the raw wire token
// must never leak into the message pane.

func TestRenderBroadcastMentions(t *testing.T) {
	cases := []struct {
		in   string
		want string
	}{
		{"<!room> Team support this week", "@room Team support this week"},
		{"heads up <!here> now", "heads up @here now"},
		{"<!everyone> announcement", "@everyone announcement"},
		{"labeled <!room|@room> form", "labeled @room form"},
	}
	for _, tc := range cases {
		out := ansi.Strip(RenderMatrixMarkdown(tc.in, nil, nil))
		if !strings.Contains(out, tc.want) {
			t.Errorf("RenderMatrixMarkdown(%q) = %q, want to contain %q", tc.in, out, tc.want)
		}
		if strings.Contains(out, "<!") {
			t.Errorf("raw broadcast token leaked: %q", out)
		}
	}
}

func TestCommonMarkBroadcastMentions(t *testing.T) {
	out := MatrixMrkdwnToCommonMark("<!room> support this week by <!here>", nil, nil)
	if out != "@room support this week by @here" {
		t.Errorf("MatrixMrkdwnToCommonMark = %q, want %q", out, "@room support this week by @here")
	}
}
