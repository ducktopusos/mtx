//go:build goolm && sqlite_fts5

package matrix

import (
	"context"
	"fmt"
	"net/url"
	"regexp"
	"slices"
	"strings"
	"time"

	"go.mau.fi/gomuks/pkg/hicli/database"
	"go.mau.fi/gomuks/pkg/hicli/jsoncmd"
	"maunium.net/go/mautrix"
	"maunium.net/go/mautrix/event"
	"maunium.net/go/mautrix/id"

	"mtx/internal/core"
	"mtx/internal/emoji"
	"mtx/internal/ids"
	"mtx/internal/ui"
	"mtx/internal/ui/messages"
)

// pageSize is how many timeline events one history page asks for. Many
// events (reactions, edits, state) aren't rows, so a page is retried until
// it yields enough rows or history runs out.
const (
	pageSize    = 60
	minPageRows = 25
	maxPageTry  = 6
)

// Services returns the backend's implementations of the App's ports. The
// caller installs them; the backend never touches the App.
func (b *Backend) Services() core.Services {
	recent := newRecentEmoji(b.RecentEmojiPath)
	return core.Services{
		Room: core.NewRoomService(core.RoomServiceFuncs{
			Fetch:            b.fetchRoom,
			FetchOlder:       b.fetchOlder,
			ReadCache:        b.readCache,
			MarkRead:         b.markRead,
			Lookup:           b.lookup,
			Join:             b.join,
			Leave:            b.leaveRoom,
			RecordVisit:      b.recordVisit,
			OpenConversation: b.openConversation,
			SearchRemote:     b.pendingInvites,
			SetFavourite:     b.setFavourite,
			SetMuted:         b.setMuted,
		}),
		Message: core.NewMessageService(core.MessageServiceFuncs{
			Send:      b.sendMessage,
			Reply:     b.replyMessage,
			Edit:      b.editMessage,
			Delete:    b.deleteMessage,
			Permalink: b.permalink,
			Forward:   b.forwardMessage,
		}),
		Thread: core.NewThreadService(core.ThreadServiceFuncs{
			Fetch:     b.fetchThread,
			CacheRead: b.threadCache,
			SendReply: b.sendReply,
			ListFetch: b.fetchThreads,
		}),
		Activity:  core.NewActivityService(core.ActivityServiceFuncs{Fetch: b.fetchActivity, Hydrate: b.hydrateActivity}),
		Reaction:  core.NewReactionService(b.addReaction, b.removeReaction, recent.load, recent.record),
		Presence:  core.NewPresenceService(b.setPresence, b.sendTyping, b.setCustomStatus, nil),
		Unread:    core.NewUnreadService(b.ReadStates, b.UnreadWorkspaces),
		Workspace: core.NewWorkspaceService(b.switchWorkspace),
		Search: core.NewSearchService(core.SearchServiceFuncs{
			SearchRoom:      b.searchRoom,
			SearchWorkspace: b.searchWorkspace,
		}),
		File:    core.NewFileService(b.upload, b.download),
		Profile: core.NewProfileService(core.ProfileServiceFuncs{Profile: b.profile}),
	}
}

// ---------------------------------------------------------------------------
// history

// page collects up to minPageRows room rows (thread replies excluded)
// older than before (0 = newest), oldest first.
func (b *Backend) page(ctx context.Context, mxRoomID id.RoomID, before database.TimelineRowID) ([]*database.Event, error) {
	var collected []*database.Event
	rows := 0
	for try := 0; try < maxPageTry && rows < minPageRows; try++ {
		resp, err := b.cli.Paginate(ctx, mxRoomID, before, pageSize, false)
		if err != nil {
			return nil, err
		}
		if len(resp.Events) == 0 {
			break
		}
		// resp.Events is newest first.
		for _, evt := range resp.Events {
			if evt.TimelineRowID != 0 && (before == 0 || evt.TimelineRowID < before) {
				before = evt.TimelineRowID
			}
			collected = append(collected, evt)
			if isTimelineMessage(evt) && threadRoot(evt) == "" {
				rows++
			}
		}
		if !resp.HasMore {
			break
		}
	}
	slices.Reverse(collected)
	var out []*database.Event
	for _, evt := range collected {
		if threadRoot(evt) == "" {
			out = append(out, evt)
		}
	}
	return out, nil
}

func (b *Backend) fetchRoom(roomID ids.RoomID, _ string) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	b.mu.Lock()
	b.activeRoom = mxRoomID
	b.mu.Unlock()
	evts, err := b.page(ctx, mxRoomID, 0)
	if err != nil {
		return ui.ToastMsg{Text: "Loading messages failed: " + err.Error()}
	}
	items := b.convert(ctx, mxRoomID, evts)
	if items == nil {
		items = []messages.MessageItem{}
	}
	b.recheckUndecrypted(mxRoomID, evts)
	lastRead := b.lastReadTS(ctx, mxRoomID)
	// Having sent a message implies having read up to it, even when the
	// read receipt lags behind (e.g. sent from another client).
	me := string(b.UserID())
	for _, item := range items {
		if item.UserID == me && item.TS > lastRead {
			lastRead = item.TS
		}
	}
	var marked string
	if n := len(items); n > 0 {
		marked = items[n-1].TS
		go b.markRead(roomID, ids.MessageTS(marked))
	}
	return ui.MessagesLoadedMsg{RoomID: string(roomID), Messages: items, LastReadTS: lastRead, MarkedTS: marked}
}

func (b *Backend) fetchOlder(roomID ids.RoomID, oldestTS ids.MessageTS) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	row, ok := b.idx.timelineRow(mxRoomID, string(oldestTS))
	if !ok {
		evt, err := b.eventForTS(ctx, mxRoomID, string(oldestTS))
		if err != nil {
			return ui.OlderMessagesLoadedMsg{RoomID: string(roomID), AnchorTS: string(oldestTS)}
		}
		err = b.cli.DB.QueryRow(ctx, `SELECT rowid FROM timeline WHERE room_id = $1 AND event_rowid = $2`, mxRoomID, evt.RowID).Scan(&row)
		if err != nil {
			return ui.OlderMessagesLoadedMsg{RoomID: string(roomID), AnchorTS: string(oldestTS)}
		}
	}
	evts, err := b.page(ctx, mxRoomID, row)
	if err != nil {
		return ui.ToastMsg{Text: "Loading history failed: " + err.Error()}
	}
	b.recheckUndecrypted(mxRoomID, evts)
	return ui.OlderMessagesLoadedMsg{
		RoomID:   string(roomID),
		AnchorTS: string(oldestTS),
		Messages: b.convert(ctx, mxRoomID, evts),
	}
}

// recheckUndecrypted closes a race between history loads and background
// decryption (keys arriving from key backup or another device): an
// EventsDecrypted update that lands before the TUI has applied the page
// is overwritten by the page's stale placeholder. A short while after the
// page is handed over, re-read its undecryptable rows and push any that
// have since been decrypted.
func (b *Backend) recheckUndecrypted(mxRoomID id.RoomID, evts []*database.Event) {
	var pending []database.EventRowID
	for _, evt := range evts {
		if effectiveType(evt) == event.EventEncrypted.Type {
			pending = append(pending, evt.RowID)
		}
	}
	if len(pending) == 0 {
		return
	}
	go func() {
		for _, delay := range []time.Duration{time.Second, 4 * time.Second} {
			time.Sleep(delay)
			ctx := b.ctx()
			fresh, err := b.cli.DB.Event.GetByRowIDs(ctx, pending...)
			if err != nil {
				return
			}
			var decrypted []*database.Event
			pending = pending[:0]
			for _, evt := range fresh {
				if effectiveType(evt) == event.EventEncrypted.Type {
					pending = append(pending, evt.RowID)
				} else {
					decrypted = append(decrypted, evt)
				}
			}
			if len(decrypted) > 0 {
				b.handleDecrypted(&jsoncmd.EventsDecrypted{RoomID: mxRoomID, Events: decrypted})
			}
			if len(pending) == 0 {
				return
			}
		}
	}()
}

// readCache serves the latest page straight from the local database so a
// room switch paints before Fetch returns.
func (b *Backend) readCache(roomID ids.RoomID) []core.MessageItem {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	evts, err := b.cli.DB.Timeline.Get(ctx, mxRoomID, pageSize, 0)
	if err != nil || len(evts) == 0 {
		return nil
	}
	slices.Reverse(evts)
	var rows []*database.Event
	for _, evt := range evts {
		if threadRoot(evt) == "" {
			rows = append(rows, evt)
		}
	}
	return b.convert(ctx, mxRoomID, rows)
}

// lastReadTS is the TS of the event the user's own read receipt points at.
func (b *Backend) lastReadTS(ctx context.Context, mxRoomID id.RoomID) string {
	var evtID id.EventID
	err := b.cli.DB.QueryRow(ctx, `
		SELECT event_id FROM receipt
		WHERE room_id = $1 AND user_id = $2 AND receipt_type = 'm.read' AND thread_id IN ('', 'main')
		ORDER BY timestamp DESC LIMIT 1`, mxRoomID, b.UserID()).Scan(&evtID)
	if err != nil || evtID == "" {
		return ""
	}
	ts, _ := b.tsForEvent(ctx, mxRoomID, evtID)
	return ts
}

func (b *Backend) markRead(roomID ids.RoomID, ts ids.MessageTS) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	evt, err := b.eventForTS(ctx, mxRoomID, string(ts))
	if err != nil {
		return nil
	}
	if err := b.cli.MarkRead(ctx, mxRoomID, evt.ID, event.ReceiptTypeRead); err != nil {
		b.log.Warn().Err(err).Msg("marking room read")
		return nil
	}
	b.mu.Lock()
	if r := b.rooms[mxRoomID]; r != nil {
		cp := *r
		cp.UnreadCounts = database.UnreadCounts{}
		b.rooms[mxRoomID] = &cp
	}
	b.mu.Unlock()
	b.emit(ui.ReadStateChangedMsg{WorkspaceID: string(b.UserID()), RoomID: string(roomID)})
	return ui.RoomMarkedReadMsg{RoomID: string(roomID)}
}

func (b *Backend) lookup(roomID ids.RoomID) (string, string, bool) {
	r := b.room(id.RoomID(roomID))
	if r == nil {
		return "", "", false
	}
	return roomName(r), roomType(r), true
}

func (b *Backend) recordVisit(roomID ids.RoomID) {
	b.mu.Lock()
	b.activeRoom = id.RoomID(roomID)
	b.mu.Unlock()
}

// join accepts an invite (or joins a public room by ID).

func (b *Backend) leaveRoom(roomID ids.RoomID, roomName string) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	if _, err := b.cli.Client.LeaveRoom(ctx, mxRoomID); err != nil {
		b.log.Warn().Err(err).Str("room", string(roomID)).Msg("leave room")
		return ui.RoomLeaveFailedMsg{ID: string(roomID), Name: roomName, Err: err}
	}
	return ui.RoomLeftMsg{ID: string(roomID), Name: roomName}
}
func (b *Backend) join(roomID ids.RoomID, name string) core.Msg {
	ctx := b.ctx()
	inviter, direct := b.directInviter(id.RoomID(roomID))
	_, err := b.cli.Client.JoinRoomByID(ctx, id.RoomID(roomID))
	if err != nil {
		return ui.RoomJoinFailedMsg{ID: string(roomID), Name: name, Err: err}
	}
	if direct {
		// The inviter's client records the DM in their m.direct; record
		// it in ours too so it is listed with direct messages.
		if err := b.cli.ConvertToDM(ctx, id.RoomID(roomID), inviter); err != nil {
			b.log.Warn().Err(err).Msg("marking joined room as DM")
		}
	}
	if i := strings.Index(name, " (invite from "); i >= 0 {
		name = name[:i]
	}
	// Wait for the joined room to arrive through sync so it is known
	// when the TUI opens it.
	for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
		if r := b.room(id.RoomID(roomID)); r != nil {
			name = roomName(r)
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	return ui.RoomJoinedMsg{ID: string(roomID), Name: name}
}

// ---------------------------------------------------------------------------
// threads

func (b *Backend) threadEvents(ctx context.Context, mxRoomID id.RoomID, threadTS string) (*database.Event, []*database.Event, error) {
	root, err := b.eventForTS(ctx, mxRoomID, threadTS)
	if err != nil {
		return nil, nil, err
	}
	replies, err := b.cli.DB.Event.GetRelatedEvents(ctx, mxRoomID, root.ID, event.RelThread, "")
	if err != nil {
		return nil, nil, err
	}
	slices.SortFunc(replies, func(a, c *database.Event) int {
		return a.Timestamp.Compare(c.Timestamp.Time)
	})
	return root, replies, nil
}

func (b *Backend) fetchThread(roomID ids.RoomID, threadTS ids.ThreadTS) core.Msg {
	ctx := b.ctx()
	_, replies, err := b.threadEvents(ctx, id.RoomID(roomID), string(threadTS))
	if err != nil {
		return ui.ThreadRepliesLoadedMsg{ThreadTS: string(threadTS)}
	}
	items := b.convert(ctx, id.RoomID(roomID), replies)
	if items == nil {
		items = []messages.MessageItem{}
	}
	return ui.ThreadRepliesLoadedMsg{ThreadTS: string(threadTS), Replies: items}
}

func (b *Backend) threadCache(roomID ids.RoomID, threadTS ids.ThreadTS) []core.MessageItem {
	ctx := b.ctx()
	root, replies, err := b.threadEvents(ctx, id.RoomID(roomID), string(threadTS))
	if err != nil {
		return nil
	}
	return b.convert(ctx, id.RoomID(roomID), append([]*database.Event{root}, replies...))
}

// ---------------------------------------------------------------------------
// sending

// matrixMentionRe matches the <@USER> tokens the composer substitutes for
// picked mentions.
var matrixMentionRe = regexp.MustCompile(`<@(@[^>\s]+:[^>\s]+)>`)

// prepareText converts composer markup into Markdown for hicli, returning
// the mentioned users.
func (b *Backend) prepareText(text string) (string, *event.Mentions) {
	mentions := &event.Mentions{}
	text = matrixMentionRe.ReplaceAllStringFunc(text, func(m string) string {
		userID := id.UserID(matrixMentionRe.FindStringSubmatch(m)[1])
		mentions.Add(userID)
		return fmt.Sprintf("[%s](%s)", b.displayName(userID), userID.URI().MatrixToURL())
	})
	for _, special := range []string{"<!here>", "<!room>", "<!everyone>"} {
		if strings.Contains(text, special) {
			mentions.Room = true
			text = strings.ReplaceAll(text, special, "@room")
		}
	}
	// A leading slash is a command to hicli; sending text that merely
	// starts with one needs the escape.
	if strings.HasPrefix(text, "/") && !strings.HasPrefix(text, "/me ") && !strings.HasPrefix(text, "/notice ") {
		text = "/" + text
	}
	return text, mentions
}

func (b *Backend) sendText(ctx context.Context, mxRoomID id.RoomID, text string, rel *event.RelatesTo) (messages.MessageItem, error) {
	body, mentions := b.prepareText(text)
	evt, err := b.sendAndWait(func() (*database.Event, error) {
		return b.cli.SendMessage(ctx, mxRoomID, nil, nil, body, rel, mentions, nil)
	})
	if err != nil {
		return messages.MessageItem{}, err
	}
	items := b.convert(ctx, mxRoomID, []*database.Event{evt})
	if len(items) == 0 {
		return messages.MessageItem{}, fmt.Errorf("sent event is not displayable")
	}
	return items[0], nil
}

func (b *Backend) sendMessage(roomID ids.RoomID, text string) core.Msg {
	item, err := b.sendText(b.ctx(), id.RoomID(roomID), text, nil)
	if err != nil {
		return ui.MessageSendFailedMsg{RoomID: string(roomID), Reason: err.Error()}
	}
	// Sending implies having read the room up to the sent message (the
	// server counts it so); move the TUI's read cursor there too, the way
	// Matrix's room_marked echo did, so the "new" divider doesn't sit
	// above your own message.
	b.emit(ui.RoomMarkedRemoteMsg{RoomID: string(roomID), TS: item.TS})
	return ui.MessageSentMsg{RoomID: string(roomID), Message: item}
}

func (b *Backend) replyMessage(roomID ids.RoomID, replyToTS ids.MessageTS, text string) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	target, err := b.eventForTS(ctx, mxRoomID, string(replyToTS))
	if err != nil {
		return ui.MessageSendFailedMsg{RoomID: string(roomID), Reason: err.Error()}
	}
	rel := &event.RelatesTo{InReplyTo: &event.InReplyTo{EventID: target.ID}}
	item, err := b.sendText(ctx, mxRoomID, text, rel)
	if err != nil {
		return ui.MessageSendFailedMsg{RoomID: string(roomID), Reason: err.Error()}
	}
	b.emit(ui.RoomMarkedRemoteMsg{RoomID: string(roomID), TS: item.TS})
	return ui.MessageSentMsg{RoomID: string(roomID), Message: item}
}

func (b *Backend) sendReply(roomID ids.RoomID, threadTS ids.ThreadTS, text string, _ bool) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	root, replies, err := b.threadEvents(ctx, mxRoomID, string(threadTS))
	if err != nil {
		return ui.ThreadReplySendFailedMsg{RoomID: string(roomID), ThreadTS: string(threadTS), Reason: err.Error()}
	}
	// Thread replies carry a fallback reply to the latest event in the
	// thread for clients without thread support.
	latest := root.ID
	if n := len(replies); n > 0 {
		latest = replies[n-1].ID
	}
	rel := (&event.RelatesTo{}).SetThread(root.ID, latest)
	item, err := b.sendText(ctx, mxRoomID, text, rel)
	if err != nil {
		return ui.ThreadReplySendFailedMsg{RoomID: string(roomID), ThreadTS: string(threadTS), Reason: err.Error()}
	}
	return ui.ThreadReplySentMsg{RoomID: string(roomID), ThreadTS: string(threadTS), Message: item}
}

func (b *Backend) editMessage(roomID ids.RoomID, ts ids.MessageTS, text string) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	target, err := b.eventForTS(ctx, mxRoomID, string(ts))
	if err == nil {
		body, mentions := b.prepareText(text)
		_, err = b.cli.SendMessage(ctx, mxRoomID, nil, nil, body, (&event.RelatesTo{}).SetReplace(target.ID), mentions, nil)
	}
	return ui.MessageEditedMsg{RoomID: string(roomID), TS: string(ts), Err: err}
}

func (b *Backend) permalink(ctx context.Context, roomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS) (string, error) {
	mxRoomID := id.RoomID(string(roomID))
	if mxRoomID == "" || ts == "" {
		return "", nil
	}
	targetTS := string(ts)
	if threadTS != "" {
		// The selected message TS is already the target message; threadTS is
		// carried for callers that need thread context. Keep target as ts.
		targetTS = string(ts)
	}
	evt, err := b.eventForTS(ctx, mxRoomID, targetTS)
	if err != nil {
		return "", err
	}
	if evt == nil || evt.ID == "" {
		return "", nil
	}
	return "https://matrix.to/#/" + url.PathEscape(mxRoomID.String()) + "/" + url.PathEscape(evt.ID.String()), nil
}

func (b *Backend) forwardMessage(ctx context.Context, teamID string, sourceRoomID ids.RoomID, ts ids.MessageTS, threadTS ids.ThreadTS, destinationRoomID ids.RoomID) (core.ForwardResult, error) {
	link, err := b.permalink(ctx, sourceRoomID, ts, threadTS)
	if err != nil {
		return core.ForwardResult{}, err
	}
	if link == "" {
		return core.ForwardResult{}, fmt.Errorf("could not resolve message link")
	}
	item, err := b.sendText(ctx, id.RoomID(destinationRoomID), link, nil)
	if err != nil {
		return core.ForwardResult{}, err
	}
	return core.ForwardResult{TS: ids.MessageTS(item.TS), Text: link}, nil
}

func (b *Backend) deleteMessage(roomID ids.RoomID, ts ids.MessageTS) core.Msg {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	target, err := b.eventForTS(ctx, mxRoomID, string(ts))
	if err == nil {
		_, err = b.cli.Client.RedactEvent(ctx, mxRoomID, target.ID)
	}
	return ui.MessageDeletedMsg{RoomID: string(roomID), TS: string(ts), Err: err}
}

func (b *Backend) addReaction(roomID ids.RoomID, ts ids.MessageTS, emojiName string) error {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	target, err := b.eventForTS(ctx, mxRoomID, string(ts))
	if err != nil {
		return err
	}
	content := &event.ReactionEventContent{RelatesTo: event.RelatesTo{
		Type:    event.RelAnnotation,
		EventID: target.ID,
		Key:     reactionKey(emojiName),
	}}
	_, err = b.cli.Send(ctx, mxRoomID, event.EventReaction, content, false, true)
	return err
}

func (b *Backend) removeReaction(roomID ids.RoomID, ts ids.MessageTS, emojiName string) error {
	ctx := b.ctx()
	mxRoomID := id.RoomID(roomID)
	target, err := b.eventForTS(ctx, mxRoomID, string(ts))
	if err != nil {
		return err
	}
	res, err := b.cli.DB.Event.GetReactions(ctx, mxRoomID, target.ID)
	if err != nil {
		return err
	}
	me := b.UserID()
	for _, evt := range res[target.ID].Events {
		if evt.Sender == me && evt.RedactedBy == "" && reactionName(reactionKeyOf(evt)) == emojiName {
			_, err = b.cli.Client.RedactEvent(ctx, mxRoomID, evt.ID)
			return err
		}
	}
	return fmt.Errorf("no reaction to remove")
}

// typingSent throttles typing notifications to one per few seconds per room.
func (b *Backend) sendTyping(roomID string) {
	b.mu.Lock()
	if b.typingSent == nil {
		b.typingSent = map[id.RoomID]time.Time{}
	}
	mxRoomID := id.RoomID(roomID)
	if time.Since(b.typingSent[mxRoomID]) < 4*time.Second {
		b.mu.Unlock()
		return
	}
	b.typingSent[mxRoomID] = time.Now()
	b.mu.Unlock()
	go func() {
		_ = b.cli.SetTyping(b.ctx(), mxRoomID, 6*time.Second)
	}()
}

// openConversation opens (or creates) an encrypted DM with userIDs.
// Several users get an encrypted group DM.
func (b *Backend) openConversation(userIDs []string, requestID uint64) core.Cmd {
	return func() core.Msg {
		ctx := b.ctx()
		if len(userIDs) == 0 {
			return ui.NewMessageFailedMsg{RequestID: requestID, Err: fmt.Errorf("no recipients")}
		}
		invite := make([]id.UserID, len(userIDs))
		for i, u := range userIDs {
			invite[i] = id.UserID(u)
		}
		if len(invite) == 1 {
			b.mu.Lock()
			var existing id.RoomID
			for _, r := range b.rooms {
				if r.DMUserID != nil && *r.DMUserID == invite[0] && r.Tombstone == nil {
					existing = r.ID
					break
				}
			}
			b.mu.Unlock()
			if existing != "" {
				return ui.NewMessageOpenedMsg{RoomID: string(existing), AlreadyOpen: true, UserIDs: userIDs, RequestID: requestID}
			}
		}
		resp, err := b.cli.Client.CreateRoom(ctx, &mautrix.ReqCreateRoom{
			Preset:   "trusted_private_chat",
			IsDirect: true,
			Invite:   invite,
			InitialState: []*event.Event{{
				Type:    event.StateEncryption,
				Content: event.Content{Parsed: &event.EncryptionEventContent{Algorithm: id.AlgorithmMegolmV1}},
			}},
		})
		if err != nil {
			return ui.NewMessageFailedMsg{RequestID: requestID, Err: err}
		}
		if len(invite) == 1 {
			if err := b.cli.ConvertToDM(ctx, resp.RoomID, invite[0]); err != nil {
				b.log.Warn().Err(err).Msg("marking new room as DM")
			}
		}
		// Wait for the room to arrive through sync so lookups (header
		// name, type) and the first send find it.
		for deadline := time.Now().Add(15 * time.Second); time.Now().Before(deadline); {
			if b.room(resp.RoomID) != nil {
				break
			}
			time.Sleep(100 * time.Millisecond)
		}
		return ui.NewMessageOpenedMsg{RoomID: string(resp.RoomID), UserIDs: userIDs, RequestID: requestID}
	}
}

func (b *Backend) profile(_ context.Context, teamID, userID string) (core.UserProfile, error) {
	p := core.UserProfile{
		UserID:      userID,
		TeamID:      teamID,
		DisplayName: b.DisplayName(userID),
	}
	if strings.HasPrefix(userID, "@") {
		if i := strings.IndexByte(userID, ':'); i > 1 {
			p.Handle = userID[1:i]
		} else {
			p.Handle = strings.TrimPrefix(userID, "@")
		}
	} else {
		p.Handle = userID
	}
	if p.DisplayName == "" {
		p.DisplayName = p.Handle
	}
	return p, nil
}

func (b *Backend) setFavourite(teamID ids.TeamID, roomID ids.RoomID, favourite bool) core.Cmd {
	mxRoomID := id.RoomID(string(roomID))
	tid := string(teamID)
	cid := string(roomID)
	return func() core.Msg {
		err := b.setFavouriteRoom(b.ctx(), mxRoomID, favourite)
		return ui.RoomFavouriteSetMsg{TeamID: tid, RoomID: cid, Favourite: favourite, Err: err}
	}
}

func (b *Backend) setMuted(teamID ids.TeamID, roomID ids.RoomID, muted bool) core.Cmd {
	mxRoomID := id.RoomID(string(roomID))
	tid := string(teamID)
	cid := string(roomID)
	return func() core.Msg {
		err := b.setMutedRoom(b.ctx(), mxRoomID, muted)
		return ui.RoomMutedSetMsg{TeamID: tid, RoomID: cid, Muted: muted, Err: err}
	}
}

func (b *Backend) setPresence(action core.PresenceAction, _ int) {
	if b.cli == nil || b.cli.Client == nil {
		return
	}
	var presence event.Presence
	switch action {
	case core.PresenceSetAway, core.PresenceSnooze, core.PresenceCustomSnooze:
		presence = event.PresenceUnavailable
	case core.PresenceSetOffline:
		presence = event.PresenceOffline
	case core.PresenceEndDND, core.PresenceSetActive, core.PresenceClearStatus:
		presence = event.PresenceOnline
	default:
		return
	}
	if action == core.PresenceClearStatus {
		b.send(ui.UserStatusChangeMsg{UserID: string(b.UserID())})
		go func() {
			ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
			defer cancel()
			_ = b.cli.Client.SetPresence(ctx, mautrix.ReqPresence{Presence: presence, StatusMsg: ""})
			_ = b.cli.Client.DeleteProfileField(ctx, "m.status")
		}()
		return
	}
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = b.cli.Client.SetPresence(ctx, mautrix.ReqPresence{Presence: presence})
	}()
}

func (b *Backend) setCustomStatus(text, emojiShortcode string, expiration int64) {
	if b.cli == nil || b.cli.Client == nil {
		return
	}
	text = strings.TrimSpace(text)
	emojiShortcode = strings.TrimSpace(emojiShortcode)
	glyph := ""
	if emojiShortcode != "" {
		name := strings.Trim(emojiShortcode, ":")
		if g, ok := emoji.ShortcodeGlyph(name); ok {
			glyph = g
		} else {
			glyph = emoji.Sprint(":" + name + ":")
			glyph = strings.TrimSpace(glyph)
			if glyph == ":"+name+":" {
				glyph = ""
			}
		}
	}
	msg := text
	if glyph != "" && text != "" {
		msg = glyph + " " + text
	} else if glyph != "" {
		msg = glyph
	}
	// Update local UI immediately.
	var expires time.Time
	if expiration > 0 {
		expires = time.Unix(expiration, 0)
	}
	b.send(ui.UserStatusChangeMsg{UserID: string(b.UserID()), Emoji: emojiShortcode, Text: text, Expires: expires})

	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		_ = b.cli.Client.SetPresence(ctx, mautrix.ReqPresence{Presence: event.PresenceOnline, StatusMsg: msg})
		if text == "" && glyph == "" {
			_ = b.cli.Client.DeleteProfileField(ctx, "m.status")
			return
		}
		// MSC4426 user status profile field.
		status := map[string]string{}
		if text != "" {
			status["text"] = text
		}
		if glyph != "" {
			status["emoji"] = glyph
		}
		// MSC4426 requires both text and emoji; only set when both are present.
		if status["text"] != "" && status["emoji"] != "" {
			_ = b.cli.Client.SetProfileField(ctx, "m.status", status)
		} else {
			// Keep status_msg for partial status, but remove MSC4426 field.
			_ = b.cli.Client.DeleteProfileField(ctx, "m.status")
		}
	}()
}
