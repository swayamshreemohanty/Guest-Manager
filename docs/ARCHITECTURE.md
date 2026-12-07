# Architecture

arc42-lite overview of the system.

## Context

```mermaid
flowchart LR
  family([Family members]) -->|browser, LAN or tunnel| gm[Guest Manager]
  gm -->|whatsmeow linked device| wa[(WhatsApp)]
  wa --> guests([Guests])
  guests -->|tap calendar link| gm
  guests --> gcal[(Google Calendar)]
```

## Containers

```mermaid
flowchart LR
  subgraph host[Local server · Docker Compose]
    web[web<br/>nginx + React SPA] -->|/api, /c, /swagger| api[api<br/>Go + Gin + River workers]
    api --> db[(db<br/>PostgreSQL 16)]
    backup[backup<br/>nightly pg_dump] --> db
    api --- media[/media volume/]
  end
  api -->|Channel registry| wa[(WhatsApp)]
```

## Layers (backend)

```mermaid
flowchart TB
  transport[transport/http<br/>Gin handlers, DTOs, middleware] --> service[service<br/>use cases]
  service --> domain[domain<br/>entities + interfaces]
  repo[repository/postgres<br/>sqlc + repos] -.implements.-> domain
  channel[channel/*<br/>whatsmeow, wa.me, decorators] -.implements.-> domain
  jobs[jobs<br/>River workers] --> service
  main[cmd/server/main.go<br/>DI wiring] --> transport & service & repo & channel & jobs
```

- `domain` imports nothing from outer layers.
- Services take small interfaces; `main.go` injects Postgres and WhatsApp adapters; tests inject fakes.
- New platform = new `Channel` + registry entry. Throttling and retries are decorators.

## Send flow

```mermaid
sequenceDiagram
  participant UI
  participant API
  participant River
  participant Worker as SendInvitationJob
  participant WA as WhatsApp channel
  UI->>API: POST /campaigns (now or scheduled_at)
  API->>River: insert CampaignJob (ScheduledAt)
  River->>API: CampaignWorker at time
  API->>River: one SendInvitationJob per guest, staggered
  River->>Worker: run
  Worker->>WA: Send(recipient, rendered message)
  WA-->>Worker: provider message id
  Worker->>API: message_logs = sent
  WA-->>API: receipts (delivered/read) → SSE to UI
```
