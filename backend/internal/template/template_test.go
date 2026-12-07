package template

import (
	"strings"
	"testing"
	"time"
)

var sample = EventInfo{
	Name: "Annual Meetup", Slug: "annual-meetup",
	StartsAt: time.Date(2026, 3, 14, 6, 0, 0, 0, time.UTC), EndsAt: time.Date(2026, 3, 14, 9, 30, 0, 0, time.UTC),
	Timezone: "Asia/Kolkata", VenueName: "Grand Hall", VenueAddress: "12 Main Street, City",
	MapURL: "https://maps.example/x",
}

func TestRenderInvite(t *testing.T) {
	out := Renderer{PublicBaseURL: "https://invite.example.com/"}.Render(DefaultInvite, sample, " Mausi ")
	for _, want := range []string{
		"Namaskar Mausi 🙏", "📅 Saturday, 14 March 2026", "⏰ 11:30 AM – 3 PM IST",
		"📍 Grand Hall, 12 Main Street, City",
		"Add to your Google Calendar: https://invite.example.com/c/annual-meetup",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("rendered invite missing %q:\n%s", want, out)
		}
	}
	if strings.Contains(out, "{{") {
		t.Errorf("unrendered placeholder left:\n%s", out)
	}
}

func TestGoogleCalendarURL(t *testing.T) {
	u := GoogleCalendarURL(sample)
	if !strings.Contains(u, "dates=20260314T060000Z%2F20260314T093000Z") || !strings.Contains(u, "ctz=Asia%2FKolkata") {
		t.Errorf("unexpected URL %s", u)
	}
}

func TestICSAndUnknown(t *testing.T) {
	ics := ICS(sample, "invite.example.com", time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC))
	if !strings.Contains(ics, "DTSTART:20260314T060000Z\r\n") || !strings.Contains(ics, `SUMMARY:Annual Meetup`) {
		t.Errorf("bad ics:\n%s", ics)
	}
	if got := Unknown("Hi {{display_name}} {{ guest }} {{venue}}"); len(got) != 1 || got[0] != "guest" {
		t.Errorf("Unknown = %v", got)
	}
}
