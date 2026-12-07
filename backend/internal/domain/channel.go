package domain

import (
	"context"
	"errors"

	"github.com/google/uuid"
)

// Recipient is who a message goes to.
type Recipient struct {
	PhoneE164   string
	DisplayName string
	Email       string
}

// MediaRef points at a file on disk; media bytes never live in the DB.
type MediaRef struct {
	Kind     string // image | video
	Path     string
	MimeType string
	SHA256   string
	// CacheKey identifies identical content so a channel can upload it once
	// and reuse it for every guest of a campaign.
	CacheKey string
}

// RenderedMessage is a fully personalised message ready for a channel.
type RenderedMessage struct {
	Text  string
	Media []MediaRef
	// SenderDeviceID picks which linked device sends (user_whatsapp_devices.id).
	// Channels that need no sender ignore it.
	SenderDeviceID uuid.UUID
}

type SendResult struct {
	ProviderMessageID string
	// ManualURL is set by channels that need a human to tap Send (wa.me).
	ManualURL string
}

type Capabilities struct {
	SupportsImage    bool
	SupportsVideo    bool
	SupportsSchedule bool
	MaxTextLen       int
}

// Channel is the Strategy every messaging platform implements.
type Channel interface {
	Name() string
	Send(ctx context.Context, to Recipient, msg RenderedMessage) (SendResult, error)
	Capabilities() Capabilities
}

// Typed channel errors so callers can decide retry vs give up.
var (
	ErrRecipientNotOnChannel = errors.New("recipient not reachable on this channel")
	ErrChannelNotLinked      = errors.New("channel not linked")
	ErrChannelPaused         = errors.New("channel paused")
	ErrChannelNotConnected   = errors.New("channel temporarily not connected")
)

// ChannelRegistry looks up a Channel by name ("whatsapp", "whatsapp_link").
type ChannelRegistry interface {
	Get(name string) (Channel, bool)
}
