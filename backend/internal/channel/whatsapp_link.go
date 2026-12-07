package channel

import (
	"context"
	"net/url"
	"strings"

	"github.com/swayam/guest-manager/internal/domain"
)

// LinkChannel is the manual fallback: it sends nothing and returns a wa.me
// link that opens WhatsApp with the text pre-filled; a person taps Send.
type LinkChannel struct{}

func (LinkChannel) Name() string { return WhatsAppLink }

func (LinkChannel) Capabilities() domain.Capabilities {
	return domain.Capabilities{MaxTextLen: 4096}
}

func (LinkChannel) Send(_ context.Context, to domain.Recipient, msg domain.RenderedMessage) (domain.SendResult, error) {
	digits := strings.TrimPrefix(to.PhoneE164, "+")
	if digits == "" {
		return domain.SendResult{}, domain.ErrRecipientNotOnChannel
	}
	return domain.SendResult{ManualURL: WaMeURL(digits, msg.Text)}, nil
}

// WaMeURL builds https://wa.me/<digits>?text=<encoded>.
func WaMeURL(digits, text string) string {
	u := "https://wa.me/" + digits
	if text != "" {
		u += "?text=" + url.QueryEscape(text)
	}
	// wa.me expects %20, not +, for spaces.
	return strings.ReplaceAll(u, "+", "%20")
}
