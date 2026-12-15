package core

// AppAction is a button action in an app view.
type AppAction struct {
	ActionID string
	BlockID  string
	Label    string
	Value    string
	URL      string
	Confirm  *AppConfirm
}

// AppConfirm is a confirmation dialog for an action.
type AppConfirm struct {
	Title       string
	Text        string
	OKText      string
	DismissText string
}
