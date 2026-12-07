// Package channel holds the messaging adapters. Every platform implements
// domain.Channel and is registered in a Registry; services never import
// whatsmeow directly.
package channel

import "github.com/swayam/guest-manager/internal/domain"

// Channel names.
const (
	WhatsApp     = "whatsapp"
	WhatsAppLink = "whatsapp_link"
)

// Registry maps channel names to implementations.
type Registry struct{ m map[string]domain.Channel }

func NewRegistry() *Registry { return &Registry{m: map[string]domain.Channel{}} }

func (r *Registry) Register(ch domain.Channel) { r.m[ch.Name()] = ch }

func (r *Registry) Get(name string) (domain.Channel, bool) {
	ch, ok := r.m[name]
	return ch, ok
}
