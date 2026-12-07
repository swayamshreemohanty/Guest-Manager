import { AlertTriangle, CheckCircle2 } from 'lucide-react'
import { Link } from 'react-router-dom'
import type { AppSettings, DeviceList } from '@/api/types'

export interface PreflightItem {
  ok: boolean
  text: string
  fix?: { label: string; to: string }
}

/** True when `now` falls in the quiet window (which may wrap past midnight), in the given zone. */
export function inQuietHours(settings: Pick<AppSettings, 'quiet_hours_start' | 'quiet_hours_end' | 'timezone'>, now = new Date()): boolean {
  const parts = new Intl.DateTimeFormat('en-GB', { timeZone: settings.timezone || 'Asia/Kolkata', hour: '2-digit', minute: '2-digit', hour12: false }).format(
    now,
  )
  const cur = parts.replace('24:', '00:')
  const { quiet_hours_start: s, quiet_hours_end: e } = settings
  if (!s || !e || s === e) return false
  return s < e ? cur >= s && cur < e : cur >= s || cur < e
}

export function buildPreflight(opts: {
  devices?: DeviceList
  settings?: AppSettings
  kind: 'invite' | 'reminder'
  hasImage: boolean
  ignoreQuiet: boolean
  scheduled: boolean
}): PreflightItem[] {
  const { devices, settings, kind, hasImage, ignoreQuiet, scheduled } = opts
  const items: PreflightItem[] = []
  if (devices) {
    if (!devices.enabled) {
      items.push({ ok: false, text: 'Automatic sending is off on this server (use Open in WhatsApp per guest).' })
    } else {
      const usable = devices.items.filter((d) => d.status === 'linked' || d.status === 'paused')
      if (!usable.length) items.push({ ok: false, text: 'No WhatsApp number linked.', fix: { label: 'Link a number', to: '/settings' } })
      else if (!usable.some((d) => d.connected && d.status === 'linked'))
        items.push({ ok: false, text: 'Your WhatsApp number is not connected right now.', fix: { label: 'Check Settings', to: '/settings' } })
      else items.push({ ok: true, text: 'WhatsApp number linked and connected.' })
    }
    if (devices.sending_paused) items.push({ ok: false, text: 'Sending is paused by an admin; messages will wait until it resumes.' })
  }
  if (kind === 'invite') {
    items.push(hasImage ? { ok: true, text: 'Invitation image attached.' } : { ok: false, text: 'No image attached: guests get text only.' })
  }
  if (settings && !scheduled && !ignoreQuiet && inQuietHours(settings)) {
    items.push({
      ok: false,
      text: `Quiet hours are active (${settings.quiet_hours_start}–${settings.quiet_hours_end}); sending resumes at ${settings.quiet_hours_end}.`,
    })
  }
  return items
}

export function PreflightChecklist({ items }: { items: PreflightItem[] }) {
  if (!items.length) return null
  return (
    <ul className="space-y-1 rounded-md border border-gold/40 bg-ivory-200/40 p-3 text-sm" aria-label="Before you send">
      {items.map((i) => (
        <li key={i.text} className="flex items-start gap-2">
          {i.ok ? <CheckCircle2 className="mt-0.5 h-4 w-4 shrink-0 text-leaf" /> : <AlertTriangle className="mt-0.5 h-4 w-4 shrink-0 text-marigold-700" />}
          <span className="mr-auto">{i.text}</span>
          {i.fix && (
            <Link to={i.fix.to} className="shrink-0 font-semibold text-maroon underline">
              {i.fix.label}
            </Link>
          )}
        </li>
      ))}
    </ul>
  )
}
