package channel

import (
	"context"
	"errors"
	"fmt"
	"math/rand/v2"
	"sync"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

// ThrottlePolicy is the per-sender-number WhatsApp safety policy.
type ThrottlePolicy struct {
	MinGap, MaxGap     time.Duration // random gap between two sends
	PerHour            int           // hard cap in any rolling hour
	BurstSize          int           // pause after this many sends...
	BreakMin, BreakMax time.Duration // ...for this long
	MaxInlineWait      time.Duration // waits longer than this are returned as ThrottledError
}

// DefaultPolicy: 8–20 s gaps, ≤150/hour, an 8–12 minute break after every 50.
func DefaultPolicy(perHour int) ThrottlePolicy {
	if perHour <= 0 || perHour > 150 {
		perHour = 150
	}
	return ThrottlePolicy{
		MinGap: 8 * time.Second, MaxGap: 20 * time.Second, PerHour: perHour,
		BurstSize: 50, BreakMin: 8 * time.Minute, BreakMax: 12 * time.Minute,
		MaxInlineWait: 25 * time.Second,
	}
}

func between(lo, hi time.Duration) time.Duration {
	if hi <= lo {
		return lo
	}
	return lo + rand.N(hi-lo)
}

// ThrottledError tells the caller to come back after RetryAfter (River snooze).
type ThrottledError struct{ RetryAfter time.Duration }

func (e ThrottledError) RetryAfterDuration() time.Duration { return e.RetryAfter }

func (e ThrottledError) Error() string {
	return fmt.Sprintf("throttled, retry in %s", e.RetryAfter.Round(time.Second))
}

type deviceState struct {
	seeded     bool
	busy       bool
	last       time.Time
	gap        time.Duration
	sent       []time.Time
	sinceBreak int
	breakUntil time.Time
}

// Gate keeps the throttle state of every sender device. Sends from one device
// are serialised; different devices do not slow each other down.
type Gate struct {
	mu     sync.Mutex
	policy ThrottlePolicy
	state  map[uuid.UUID]*deviceState
	seed   func(ctx context.Context, device uuid.UUID) ([]time.Time, error)
	now    func() time.Time
}

// NewGate; seed loads recent send times after a restart (may be nil).
func NewGate(p ThrottlePolicy, seed func(ctx context.Context, device uuid.UUID) ([]time.Time, error)) *Gate {
	return &Gate{policy: p, state: map[uuid.UUID]*deviceState{}, seed: seed, now: time.Now}
}

// SetPerHour updates the hourly cap (from app settings).
func (g *Gate) SetPerHour(n int) {
	if n <= 0 || n > 150 {
		return
	}
	g.mu.Lock()
	g.policy.PerHour = n
	g.mu.Unlock()
}

// Reserve returns how long to wait before sending and a release func that
// must be called after the attempt. If the wait is longer than
// MaxInlineWait (or another send of this device is in flight) it returns a
// ThrottledError and no reservation.
func (g *Gate) Reserve(ctx context.Context, device uuid.UUID) (time.Duration, func(sent bool), error) {
	g.mu.Lock()
	defer g.mu.Unlock()
	st := g.state[device]
	if st == nil {
		st = &deviceState{}
		g.state[device] = st
	}
	if !st.seeded && g.seed != nil {
		if ts, err := g.seed(ctx, device); err == nil {
			st.sent = ts
			if len(ts) > 0 {
				st.last = ts[len(ts)-1]
				st.gap = between(g.policy.MinGap, g.policy.MaxGap)
				st.sinceBreak = len(ts) % g.policy.BurstSize
			}
		}
	}
	st.seeded = true
	if st.busy {
		return 0, nil, ThrottledError{RetryAfter: between(3*time.Second, 8*time.Second)}
	}
	now := g.now()
	cut := now.Add(-time.Hour)
	for len(st.sent) > 0 && !st.sent[0].After(cut) {
		st.sent = st.sent[1:]
	}
	ready := st.last.Add(st.gap)
	if st.breakUntil.After(ready) {
		ready = st.breakUntil
	}
	if len(st.sent) >= g.policy.PerHour {
		if t := st.sent[len(st.sent)-g.policy.PerHour].Add(time.Hour); t.After(ready) {
			ready = t
		}
	}
	wait := ready.Sub(now)
	if wait < 0 {
		wait = 0
	}
	if wait > g.policy.MaxInlineWait {
		return wait, nil, ThrottledError{RetryAfter: wait}
	}
	st.busy = true
	return wait, func(sent bool) { g.release(device, sent) }, nil
}

func (g *Gate) release(device uuid.UUID, sent bool) {
	g.mu.Lock()
	defer g.mu.Unlock()
	st := g.state[device]
	st.busy = false
	if !sent {
		return
	}
	now := g.now()
	st.last = now
	st.sent = append(st.sent, now)
	st.gap = between(g.policy.MinGap, g.policy.MaxGap)
	st.sinceBreak++
	if st.sinceBreak >= g.policy.BurstSize {
		st.sinceBreak = 0
		st.breakUntil = now.Add(between(g.policy.BreakMin, g.policy.BreakMax))
	}
}

// RateLimitedChannel is a decorator that applies the Gate to any channel.
type RateLimitedChannel struct {
	domain.Channel
	gate *Gate
}

func NewRateLimited(inner domain.Channel, gate *Gate) *RateLimitedChannel {
	return &RateLimitedChannel{Channel: inner, gate: gate}
}

func (c *RateLimitedChannel) Send(ctx context.Context, to domain.Recipient, msg domain.RenderedMessage) (domain.SendResult, error) {
	wait, release, err := c.gate.Reserve(ctx, msg.SenderDeviceID)
	if err != nil {
		return domain.SendResult{}, err
	}
	sent := false
	defer func() { release(sent) }()
	if wait > 0 {
		t := time.NewTimer(wait)
		select {
		case <-ctx.Done():
			t.Stop()
			return domain.SendResult{}, ctx.Err()
		case <-t.C:
		}
	}
	res, err := c.Channel.Send(ctx, to, msg)
	// A failed attempt still counts as traffic unless nothing left the server.
	sent = err == nil || !(errors.Is(err, domain.ErrChannelPaused) || errors.Is(err, domain.ErrChannelNotLinked) ||
		errors.Is(err, domain.ErrChannelNotConnected) || errors.Is(err, domain.ErrRecipientNotOnChannel))
	return res, err
}

// PausableChannel checks the kill switch and the device's own pause right
// before every send, so pausing takes effect for messages already queued.
type PausableChannel struct {
	domain.Channel
	paused func(ctx context.Context, device uuid.UUID) (bool, error)
}

func NewPausable(inner domain.Channel, paused func(ctx context.Context, device uuid.UUID) (bool, error)) *PausableChannel {
	return &PausableChannel{Channel: inner, paused: paused}
}

func (c *PausableChannel) Send(ctx context.Context, to domain.Recipient, msg domain.RenderedMessage) (domain.SendResult, error) {
	p, err := c.paused(ctx, msg.SenderDeviceID)
	if err != nil {
		return domain.SendResult{}, err
	}
	if p {
		return domain.SendResult{}, domain.ErrChannelPaused
	}
	return c.Channel.Send(ctx, to, msg)
}
