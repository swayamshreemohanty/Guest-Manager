package service

import (
	"testing"
	"time"
)

func TestQuietWait(t *testing.T) {
	ist, _ := time.LoadLocation("Asia/Kolkata")
	at := func(h, m int) time.Time { return time.Date(2026, 12, 8, h, m, 0, 0, ist) }
	cases := []struct {
		now  time.Time
		want time.Duration
	}{
		{at(10, 0), 0},
		{at(21, 29), 0},
		{at(21, 30), 10*time.Hour + 30*time.Minute},
		{at(23, 0), 9 * time.Hour},
		{at(7, 59), time.Minute},
		{at(8, 0), 0},
	}
	for _, c := range cases {
		if got := QuietWait(c.now.UTC(), "21:30", "08:00", "Asia/Kolkata", false); got != c.want {
			t.Errorf("QuietWait(%s) = %v, want %v", c.now.Format("15:04"), got, c.want)
		}
	}
	if got := QuietWait(at(12, 30), "12:00", "13:00", "Asia/Kolkata", false); got != 30*time.Minute {
		t.Errorf("same-day window: got %v", got)
	}
	if got := QuietWait(at(23, 0), "21:30", "08:00", "Asia/Kolkata", true); got < 9*time.Hour || got >= 9*time.Hour+5*time.Minute {
		t.Errorf("jitter out of range: %v", got)
	}
}

func TestStaggerPlan(t *testing.T) {
	plan := StaggerPlan(120)
	if plan[0] != 0 {
		t.Fatalf("first message should go at once, got %v", plan[0])
	}
	for i := 1; i < len(plan); i++ {
		gap := plan[i] - plan[i-1]
		if i%50 == 0 {
			if gap < 8*time.Minute {
				t.Fatalf("expected a break before message %d, gap %v", i, gap)
			}
			continue
		}
		if gap < 8*time.Second || gap > 20*time.Second {
			t.Fatalf("gap %d = %v outside 8–20 s", i, gap)
		}
	}
	// ≤150 in any hour: 120 messages with two breaks must take > 40 min.
	if plan[len(plan)-1] < 40*time.Minute {
		t.Fatalf("plan too fast: %v", plan[len(plan)-1])
	}
}

func TestEligibleAtCreate(t *testing.T) {
	if !eligibleAtCreate("invite", "draft", false) || eligibleAtCreate("invite", "sent", false) || eligibleAtCreate("invite", "queued", false) {
		t.Error("invite eligibility wrong")
	}
	if eligibleAtCreate("reminder", "draft", false) || !eligibleAtCreate("reminder", "read", false) {
		t.Error("reminder eligibility wrong")
	}
}

func TestResendEligibility(t *testing.T) {
	for _, st := range []string{"draft", "failed", "sent", "delivered", "read", "skipped"} {
		if !eligibleAtCreate("invite", st, true) {
			t.Errorf("resend should include %s", st)
		}
	}
	if eligibleAtCreate("invite", "queued", true) {
		t.Error("a guest already in flight must never be queued twice")
	}
}
