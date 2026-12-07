package service

import (
	"testing"
	"time"

	"github.com/swayam/guest-manager/internal/domain"
)

func TestSlugify(t *testing.T) {
	for in, want := range map[string]string{
		"Annual Meetup — Rina & Sam": "annual-meetup-rina-sam",
		"  Reception 2027!! ":        "reception-2027",
		"Marriage":                   "marriage",
	} {
		if got := Slugify(in); got != want {
			t.Errorf("Slugify(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestValidateEvent(t *testing.T) {
	start := time.Date(2026, 12, 11, 6, 0, 0, 0, time.UTC)
	ok := domain.Event{Name: "E", Type: domain.EventEngagement, Slug: "e", Timezone: "Asia/Kolkata", StartsAt: start, EndsAt: start.Add(time.Hour)}
	if err := validateEvent(ok); err != nil {
		t.Fatalf("valid event rejected: %v", err)
	}
	bad := ok
	bad.Timezone = "Mars/Base"
	if validateEvent(bad) == nil {
		t.Error("bad timezone accepted")
	}
	bad = ok
	bad.Slug = "Not A Slug"
	if validateEvent(bad) == nil {
		t.Error("bad slug accepted")
	}
}
