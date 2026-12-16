// internal/ui/selfsend.go
//
// Self-originated send tracking, used to suppress Matrix WebSocket echoes
// of mtx-posted messages so the optimistic-instant-display path is the
// sole renderer.
//
// Phase 2b of the SOLID refactor of internal/ui/app.go: extracts the
// trio of dedup primitives that previously lived on App (selfSentTSes,
// lastSelfSendByRoom, localTSCounter) into a self-contained
// information holder.
//
// Two dedup windows cooperate:
//
//  1. InFlight(roomID) — room-level, time-based: covers the
//     gap between SendMessageMsg dispatch (we call MarkInFlight) and
//     the matching chat.postMessage HTTP response landing. Drops
//     self-user WS echoes that arrive before we know the
//     authoritative TS.
//
//  2. IsSelfSent(ts) — TS-level, exact match: applies after we know
//     the authoritative TS (RecordSent has been called from
//     MessageSentMsg / ThreadReplySentMsg). Drops any late WS echo
//     that carries that TS.
//
// NextLocalTS mints unique "local:<counter>" placeholder IDs for the
// optimistic rows added at send time, before chat.postMessage returns.
package ui

import (
	"fmt"
	"time"
)

// selfSendWindow is the maximum time we expect between a user's mtx-
// originated send (SendMessageMsg / EditMessageMsg / etc. dispatch) and
// the matching chat.postMessage HTTP response landing as MessageSentMsg.
// While MarkInFlight has been called within this window for a room,
// NewMessageMsg suppresses self-user echoes for that room to avoid
// the visible flicker between WS echo and HTTP response.
const selfSendWindow = 3 * time.Second

// selfSendPendingLimit bounds how long a send that has not answered yet
// keeps self-user echoes on its room suppressed (BeginSend). A message
// with links first waits up to 3s for the apps' previews (internal/matrix
// linkChipWait) before chat.postMessage even starts, so its echo can land
// well past selfSendWindow; the limit stops a send whose answer never
// arrives from hiding the room's self-user messages for good.
const selfSendPendingLimit = 15 * time.Second

// selfSendDedup tracks self-originated sends. See package comment.
type selfSendDedup struct {
	// sentTSes records authoritative TSes the App has just observed
	// via MessageSentMsg / ThreadReplySentMsg. WS echoes carrying any
	// of these are dropped.
	sentTSes map[string]time.Time

	// lastSendByRoom records the wall clock of the last MarkInFlight
	// call per room; checked against selfSendWindow.
	//
	// Cross-session messages (sent from the official Matrix client while
	// mtx is open) do NOT update this map and continue to display via
	// the normal WS-echo path.
	lastSendByRoom map[string]time.Time

	// localTSCounter is incremented per optimistic-placeholder message
	// so each one carries a unique TS-shaped ("local:<counter>") id.
	// SendMessageMsg / SendThreadReplyMsg use this to mint a placeholder
	// id; MessageSentMsg / ThreadReplySentMsg uses it to swap the
	// placeholder for the authoritative Matrix-assigned TS once the
	// chat.postMessage HTTP response arrives.
	localTSCounter uint64

	// pendingByRoom counts the sends per room that BeginSend
	// started and EndSend has not yet ended.
	pendingByRoom map[string]int

	// now is time.Now, replaced in tests.
	now func() time.Time
}

func newSelfSendDedup() *selfSendDedup {
	return &selfSendDedup{
		sentTSes:       make(map[string]time.Time),
		lastSendByRoom: make(map[string]time.Time),
		pendingByRoom:  make(map[string]int),
		now:            time.Now,
	}
}

// MarkInFlight records that the user just submitted a mtx-originated
// send (chat.postMessage / chat.update / thread reply) for roomID.
// While the timestamp is within selfSendWindow, the WS echo for self-
// user messages on this room is dropped so the optimistic path is
// the sole renderer (and we don't flicker through Matrix's normalised
// text).
func (d *selfSendDedup) MarkInFlight(roomID string) {
	if roomID == "" {
		return
	}
	d.lastSendByRoom[roomID] = d.now()
}

// BeginSend is MarkInFlight for a new message or reply, whose answer
// (MessageSentMsg / MessageSendFailedMsg, ThreadReplySentMsg /
// ThreadReplySendFailedMsg) calls EndSend. Until then the room stays
// in flight past selfSendWindow, up to selfSendPendingLimit; afterwards
// IsSelfSent covers the echo, and other self-user messages show again.
func (d *selfSendDedup) BeginSend(roomID string) {
	if roomID == "" {
		return
	}
	d.MarkInFlight(roomID)
	d.pendingByRoom[roomID]++
}

// EndSend records that one of roomID's sends has answered.
func (d *selfSendDedup) EndSend(roomID string) {
	if d.pendingByRoom[roomID] > 1 {
		d.pendingByRoom[roomID]--
		return
	}
	delete(d.pendingByRoom, roomID)
}

// InFlight reports whether the user submitted an mtx-originated send
// for roomID within the last selfSendWindow, or one that has not
// answered yet within selfSendPendingLimit. Cross-session sends (e.g.
// from the official Matrix client) never update the maps, so their WS
// echoes are not suppressed outside those windows.
func (d *selfSendDedup) InFlight(roomID string) bool {
	t, ok := d.lastSendByRoom[roomID]
	if !ok {
		return false
	}
	since := d.now().Sub(t)
	if since < selfSendWindow {
		return true
	}
	return d.pendingByRoom[roomID] > 0 && since < selfSendPendingLimit
}

// RecordSent marks a message TS as one the user just posted from this
// session, so the WS echo (if any) can be skipped to avoid double-
// rendering. Old entries are GC'd opportunistically; even if they
// leak, they're tiny and only checked when echoes arrive.
func (d *selfSendDedup) RecordSent(ts string) {
	if ts == "" {
		return
	}
	d.sentTSes[ts] = d.now()
	// Opportunistic cleanup: drop entries older than 5 minutes. WS
	// echoes arrive within seconds; anything older is stale.
	if len(d.sentTSes) > 64 {
		cutoff := d.now().Add(-5 * time.Minute)
		for k, v := range d.sentTSes {
			if v.Before(cutoff) {
				delete(d.sentTSes, k)
			}
		}
	}
}

// IsSelfSent reports whether ts matches a message we recently posted
// from this session.
func (d *selfSendDedup) IsSelfSent(ts string) bool {
	if ts == "" {
		return false
	}
	_, ok := d.sentTSes[ts]
	return ok
}

// NextLocalTS mints a unique placeholder id for an optimistic instant-
// display message. The "local:" prefix makes it trivially distinguishable
// from a Matrix-assigned TS (which is always of the form
// "<seconds>.<microseconds>").
func (d *selfSendDedup) NextLocalTS() string {
	d.localTSCounter++
	return fmt.Sprintf("local:%d", d.localTSCounter)
}
