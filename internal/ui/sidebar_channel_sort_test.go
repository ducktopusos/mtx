package ui

import (
	"strings"
	"testing"

	"mtx/internal/core"
	"mtx/internal/ui/sidebar"
)

// [sidebar] sort_channels orders channels: "recent" or "alphabetical".
func TestApplyChannelSort(t *testing.T) {
	for _, tc := range []struct {
		config string
		want   string
	}{
		{"recent", "bravo,alpha"},
		{"alphabetical", "alpha,bravo"},
		{"", "alpha,bravo"},
	} {
		a := newTestApp(t)
		a.sidebar.SetReadStateReader(func() map[string]core.ReadState {
			return map[string]core.ReadState{
				"C1": {LastReadTS: "100.000000"},
				"C2": {LastReadTS: "200.000000"},
			}
		})
		a.SetChannels([]sidebar.ChannelItem{
			{ID: "C1", Name: "alpha", Type: "channel"},
			{ID: "C2", Name: "bravo", Type: "channel"},
		})
		a.SetSidebarStyle(SidebarStyle{SortChannels: tc.config})

		var got []string
		for _, item := range a.sidebar.VisibleItems() {
			got = append(got, item.Name)
		}
		if strings.Join(got, ",") != tc.want {
			t.Errorf("sort_channels=%q: order = %v, want %s", tc.config, got, tc.want)
		}
	}
}
