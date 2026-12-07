package service

import (
	"math/rand/v2"
	"time"
)

// QuietWait returns how long a send due at now must wait because of quiet
// hours (e.g. 21:30–08:00 in tz). Zero means send now. A small random
// jitter (0–5 min) is added so queued jobs do not all wake at 08:00 sharp.
func QuietWait(now time.Time, start, end, tz string, jitter bool) time.Duration {
	loc, err := time.LoadLocation(tz)
	if err != nil {
		loc = time.UTC
	}
	s, err1 := time.Parse("15:04", start)
	e, err2 := time.Parse("15:04", end)
	if err1 != nil || err2 != nil || start == end {
		return 0
	}
	local := now.In(loc)
	mins := local.Hour()*60 + local.Minute()
	sm, em := s.Hour()*60+s.Minute(), e.Hour()*60+e.Minute()
	var inQuiet bool
	if sm < em { // same-day window, e.g. 13:00–14:00
		inQuiet = mins >= sm && mins < em
	} else { // wraps midnight, e.g. 21:30–08:00
		inQuiet = mins >= sm || mins < em
	}
	if !inQuiet {
		return 0
	}
	endToday := time.Date(local.Year(), local.Month(), local.Day(), e.Hour(), e.Minute(), 0, 0, loc)
	if !endToday.After(local) {
		endToday = endToday.AddDate(0, 0, 1)
	}
	wait := endToday.Sub(local)
	if jitter {
		wait += rand.N(5 * time.Minute)
	}
	return wait
}

// StaggerPlan returns send offsets for n messages from one number: a random
// 8–20 s gap between messages and an 8–12 minute break after every 50. The
// throttle gate enforces the same limits at send time; this plan only spreads
// the jobs out so they do not all wake at once.
func StaggerPlan(n int) []time.Duration {
	out := make([]time.Duration, n)
	var at time.Duration
	for i := range n {
		if i > 0 {
			at += 8*time.Second + rand.N(12*time.Second)
			if i%50 == 0 {
				at += 8*time.Minute + rand.N(4*time.Minute)
			}
		}
		out[i] = at
	}
	return out
}
