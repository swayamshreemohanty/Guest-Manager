// Package template renders message templates and builds calendar links.
// It only renders; it never sends.
package template

import (
	"fmt"
	"net/url"
	"regexp"
	"sort"
	"strings"
	"time"
)

// Placeholders supported in templates, in display order.
var Placeholders = []string{"display_name", "event_name", "date", "time", "venue", "map_link", "calendar_link"}

var placeholderRe = regexp.MustCompile(`\{\{\s*([a-z_]+)\s*\}\}`)

// EventInfo is what the renderer needs about an event.
type EventInfo struct {
	Name         string
	Slug         string
	StartsAt     time.Time
	EndsAt       time.Time
	Timezone     string
	VenueName    string
	VenueAddress string
	MapURL       string
	Description  string
}

const DefaultInvite = `Namaskar {{display_name}} 🙏

With the blessings of our elders, we warmly invite you to the *{{event_name}}*

📅 {{date}}
⏰ {{time}}
📍 {{venue}}
🗺️ Directions: {{map_link}}

Add to your Google Calendar: {{calendar_link}}

Your presence will make the day complete.`

const DefaultReminder = `Namaskar {{display_name}}, a gentle reminder about *{{event_name}}* on {{date}} at {{time}}, at {{venue}}. Directions: {{map_link}}. We look forward to seeing you!`

// Unknown returns placeholders in body that the renderer does not know.
func Unknown(body string) []string {
	known := map[string]bool{}
	for _, p := range Placeholders {
		known[p] = true
	}
	set := map[string]bool{}
	for _, m := range placeholderRe.FindAllStringSubmatch(body, -1) {
		if !known[m[1]] {
			set[m[1]] = true
		}
	}
	out := make([]string, 0, len(set))
	for k := range set {
		out = append(out, k)
	}
	sort.Strings(out)
	return out
}

// Renderer fills placeholders for one guest.
type Renderer struct {
	PublicBaseURL string // e.g. https://invite.example.com; empty = full Google URL
}

func (r Renderer) Values(e EventInfo, displayName string) map[string]string {
	loc, err := time.LoadLocation(e.Timezone)
	if err != nil {
		loc = time.UTC
	}
	start, end := e.StartsAt.In(loc), e.EndsAt.In(loc)
	venue := e.VenueName
	if e.VenueAddress != "" {
		if venue != "" {
			venue += ", "
		}
		venue += e.VenueAddress
	}
	return map[string]string{
		"display_name":  strings.TrimSpace(displayName),
		"event_name":    e.Name,
		"date":          start.Format("Monday, 2 January 2006"),
		"time":          fmt.Sprintf("%s – %s %s", clock(start), clock(end), tzAbbrev(start)),
		"venue":         venue,
		"map_link":      e.MapURL,
		"calendar_link": r.CalendarLink(e),
	}
}

func (r Renderer) Render(body string, e EventInfo, displayName string) string {
	vals := r.Values(e, displayName)
	return placeholderRe.ReplaceAllStringFunc(body, func(m string) string {
		key := placeholderRe.FindStringSubmatch(m)[1]
		if v, ok := vals[key]; ok {
			return v
		}
		return m
	})
}

// CalendarLink returns the short /c/{slug} link when a public URL is set,
// otherwise the full Google Calendar URL.
func (r Renderer) CalendarLink(e EventInfo) string {
	if r.PublicBaseURL != "" && e.Slug != "" {
		return strings.TrimRight(r.PublicBaseURL, "/") + "/c/" + e.Slug
	}
	return GoogleCalendarURL(e)
}

// GoogleCalendarURL builds an "add event" link; no API or OAuth needed.
func GoogleCalendarURL(e EventInfo) string {
	const f = "20060102T150405Z"
	details := e.Description
	if e.MapURL != "" {
		if details != "" {
			details += "\n\n"
		}
		details += "Directions: " + e.MapURL
	}
	loc := e.VenueName
	if e.VenueAddress != "" {
		if loc != "" {
			loc += ", "
		}
		loc += e.VenueAddress
	}
	q := url.Values{}
	q.Set("action", "TEMPLATE")
	q.Set("text", e.Name)
	q.Set("dates", e.StartsAt.UTC().Format(f)+"/"+e.EndsAt.UTC().Format(f))
	q.Set("ctz", e.Timezone)
	q.Set("location", loc)
	q.Set("details", details)
	return "https://calendar.google.com/calendar/render?" + q.Encode()
}

// ICS returns an RFC 5545 calendar file for the event.
func ICS(e EventInfo, uidHost string, now time.Time) string {
	const f = "20060102T150405Z"
	esc := func(s string) string {
		r := strings.NewReplacer(`\`, `\\`, ";", `\;`, ",", `\,`, "\n", `\n`)
		return r.Replace(s)
	}
	loc := e.VenueName
	if e.VenueAddress != "" {
		loc = strings.TrimPrefix(loc+", "+e.VenueAddress, ", ")
	}
	desc := e.Description
	if e.MapURL != "" {
		desc = strings.TrimSpace(desc + "\nDirections: " + e.MapURL)
	}
	lines := []string{
		"BEGIN:VCALENDAR", "VERSION:2.0", "PRODID:-//Guest Manager//EN", "CALSCALE:GREGORIAN", "METHOD:PUBLISH",
		"BEGIN:VEVENT",
		"UID:" + e.Slug + "@" + uidHost,
		"DTSTAMP:" + now.UTC().Format(f),
		"DTSTART:" + e.StartsAt.UTC().Format(f),
		"DTEND:" + e.EndsAt.UTC().Format(f),
		"SUMMARY:" + esc(e.Name),
		"LOCATION:" + esc(loc),
		"DESCRIPTION:" + esc(desc),
	}
	if e.MapURL != "" {
		lines = append(lines, "URL:"+e.MapURL)
	}
	lines = append(lines, "BEGIN:VALARM", "TRIGGER:-PT3H", "ACTION:DISPLAY", "DESCRIPTION:"+esc(e.Name), "END:VALARM",
		"END:VEVENT", "END:VCALENDAR")
	return strings.Join(lines, "\r\n") + "\r\n"
}

func clock(t time.Time) string {
	if t.Minute() == 0 {
		return t.Format("3 PM")
	}
	return t.Format("3:04 PM")
}

func tzAbbrev(t time.Time) string {
	name, _ := t.Zone()
	if name == "" || strings.HasPrefix(name, "+") || strings.HasPrefix(name, "-") {
		if t.Location().String() == "Asia/Kolkata" {
			return "IST"
		}
		return t.Format("MST")
	}
	return name
}
