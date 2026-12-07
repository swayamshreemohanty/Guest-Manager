package channel

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/google/uuid"

	"github.com/swayam/guest-manager/internal/domain"
)

type clock struct{ t time.Time }

func (c *clock) now() time.Time { return c.t }

func testGate(p ThrottlePolicy) (*Gate, *clock) {
	c := &clock{t: time.Date(2026, 12, 8, 4, 30, 0, 0, time.UTC)}
	g := NewGate(p, nil)
	g.now = c.now
	return g, c
}

func TestGateGapAndSerialisation(t *testing.T) {
	g, c := testGate(DefaultPolicy(150))
	dev := uuid.New()
	ctx := context.Background()

	wait, release, err := g.Reserve(ctx, dev)
	if err != nil || wait != 0 {
		t.Fatalf("first send should go now, got wait=%v err=%v", wait, err)
	}
	// A second send while the first is in flight is told to come back.
	if _, _, err := g.Reserve(ctx, dev); !errors.As(err, new(ThrottledError)) {
		t.Fatalf("expected ThrottledError while busy, got %v", err)
	}
	// Another device is not affected.
	if w, rel, err := g.Reserve(ctx, uuid.New()); err != nil || w != 0 {
		t.Fatalf("other device blocked: %v %v", w, err)
	} else {
		rel(false)
	}
	release(true)

	wait, release, err = g.Reserve(ctx, dev)
	if err != nil {
		t.Fatal(err)
	}
	if wait < 8*time.Second || wait > 20*time.Second {
		t.Fatalf("gap %v outside 8–20 s", wait)
	}
	release(false) // nothing sent: gap unchanged
	c.t = c.t.Add(21 * time.Second)
	if wait, release, err = g.Reserve(ctx, dev); err != nil || wait != 0 {
		t.Fatalf("after the gap expected no wait, got %v %v", wait, err)
	}
	release(true)
}

func TestGateBreakAfterBurst(t *testing.T) {
	p := DefaultPolicy(150)
	p.BurstSize = 3
	g, c := testGate(p)
	dev := uuid.New()
	ctx := context.Background()
	for i := 0; i < 3; i++ {
		_, rel, err := g.Reserve(ctx, dev)
		if err != nil {
			t.Fatalf("send %d: %v", i, err)
		}
		rel(true)
		c.t = c.t.Add(21 * time.Second)
	}
	_, _, err := g.Reserve(ctx, dev)
	var te ThrottledError
	if !errors.As(err, &te) || te.RetryAfter < 7*time.Minute {
		t.Fatalf("expected a long break after the burst, got %v", err)
	}
}

func TestGateHourlyCap(t *testing.T) {
	p := DefaultPolicy(2)
	g, c := testGate(p)
	dev := uuid.New()
	ctx := context.Background()
	start := c.t
	for i := 0; i < 2; i++ {
		_, rel, err := g.Reserve(ctx, dev)
		if err != nil {
			t.Fatal(err)
		}
		rel(true)
		c.t = c.t.Add(30 * time.Second)
	}
	_, _, err := g.Reserve(ctx, dev)
	var te ThrottledError
	if !errors.As(err, &te) {
		t.Fatalf("expected cap, got %v", err)
	}
	if got := c.t.Add(te.RetryAfter); !got.Equal(start.Add(time.Hour)) {
		t.Fatalf("cap should lift one hour after the first send, lifts at %v", got)
	}
}

func TestGateSeedsAfterRestart(t *testing.T) {
	c := &clock{t: time.Date(2026, 12, 8, 4, 30, 0, 0, time.UTC)}
	g := NewGate(DefaultPolicy(150), func(context.Context, uuid.UUID) ([]time.Time, error) {
		return []time.Time{c.t.Add(-2 * time.Second)}, nil
	})
	g.now = c.now
	wait, rel, err := g.Reserve(context.Background(), uuid.New())
	if err != nil || wait < 6*time.Second {
		t.Fatalf("restart should respect the last send, got wait=%v err=%v", wait, err)
	}
	rel(false)
}

type fakeChannel struct{ sends int }

func (f *fakeChannel) Name() string                      { return "fake" }
func (f *fakeChannel) Capabilities() domain.Capabilities { return domain.Capabilities{} }
func (f *fakeChannel) Send(context.Context, domain.Recipient, domain.RenderedMessage) (domain.SendResult, error) {
	f.sends++
	return domain.SendResult{ProviderMessageID: "x"}, nil
}

func TestPausableChannel(t *testing.T) {
	inner := &fakeChannel{}
	paused := true
	ch := NewPausable(inner, func(context.Context, uuid.UUID) (bool, error) { return paused, nil })
	if _, err := ch.Send(context.Background(), domain.Recipient{}, domain.RenderedMessage{}); !errors.Is(err, domain.ErrChannelPaused) {
		t.Fatalf("expected paused, got %v", err)
	}
	paused = false
	if _, err := ch.Send(context.Background(), domain.Recipient{}, domain.RenderedMessage{}); err != nil || inner.sends != 1 {
		t.Fatalf("expected one send, got %v (%d)", err, inner.sends)
	}
}

func TestWaMeURL(t *testing.T) {
	got := WaMeURL("919876543210", "Namaskar Mausi 🙏\nSee you & family")
	want := "https://wa.me/919876543210?text=Namaskar%20Mausi%20%F0%9F%99%8F%0ASee%20you%20%26%20family"
	if got != want {
		t.Fatalf("got %s", got)
	}
	res, err := LinkChannel{}.Send(context.Background(), domain.Recipient{PhoneE164: "+31612345678"}, domain.RenderedMessage{Text: "Hi"})
	if err != nil || res.ManualURL != "https://wa.me/31612345678?text=Hi" {
		t.Fatalf("link channel: %v %q", err, res.ManualURL)
	}
}
