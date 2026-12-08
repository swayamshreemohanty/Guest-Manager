# Features

Feature matrix by module and phase. Status: ✅ done · 🚧 in progress · ⏳ planned.

| Area | Feature | Phase | Status |
| --- | --- | --- | --- |
| Contacts | Import from phone export (.vcf) and CSV/Excel, with country auto-detected from each number (US, NL, IN and all others), a configurable default region for local numbers, E.164 storage and duplicate merge | MVP | ✅ |
| Contacts | Pick contacts straight from the phone on Android Chrome (Contact Picker API, HTTPS only; not available on iPhone Safari) | MVP | ✅ |
| Contacts | Display names tutorial (after first import, and from a help button) with a live message preview | MVP | ✅ |
| Contacts | Searchable, filterable list (name, phone, tag, group, invite status) with multi-select | MVP | ✅ |
| Contacts | Tags and groups (Family — Groom side, Friends, Office, etc.) for bulk selection | MVP | ✅ |
| Contacts | Import directly from Google Contacts (People API, OAuth) | Phase 2 | ⏳ |
| Guests | Add selected contacts to an event's guest list | MVP | ✅ |
| Guests | Per-guest display name used in greetings (e.g. "Mausi", "Sahil Bhai"), editable inline or in bulk | MVP | ✅ |
| Guests | Party size and RSVP status (Pending / Attending / Declined) | Phase 2 | ⏳ |
| Events | Event with name, date, start/end time, venue, map link, dress code | MVP | ✅ |
| Events | Multiple events with guests shared across them | MVP (schema), Phase 2 (UI) | ⏳ |
| Messaging | Message templates with placeholders: `{{display_name}}`, `{{event_name}}`, `{{date}}`, `{{time}}`, `{{venue}}`, `{{map_link}}`, `{{calendar_link}}` | MVP | ✅ |
| Messaging | Live preview of the rendered message per guest before sending (phone-frame preview on the Templates page) | MVP | ✅ |
| Messaging | Send invite now: one guest, a selection, or the whole list, throttled (8–20 s gaps, ≤150/hour per number, break after 50, typing presence, quiet hours 21:30–08:00 IST) via River jobs | MVP | ✅ (live test pending) |
| Messaging | Image and/or video chosen at campaign start from the media folder (not stored in the DB), sent with the caption; uploaded to WhatsApp once and reused | MVP | ✅ |
| Messaging | Add to Google Calendar link plus an .ics link for Apple/Outlook | MVP | ✅ |
| Messaging | Manual fallback: "Open in WhatsApp" (wa.me link) per guest when automation is off | MVP | ✅ |
| Scheduling | Schedule the primary invite for a date/time | MVP | ✅ Send dialog → Schedule |
| Scheduling | Reminder a day before (one-click preset) or at any custom time | MVP | ⏳ |
| Scheduling | View, edit, cancel scheduled jobs | MVP | ✅ Schedule page: upcoming/past campaigns, reschedule, run now, cancel (`PATCH /campaigns/{id}`); live test pending |
| Tracking | Per-message status: queued, sent, delivered, read, failed, with retry (Activity page, polled; SSE later) | MVP | ✅ (live test pending) |
| Calls | Calls tab inside each event: invited guests with a Call button (`tel:` link, dialer on mobile), one-tap call log with outcome and note, history, undo; "To call" / "Called" lists | 1.1 | ✅ |
| Messaging | Reminder button in the event header (Guests and Calls tabs): reminder only to guests already invited | 1.1 | ✅ |
| UI | Responsive layout for phones (bottom nav, bottom-sheet dialogs, card tables) | 1.1 | ✅ |
| Tracking | Dashboard: invited, delivered, read, failed counts per event | MVP | ✅ |
| Channels | Email channel (SMTP) | Phase 3 | ⏳ |
| Channels | SMS channel (provider adapter, e.g. MSG91 or Twilio) | Phase 3 | ⏳ |
| Guest site | Public RSVP page per guest via a signed link | Phase 3 | ⏳ |
| Admin | User management with Admin and User roles (bcrypt + JWT in HTTP-only cookie) | MVP | 🚧 API done, UI in progress |
| Ops | guestctl install script (bundled Postgres or your own server), versioned DB migrations, Swagger API docs, nightly backup | MVP | 🚧 migrations, Swagger, guestctl, backup done |
| Users | Each user imports their own contacts, links their own WhatsApp numbers and sends campaigns from them; duplicate guests across users are flagged | MVP | 🚧 per-user WhatsApp linking (QR), pause, unlink and admin kill switch done |
