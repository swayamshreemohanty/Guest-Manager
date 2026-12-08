# Changelog

All notable changes to this project are documented here. The format follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/) and the project uses
[Semantic Versioning](https://semver.org). The section for a version is used as the
body of its GitHub Release (see [docs/RELEASING.md](docs/RELEASING.md)).

## [Unreleased]

## [1.0.0] - 2026-12-08

First stable release.

### Added

- **Contacts:** import from phone export (.vcf), CSV or Excel with per-number country
  detection, E.164 normalisation and duplicate merging; Android Contact Picker; search
  and filter by name, phone, tag or invite status; tags, groups and bulk select.
- **Events and guest lists:** multiple events (date, time zone, venue, map link, dress
  code) with a per-event guest list and a personal display name per guest.
- **Messaging:** invite and reminder templates with placeholders and a live
  WhatsApp-style preview; image and video attachments uploaded once and reused;
  Add-to-Google-Calendar and .ics links; guided send dialog with preflight checklist;
  send now or schedule; "Open in WhatsApp" fallback.
- **Safe sending:** random 8-20 s gaps, hourly cap, breaks, quiet hours and an admin
  kill switch; guarded resend with confirmation and full per-guest history.
- **Tracking:** live per-event dashboard (invited, sent, delivered, read, failed),
  Activity page with retry and retry-all, Schedule page to reschedule, run now or cancel.
- **Admin and security:** Admin and User roles, JWT cookie sessions, no public sign-up,
  user management and audit log.
- **Operations:** `guestctl` installer and control script (install, update, backup,
  restore, domain, admin password reset, proxy mode), versioned database migrations,
  nightly backups and Swagger API docs.
- **Release pipeline:** CI on every push and pull request; tagging `vX.Y.Z` tests and
  publishes multi-arch (amd64, arm64) `guest-manager-api` and `guest-manager-web`
  images to GHCR and creates the GitHub Release.
- **One-step install and update, no git:** each release carries `guestctl` and
  `docker-compose.yml`. Download `guestctl`, run `install`, and it sets itself up
  (`/opt/guest-manager`, or `~/.guest-manager/app` on a Mac), links itself onto the
  PATH and runs the prebuilt images. `guestctl update [X.Y.Z]` backs up, downloads
  the release's files and images and restarts; if the images cannot be pulled it
  stays on the current release. A source checkout still builds from source.
- **Runtime configuration:** `BASE_PATH` and `BRAND_TITLE` are read when the web
  container starts, so one image serves every install without a rebuild.

### Upgrade notes

- New install: `git clone --branch v1.0.0 https://github.com/swayamshreemohanty/Guest-Manager.git && sudo ./guestctl install`.
- After the first release, make the two GHCR packages public (see docs/RELEASING.md).

[Unreleased]: https://github.com/swayamshreemohanty/Guest-Manager/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/swayamshreemohanty/Guest-Manager/releases/tag/v1.0.0
