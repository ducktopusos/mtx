package ui

import (
	"io"

	"mtx/internal/ui/imgrender"
	"mtx/internal/ui/messages"
	"mtx/internal/ui/messages/blockkit"
)

// appBlocksRenderContext is the block render context for app-owned surfaces.
func (a *App) appBlocksRenderContext() blockkit.Context {
	rc := a.messagepane.DraftRenderContext()
	rc.Images = imgrender.NewRenderer()
	var flushes []func(io.Writer) error
	return messages.BlockkitContext(messages.MessageItem{}, rc, &flushes)
}
