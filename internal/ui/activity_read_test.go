package ui

import (
	"errors"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/core"
	"mtx/internal/ids"
)

// setReadCall records one ActivityService.SetRead call.
type setReadCall struct {
	team ids.TeamID
	key  string
	read bool
}

// fakeSetRead records each call on calls and answers with err.
func fakeSetRead(calls chan setReadCall, err error) core.ActivitySetReadFunc {
	return func(team ids.TeamID, it core.ActivityItem, read bool) core.Msg {
		calls <- setReadCall{team, it.Key, read}
		return ActivityReadSetMsg{TeamID: string(team), Key: it.Key, Read: read, Err: err}
	}
}

// activityReadApp is an App in T1 with the Activity view open and
// focused on items. Its SetRead calls arrive on the returned channel and
// are answered with err.
func activityReadApp(t *testing.T, err error, items ...core.ActivityItem) (*App, chan setReadCall) {
	t.Helper()
	a := newTestApp(t, withSize(120, 30), withActiveTeam("T1"))
	calls := make(chan setReadCall, 8)
	a.SetActivityService(core.NewActivityService(core.ActivityServiceFuncs{SetRead: fakeSetRead(calls, err)}))
	a.Update(ActivityViewActivatedMsg{})
	a.Update(ActivityListLoadedMsg{TeamID: "T1", Items: items})
	// The badge comes from the workspace's activity total, not the
	// loaded page: seed it the way connectWorkspace does at boot, with
	// one unread item per unread fixture.
	unread := 0
	for _, it := range items {
		if it.IsUnread {
			unread++
		}
	}
	a.Update(ActivityBadgeUpdatedMsg{TeamID: "T1", Total: unread})
	return a, calls
}

func unreadMention(key string) core.ActivityItem {
	return core.ActivityItem{Key: key, Type: "at_user", ChannelID: "C1", TS: "1.1", FeedTS: "1.1", IsUnread: true}
}

func selectedActivity(t *testing.T, a *App) core.ActivityItem {
	t.Helper()
	it, ok := a.activityView.SelectedItem()
	if !ok {
		t.Fatal("no Activity item selected")
	}
	return it
}




func TestActivityReadSet_OtherTeamIgnored(t *testing.T) {
	a, _ := activityReadApp(t, nil, unreadMention("k1"))
	a.Update(keyPress('U'))

	a.Update(ActivityReadSetMsg{TeamID: "T2", Key: "k1", Read: true, Err: errors.New("boom")})
	if selectedActivity(t, a).IsUnread {
		t.Error("another workspace's failure rolled back this workspace's item")
	}
}

// Two quick U presses must not race: Matrix could apply them in either
// order. Only one request per item is in flight; the second press only
// moves the dot, and its state is sent once the first is confirmed.





func reminder(unread bool) core.ActivityItem {
	return core.ActivityItem{Key: "saved_reminder.1.1.0", Type: "saved_reminder", Subtype: "reminder",
		FeedTS: "1791803337.000000", IsUnread: unread}
}

// enterOnActivity presses Enter and feeds the resulting
// ActivitySelectedMsg back through Update, returning that step's command.
func enterOnActivity(t *testing.T, a *App) tea.Cmd {
	t.Helper()
	_, cmd := a.Update(keyCode(tea.KeyEnter))
	if cmd == nil {
		t.Fatal("Enter in the Activity view returned no command")
	}
	sel, ok := cmd().(ActivitySelectedMsg)
	if !ok {
		t.Fatal("Enter in the Activity view did not select the item")
	}
	_, cmd = a.Update(sel)
	return cmd
}

func TestActivityEnter_UnreadReminderMarksReadAndToasts(t *testing.T) {
	a, calls := activityReadApp(t, nil, reminder(true))

	cmd := enterOnActivity(t, a)
	if selectedActivity(t, a).IsUnread || a.sidebar.ActivityUnreadCount() != 0 {
		t.Errorf("Enter did not mark the reminder read (badge %d)", a.sidebar.ActivityUnreadCount())
	}
	if got := statusbarText(a); !strings.Contains(got, "Reminder: open Matrix to see it") {
		t.Errorf("status bar = %q, want the reminder toast", got)
	}
	deliveredMsgs[ActivityReadSetMsg](t, cmd)
	if c := <-calls; c != (setReadCall{"T1", "saved_reminder.1.1.0", true}) {
		t.Errorf("Enter asked Matrix for %+v, want the reminder marked read", c)
	}
}

// Enter on a reminder already read only explains; it must not call
// Matrix. The command is the toast's 3 s clear tick, so watch for a call
// for a short while instead of waiting the tick out.
func TestActivityEnter_ReadReminderOnlyToasts(t *testing.T) {
	a, calls := activityReadApp(t, nil, reminder(false))

	cmd := enterOnActivity(t, a)
	if got := statusbarText(a); !strings.Contains(got, "Reminder: open Matrix to see it") {
		t.Errorf("status bar = %q, want the reminder toast", got)
	}
	go deliverFirst(cmd, make(chan ActivityReadSetMsg, 1))
	select {
	case c := <-calls:
		t.Errorf("Enter on a read reminder asked Matrix for %+v", c)
	case <-time.After(300 * time.Millisecond):
	}
}

func TestActivityEnter_UnknownItemMarksReadAndToasts(t *testing.T) {
	a, calls := activityReadApp(t, nil, core.ActivityItem{Key: "x1", Type: "brand_new_type", FeedTS: "1.1", IsUnread: true})

	cmd := enterOnActivity(t, a)
	if got := statusbarText(a); !strings.Contains(got, "mtx can't open this activity item yet") {
		t.Errorf("status bar = %q, want the can't-open toast", got)
	}
	deliveredMsgs[ActivityReadSetMsg](t, cmd)
	if c := <-calls; !c.read || c.key != "x1" {
		t.Errorf("Enter asked Matrix for %+v, want x1 marked read", c)
	}
}

// A selection made before a workspace switch must not act in the new
// workspace: its item belongs to the old one.
func TestActivitySelected_FromOtherWorkspaceIgnored(t *testing.T) {
	a, calls := activityReadApp(t, nil, reminder(true))

	_, cmd := a.Update(ActivitySelectedMsg{TeamID: "T0", Item: reminder(true)})
	if cmd != nil {
		t.Error("a selection from another workspace returned a command")
	}
	if len(calls) != 0 || !selectedActivity(t, a).IsUnread {
		t.Error("a selection from another workspace changed this workspace's item")
	}
}

// A change queued behind an in-flight request must still reach Matrix if
// the user switches workspace before that request returns, and it must
// go to the item's own workspace, not the one now on screen.
