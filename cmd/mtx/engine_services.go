package main

import (
	"sync"

	"mtx/internal/core"
	"mtx/internal/ui"
)

// installServices puts an engine's services on the App, every field of s:
// a nil one restores the App's no-op default for that port.
// TestInstallServicesCoversEveryField keeps it in step with core.Services.
func installServices(app *ui.App, s core.Services) {
	app.SetChannelService(s.Channel)
	app.SetMessageService(s.Message)
	app.SetThreadService(s.Thread)
	app.SetActivityService(s.Activity)
	app.SetReactionService(s.Reaction)
	app.SetPresenceService(s.Presence)
	app.SetUnreadService(s.Unread)
	app.SetWorkspaceService(s.Workspace)
	app.SetSearchService(s.Search)
	app.SetFileService(s.File)
	app.SetInteractionService(s.Interaction)
	app.SetCommandService(s.Command)
	app.SetDraftService(s.Draft)
	app.SetProfileService(s.Profile)
	app.SetAppViewService(s.AppView)
}

func newMemorySuppressionService() core.SuppressionService {
	var mu sync.Mutex
	m := map[string]*core.Suppression{}
	get := func(teamID string) *core.Suppression {
		mu.Lock()
		defer mu.Unlock()
		s := m[teamID]
		if s == nil {
			s = core.NewSuppression(nil)
			m[teamID] = s
		}
		return s
	}
	return core.NewSuppressionService(
		func(teamID string) *core.Suppression { return get(teamID) },
		func(teamID string, rule core.SuppressRule) error {
			mu.Lock()
			defer mu.Unlock()
			s := m[teamID]
			if s == nil {
				s = core.NewSuppression(nil)
			}
			m[teamID] = s.With(rule)
			return nil
		},
		func(teamID string, rule core.SuppressRule) error {
			mu.Lock()
			defer mu.Unlock()
			s := m[teamID]
			if s == nil {
				return nil
			}
			m[teamID] = s.Without(rule)
			return nil
		},
	)
}
