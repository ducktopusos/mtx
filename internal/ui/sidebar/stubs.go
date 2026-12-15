package sidebar

func (m *Model) IsThreadsSelected() bool    { return false }
func (m *Model) IsDraftsSelected() bool     { return false }
func (m *Model) IsActivitySelected() bool   { return false }
func (m *Model) SetThreadsUnreadCount(int)  {}
func (m *Model) SetDraftsCount(int)         {}
func (m *Model) SetActivityUnreadCount(int) {}
func (m *Model) ActivityUnreadCount() int   { return 0 }
func (m *Model) SetThreadsActive()          {}
func (m *Model) SetDraftsActive()           {}
func (m *Model) SetActivityActive()         {}
func (m *Model) SelectThreadsRow()          {}
func (m *Model) SelectDraftsRow()           {}
func (m *Model) SelectActivityRow()         {}
func (m *Model) ThreadsUnreadCount() int    { return 0 }
func (m *Model) DraftsCount() int           { return 0 }
