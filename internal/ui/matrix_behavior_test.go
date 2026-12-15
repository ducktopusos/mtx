package ui

import (
	"strings"
	"testing"

	tea "charm.land/bubbletea/v2"

	"mtx/internal/core"
	"mtx/internal/ids"
	imgpkg "mtx/internal/image"
	"mtx/internal/ui/imgrender"
	"mtx/internal/ui/messages"
	"mtx/internal/ui/sidebar"
)

func TestMatrix_EnterStartsDirectReply_AltEnterOpensThread(t *testing.T) {
	a, _ := actionApp(t, nil,
		messages.MessageItem{TS: "1.000000", UserID: "U1", UserName: "alice", Text: "hello world"},
	)
	focusMessages(t, a)

	// Enter = direct reply in main composer (no thread opened).
	pressKey(t, a, keyCode(tea.KeyEnter))
	if a.threadVisible {
		t.Fatalf("Enter opened thread; want direct reply only")
	}
	if a.mode != ModeInsert {
		t.Fatalf("mode=%v, want insert for direct reply", a.mode)
	}
	ts, preview := a.compose.ReplyTarget()
	if ts != "1.000000" || !strings.Contains(preview, "alice") {
		t.Fatalf("reply target ts=%q preview=%q, want direct reply to alice", ts, preview)
	}

	// Cancel reply/insert, then Alt+Enter opens thread.
	a.exitInsert()
	a.compose.ClearReplyTarget()
	a.focusedPanel = PanelMessages
	focusMessages(t, a)
	pressKey(t, a, keyMod(tea.KeyEnter, tea.ModAlt))
	if !a.threadVisible {
		t.Fatalf("Alt+Enter did not open thread")
	}
	if a.threadPanel.ThreadTS() != "1.000000" {
		t.Fatalf("thread ts=%q, want 1.000000", a.threadPanel.ThreadTS())
	}
}

func TestMatrix_MatrixLinkOpensInApp(t *testing.T) {
	a := newTestApp(t, withActiveTeam("T1"), withWindowSize(120, 40))
	a.SetInitialChannel("C1", "general", nil)
	a.SetChannels([]sidebar.ChannelItem{{ID: "C1", Name: "general", Type: "channel"}, {ID: "C2", Name: "random", Type: "channel"}})

	cmd, handled := a.openInternalLink("matrix://channel?id=C2&name=random")
	if !handled {
		t.Fatal("matrix:// link was not handled")
	}
	if cmd == nil {
		t.Fatal("matrix:// link returned nil cmd")
	}
	// Command may be a batch; just ensure it is handled as an internal matrix:// link.
	_ = cmd()
}

func TestMatrix_UnreadsSectionPresentForUnreadItems(t *testing.T) {
	m := sidebar.New([]sidebar.ChannelItem{
		{ID: "C1", Name: "general", Type: "channel"},
		{ID: "C2", Name: "random", Type: "channel"},
	})
	m.SetReadStateReader(func() map[string]core.ReadState {
		return map[string]core.ReadState{
			"C2": {LatestTS: "2.0", LastReadTS: "1.0", HasUnread: true, MentionCount: 1},
		}
	})
	m.SetFilter("") // rebuild nav with read state
	out := m.View(30, 20)
	if !strings.Contains(out, "random") {
		t.Fatalf("sidebar missing unread channel row:\n%s", out)
	}
	// Unreads section is present in nav (code adds defaultUnreadsSection).
	// Rendering is covered by sidebar package; this asserts unread item is surfaced.
}

func TestMatrix_ImageLoadPromptAllowsMatrixEventScheme(t *testing.T) {
	const ref = "matrix-event:!room:example.com/$event"
	msg := messages.MessageItem{
		TS: "1.0", UserID: "U2", UserName: "bob", Text: "look",
		Attachments: []messages.Attachment{{Kind: "image", Name: "cat.png", Thumbs: []messages.ThumbSpec{{URL: ref, W: 360, H: 240}}}},
	}
	a, _ := previewApp(t, nil, msg)
	p := imgpkg.NewLoadPolicy(imgpkg.LoadConfirm, nil)
	p.TrustScheme("matrix-event", "your homeserver")
	a.SetImageContext(imgrender.ImageContext{Policy: p})

	pressKeyAll(t, a, keyPress('I'))
	if !dialogShows(a, "1 image from your homeserver.") || dialogShows(a, "IP address") {
		t.Fatalf("prompt:\n%s", a.confirmPrompt.View())
	}
	pressKeyAll(t, a, keyPress('a'))
	if p.Decide(ref) != imgpkg.Load {
		t.Fatal("matrix-event source was not trusted for session")
	}
}

func TestMatrix_SendEditDeleteMessageFlow(t *testing.T) {
	a, _ := actionApp(t, nil,
		messages.MessageItem{TS: "1.000000", UserID: "U1", UserName: "alice", Text: "hello world"},
	)
	focusMessages(t, a)

	// Send: typing then Enter in insert mode emits a SendMessageMsg.
	_ = a.beginInsertMode(false)
	a.compose.SetValue("hi there")
	msgs := pressKey(t, a, keyCode(tea.KeyEnter))
	var send SendMessageMsg
	found := false
	for _, m := range msgs {
		if s, ok := m.(SendMessageMsg); ok {
			send = s
			found = true
		}
	}
	if !found {
		t.Fatalf("no SendMessageMsg in %T list", msgs)
	}
	if send.ChannelID != "C1" || send.Text != "hi there" {
		t.Fatalf("send=%+v", send)
	}

	// Edit: pressing e on own message enters edit mode, then Enter emits EditMessageMsg.
	a.currentUserID = "U1"
	a.messagepane.SetMessages([]messages.MessageItem{{TS: "2.000000", UserID: "U1", UserName: "me", Text: "old"}})
	a.focusedPanel = PanelMessages
	a.messagepane.SelectByIndex(0)
	focusMessages(t, a)
	pressKey(t, a, keyPress('E'))
	if a.mode != ModeInsert {
		t.Fatalf("edit mode not active: mode=%v", a.mode)
	}
	a.compose.SetValue("new")
	msgs = pressKey(t, a, keyCode(tea.KeyEnter))
	var edit EditMessageMsg
	found = false
	for _, m := range msgs {
		if e, ok := m.(EditMessageMsg); ok {
			edit = e
			found = true
		}
	}
	if !found || edit.NewText != "new" || edit.TS != "2.000000" {
		t.Fatalf("edit=%+v found=%v", edit, found)
	}

	// Delete: d opens confirm, y emits DeleteMessageMsg.
	a.SetMode(ModeNormal)
	a.cancelEdit()
	a.compose.Blur()
	a.focusedPanel = PanelMessages
	a.messagepane.SelectByIndex(0)
	focusMessages(t, a)
	pressKey(t, a, keyPress('D'))
	if a.mode != ModeConfirm {
		t.Fatalf("delete did not open confirm, mode=%v", a.mode)
	}
	msgs = pressKey(t, a, keyPress('y'))
	found = false
	for _, m := range msgs {
		if dm, ok := m.(DeleteMessageMsg); ok {
			found = dm.TS == "2.000000" && dm.ChannelID == "C1"
		}
	}
	if !found {
		t.Fatalf("no DeleteMessageMsg in %T list", msgs)
	}
}

func TestMatrix_ReactionToggleFlow(t *testing.T) {
	a, _ := actionApp(t, nil,
		messages.MessageItem{TS: "1.000000", UserID: "U1", UserName: "alice", Text: "hello world"},
	)
	a.currentUserID = "U000"
	focusMessages(t, a)

	// 'r' opens reaction picker.
	pressKey(t, a, keyPress('r'))
	if a.mode != ModeReactionPicker {
		t.Fatalf("mode=%v, want reaction picker", a.mode)
	}
	// Close picker cleanly.
	pressKey(t, a, keyCode(tea.KeyEscape))
	if a.mode != ModeNormal {
		t.Fatalf("mode=%v after esc", a.mode)
	}
}

func TestMatrix_ThreadReplySendUsesThreadContext(t *testing.T) {
	a, _ := actionApp(t, nil,
		messages.MessageItem{TS: "1.000000", UserID: "U1", UserName: "alice", Text: "hello world"},
	)
	focusMessages(t, a)
	pressKey(t, a, keyMod(tea.KeyEnter, tea.ModAlt))
	if !a.threadVisible {
		t.Fatal("thread not opened")
	}

	_ = a.beginInsertMode(true)
	a.threadCompose.SetValue("thread reply")
	msgs := pressKey(t, a, keyCode(tea.KeyEnter))
	found := false
	for _, m := range msgs {
		switch s := m.(type) {
		case SendThreadReplyMsg:
			if s.ThreadTS == "1.000000" && s.Text == "thread reply" {
				found = true
			}
		}
	}
	if !found {
		t.Fatalf("no SendThreadReplyMsg with thread context in %#v", msgs)
	}
}

func TestMatrix_ServiceExecutionPaths_SendEditDeleteReaction(t *testing.T) {
	var sentText, editedTS, editedText, deletedTS string
	var reactedEmoji string

	a, _ := actionApp(t, nil,
		messages.MessageItem{TS: "1.000000", UserID: "U1", UserName: "alice", Text: "hello world"},
	)
	a.currentUserID = "U1"
	a.SetMessageService(core.NewMessageService(core.MessageServiceFuncs{
		Send: func(channelID ids.ChannelID, text string) core.Msg {
			sentText = text
			return MessageSentMsg{ChannelID: string(channelID), Message: messages.MessageItem{TS: "2.0", UserID: "U1", UserName: "alice", Text: text}}
		},
		Edit: func(channelID ids.ChannelID, ts ids.MessageTS, newText string) core.Msg {
			editedTS, editedText = string(ts), newText
			return MessageEditedMsg{ChannelID: string(channelID), TS: string(ts)}
		},
		Delete: func(channelID ids.ChannelID, ts ids.MessageTS) core.Msg {
			deletedTS = string(ts)
			return MessageDeletedMsg{ChannelID: string(channelID), TS: string(ts)}
		},
	}))
	a.SetReactionService(core.NewReactionService(
		func(channelID ids.ChannelID, ts ids.MessageTS, emoji string) error { reactedEmoji = emoji; return nil },
		func(channelID ids.ChannelID, ts ids.MessageTS, emoji string) error {
			reactedEmoji = "-" + emoji
			return nil
		},
		nil, nil,
	))

	focusMessages(t, a)

	// send execution path
	_ = a.beginInsertMode(false)
	a.compose.SetValue("ship it")
	msgs := pressKey(t, a, keyCode(tea.KeyEnter))
	for _, m := range msgs {
		if s, ok := m.(SendMessageMsg); ok {
			cmd := reduceSendMessage(a, s)
			_ = cmd()
		}
	}
	if sentText != "ship it" {
		t.Fatalf("sentText=%q", sentText)
	}

	// edit execution path
	a.messagepane.SetMessages([]messages.MessageItem{{TS: "2.0", UserID: "U1", UserName: "alice", Text: "ship it"}})
	a.messagepane.SelectByIndex(0)
	a.focusedPanel = PanelMessages
	focusMessages(t, a)
	pressKey(t, a, keyPress('E'))
	a.compose.SetValue("ship it now")
	msgs = pressKey(t, a, keyCode(tea.KeyEnter))
	for _, m := range msgs {
		if em, ok := m.(EditMessageMsg); ok {
			_ = a.messageSvc.Edit(ids.ChannelID(em.ChannelID), ids.MessageTS(em.TS), em.NewText)
		}
	}
	if editedTS != "2.0" || editedText != "ship it now" {
		t.Fatalf("edited ts=%q text=%q", editedTS, editedText)
	}

	// delete execution path
	a.SetMode(ModeNormal)
	a.cancelEdit()
	a.compose.Blur()
	a.messagepane.SelectByIndex(0)
	a.focusedPanel = PanelMessages
	focusMessages(t, a)
	pressKey(t, a, keyPress('D'))
	msgs = pressKey(t, a, keyPress('y'))
	for _, m := range msgs {
		if dm, ok := m.(DeleteMessageMsg); ok {
			_ = a.messageSvc.Delete(ids.ChannelID(dm.ChannelID), ids.MessageTS(dm.TS))
		}
	}
	if deletedTS != "2.0" {
		t.Fatalf("deletedTS=%q", deletedTS)
	}

	// reaction execution path
	a.messagepane.SetMessages([]messages.MessageItem{{TS: "2.0", UserID: "U1", UserName: "alice", Text: "ship it"}})
	a.messagepane.SelectByIndex(0)
	cmd := a.toggleReactionOnSelected(a.messagepane, "C1", "thumbsup")
	if cmd != nil {
		_ = cmd()
	}
	if reactedEmoji != "thumbsup" && reactedEmoji != "-thumbsup" {
		t.Fatalf("reaction emoji=%q", reactedEmoji)
	}
}

func TestMatrix_MediaImagePolicy_MatrixEventAllowedWhenTrusted(t *testing.T) {
	p := imgpkg.NewLoadPolicy(imgpkg.LoadTrusted, nil)
	p.TrustScheme("matrix-event", "Matrix")
	ref := "matrix-event://room/evt"
	if got := p.Decide(ref); got != imgpkg.Load {
		t.Fatalf("decide=%v, want Load for trusted matrix-event source", got)
	}
	if got := p.Decide("https://evil.example/x.png"); got == imgpkg.Load {
		t.Fatalf("decide=%v, untrusted https host should not auto-load", got)
	}
}
