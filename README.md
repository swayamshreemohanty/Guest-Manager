# Guest Manager

Self-hosted guest management: import contacts, build guest lists per event with personal display names, and send personalised WhatsApp invitations and reminders — now or on a schedule.

![release](https://img.shields.io/badge/release-1.0.0-C9A227) ![go](https://img.shields.io/badge/Go-1.26-00ADD8) ![react](https://img.shields.io/badge/React-18-61DAFB) ![postgres](https://img.shields.io/badge/PostgreSQL-16-336791)

## Features

**Contacts**

- Import from phone export (.vcf), CSV or Excel; country detected per number, E.164 normalised, duplicates merged
- Pick contacts straight from an Android phone (Contact Picker)
- Search and filter by name, phone, tag or invite status; tags and groups; bulk select
- Each user has their own contacts, guest lists and linked WhatsApp numbers

**Events and guest lists**

- Multiple events (name, date and time zone, venue, map link, dress code), shared by all users
- Per-event guest list with a display name per guest ("Mausi", "Sahil Bhai") used in the greeting
- Invited guests shown first, newest added on top; inline and bulk editing

**Messaging**

- Templates for invite and reminder with placeholders (`{{display_name}}`, `{{event_name}}`, `{{date}}`, `{{time}}`, `{{venue}}`, `{{map_link}}`, `{{calendar_link}}`) and a live WhatsApp-style preview per guest
- Optional image (sent in original quality) and video, uploaded to WhatsApp once and reused
- Add-to-Google-Calendar and .ics links
- Guided send dialog: pick recipients, preflight checklist, send now or schedule, invite or reminder
- Safe sending: random 8–20 s gaps, hourly cap, breaks, quiet hours, admin kill switch
- Guarded resend: resend to failed or to already-invited guests with confirmation; full per-guest history
- "Open in WhatsApp" (wa.me) fallback per guest

**Calls and reminders**

- Open an event: Guests and Calls tabs, with the Reminder button on top. On Calls, tap Call to dial from your phone, then log the call (spoke, no answer, busy, ...) so nobody is called twice
- Reminder button: reminders only go to guests already invited
- Works on phones: bottom navigation, bottom-sheet dialogs and card lists

**Tracking**

- Live dashboard per event: invited, sent, delivered, read and failed counts
- Activity page with per-message status, progress, retry and retry-all
- Schedule page: upcoming and past campaigns, reschedule, run now, cancel

**Admin and operations**

- Admin and User roles (JWT cookie, no public sign-up), user management, audit log
- `guestctl` installer, versioned migrations, nightly backups, Swagger API docs

See [CHANGELOG.md](CHANGELOG.md) for release history, [docs/FEATURES.md](docs/FEATURES.md) for the full matrix and [docs/ARCHITECTURE.md](docs/ARCHITECTURE.md) for the design.

## Installation

**You need:** a Linux server (or a Mac with Docker Desktop) with Docker + the Compose plugin and `curl`. No git, no build.

```bash
curl -fsSL https://github.com/swayamshreemohanty/Guest-Manager/releases/latest/download/guestctl -o guestctl
chmod +x guestctl
sudo ./guestctl install
guestctl status
```

`install` asks for your name, email and password. On a Mac run `./guestctl install` without `sudo`.
`guestctl status` checks that it is running.

`install` copies itself and the release's `docker-compose.yml` to `/opt/guest-manager` (a Mac: `~/.guest-manager/app`),
puts `guestctl` on your PATH and starts the prebuilt images, so you can delete the downloaded file. To
install an older release: `./guestctl install --version 1.0.0`. To update later: `sudo guestctl update`.

Working on the code instead? Clone the repository: `guestctl install` there builds the images from your checkout.

Open **http://localhost/guest_manager** and sign in with the admin email and password you just entered. The installer picks sensible defaults for everything else, generates the secrets and stores your password only as a hash. There is no public sign-up: add family members under **Users → Add user**.

**Link WhatsApp:** each user opens **Settings → WhatsApp → Link a number** and scans the QR code from WhatsApp → Linked devices.

**Useful commands**

| Command                                          | What it does                                                              |
| ------------------------------------------------ | ------------------------------------------------------------------------- |
| `guestctl start` / `stop` / `restart` / `logs`   | Control the app                                                           |
| `guestctl update [X.Y.Z]`                        | Back up and move to the newest (or given) release                         |
| `guestctl backup` / `restore <file>`             | Back up or restore the database and media                                 |
| `guestctl domain https://guests.example.com`     | Move to a real domain (add `--dry-run` to preview)                        |
| `guestctl admin reset-password <email>`          | Reset a forgotten password                                                |
| `guestctl install --proxy`                       | Several apps on one machine: listen on localhost and write an nginx route |
| `guestctl help`                                  | Everything else (`--advanced`, `--base-path`, `--non-interactive`, ...)   |

## Development

Requirements: Go 1.26+, Node 20+, and a local PostgreSQL 16 (e.g. `brew install postgresql@16`) with database, user and password all set to `guests`.

```bash
make tools
make api
make web
```

`make tools` installs sqlc and swag. `make api` runs the API on :8080 (it migrates and seeds `admin@example.com` / `change-me-please`). `make web` serves the UI on http://localhost:5173.

Swagger UI: http://localhost:8080/swagger/index.html

## Releases

Push a tag `X.Y.Z` (no `v`) and GitHub Actions tests, builds and publishes the images to
GHCR and creates a GitHub Release, with the matching section of [CHANGELOG.md](CHANGELOG.md)
as its notes. See [docs/RELEASING.md](docs/RELEASING.md).

## Configuration

All settings are environment variables. [`.env.example`](.env.example) lists every one with its default; copy it and fill in your own values:

```bash
cp .env.example .env
```

Then edit `.env` (it is git-ignored: never commit it).

Set at least `JWT_SECRET` (`openssl rand -hex 32`), `ADMIN_EMAIL` and a strong `ADMIN_PASSWORD`. `guestctl install` generates its own config and does not need this file. Every variable is explained by a comment in `.env.example`.

## Project layout

```
backend/    Go API (Gin, pgx, sqlc, River, whatsmeow) — clean architecture
frontend/   React 18 + TypeScript + Vite, Redux Toolkit, Tailwind + shadcn/ui
docs/       FEATURES.md, ARCHITECTURE.md, RELEASING.md
CHANGELOG.md release history (also the GitHub Release notes)
guestctl    installer and control script
```

## Roadmap

- **1.0.0 (released):** import, guest lists, display names, WhatsApp send now + schedule, message log, dashboard, admin and users, `guestctl` installer with prebuilt images
- **Phase 2:** multi-event UI, RSVP and party size, Google Contacts import, dashboard
- **Phase 3:** email and SMS channels, guest RSVP page, WhatsApp Cloud API, EC2 deploy

## License

Private project. All rights reserved.
