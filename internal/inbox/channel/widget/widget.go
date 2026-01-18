// Package widget provides functionality for a widget inbox channel.
package widget

import (
	"context"

	"github.com/abhinavxd/libredesk/internal/conversation/models"
	"github.com/abhinavxd/libredesk/internal/inbox"
	imodels "github.com/abhinavxd/libredesk/internal/inbox/models"
	"github.com/zerodha/logf"
)

const (
	ChannelWidget = "widget"
)

// Widget represents the widget inbox channel.
type Widget struct {
	id           int
	lo           *logf.Logger
	messageStore inbox.MessageStore
	userStore    inbox.UserStore
	config       imodels.WidgetConfig
}

// Opts holds the options required for the widget inbox.
type Opts struct {
	ID     int
	Config imodels.WidgetConfig
	Lo     *logf.Logger
}

// New returns a new instance of the widget inbox.
func New(store inbox.MessageStore, userStore inbox.UserStore, opts Opts) (*Widget, error) {
	w := &Widget{
		id:           opts.ID,
		lo:           opts.Lo,
		messageStore: store,
		userStore:    userStore,
		config:       opts.Config,
	}
	return w, nil
}

// Identifier returns the unique identifier of the inbox which is the database ID.
func (w *Widget) Identifier() int {
	return w.id
}

// Receive starts receiving messages for widget channel.
// Widget channel doesn't actively receive messages (they come via HTTP webhook),
// so this is a no-op.
func (w *Widget) Receive(ctx context.Context) error {
	// Widget channel receives messages via HTTP webhook, not polling
	// So this method doesn't need to do anything
	<-ctx.Done()
	return nil
}

// Send sends a message through the widget channel.
// For widget channel, this could send messages back via webhook or polling mechanism.
// For now, this is a placeholder implementation.
func (w *Widget) Send(message models.Message) error {
	// For widget channel, we don't have a direct "sender" callback yet.
	// We just mark it as sent so it appears in the conversation history for the widget to fetch.
	w.lo.Debug("widget message marked as sent", "message_id", message.ID, "inbox_id", w.id)
	return nil
}

// Close closes the widget channel.
func (w *Widget) Close() error {
	// Nothing to close for widget channel
	return nil
}

// FromAddress returns the from address for this inbox.
// Widget channel doesn't have a traditional "from" address.
func (w *Widget) FromAddress() string {
	return ""
}

// Channel returns the channel name for this inbox.
func (w *Widget) Channel() string {
	return ChannelWidget
}
