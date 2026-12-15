package ui

import (
	"testing"

	tea "charm.land/bubbletea/v2"
)

func updateAndRender(t *testing.T, a *App, msg tea.Msg) {
	t.Helper()
	_, _ = a.Update(msg)
	_ = a.View()
}
