package core

import (
	"errors"

	"mtx/internal/core/blocks"
)

// AppView is a modal an app opened for the user: a read-only dialog of
// blocks, or a form mtx does not support filling in yet.
type AppView struct {
	// ViewID identifies this view; presses and refreshes name it.
	ViewID string
	// TeamID is the workspace the view belongs to.
	TeamID string
	// AppID is the app that published the view.
	AppID string
	// ServiceID is the app's bot ID, sent on a press.
	ServiceID string
	// Title heads the dialog.
	Title string
	// CloseLabel is the dialog's own close-button label ("Close",
	// "Cancel", "Back"). Display only: mtx closes the dialog locally.
	CloseLabel string
	// SubmitLabel is non-empty when the view has a form to submit,
	// which mtx cannot do yet.
	SubmitLabel string
	// Blocks is the view's content, in the same shape a message
	// carries.
	Blocks []blocks.Block
	// Actions are the view's buttons in render order, pressable through
	// the keyboard chooser.
	Actions []AppAction
}

// AppViewService fetches a modal's current content and presses its
// buttons.
type AppViewService interface {
	Fetch(teamID, viewID string) Msg
	Press(teamID, viewID, serviceID string, action AppAction) error
}

// AppViewServiceFuncs bundles the closures behind an AppViewService.
// A nil func makes its method return errors.ErrUnsupported.
type AppViewServiceFuncs struct {
	Fetch func(teamID, viewID string) Msg
	Press func(teamID, viewID, serviceID string, action AppAction) error
}

// NewAppViewService builds an AppViewService from fns. Used by
// cmd/mtx/main.go (production wiring) and tests.
func NewAppViewService(fns AppViewServiceFuncs) AppViewService {
	return appViewAdapter{fns: fns}
}

type appViewAdapter struct{ fns AppViewServiceFuncs }

func (s appViewAdapter) Fetch(teamID, viewID string) Msg {
	if s.fns.Fetch == nil {
		return nil
	}
	return s.fns.Fetch(teamID, viewID)
}

func (s appViewAdapter) Press(teamID, viewID, serviceID string, action AppAction) error {
	if s.fns.Press == nil {
		return errors.ErrUnsupported
	}
	return s.fns.Press(teamID, viewID, serviceID, action)
}
