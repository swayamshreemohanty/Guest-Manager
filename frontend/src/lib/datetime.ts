/** Time-zone helpers built on Intl only (no date library). Times are stored UTC and shown in the event's zone. */

export const DEFAULT_TIMEZONE = 'Asia/Kolkata'

export const TIMEZONES = [
  'Asia/Kolkata',
  'Europe/Amsterdam',
  'Europe/London',
  'Europe/Berlin',
  'Asia/Dubai',
  'Asia/Singapore',
  'America/New_York',
  'America/Los_Angeles',
  'America/Toronto',
  'Australia/Sydney',
  'UTC',
]

function wallClockParts(date: Date, timeZone: string) {
  const parts = new Intl.DateTimeFormat('en-US', {
    timeZone,
    hourCycle: 'h23',
    year: 'numeric',
    month: '2-digit',
    day: '2-digit',
    hour: '2-digit',
    minute: '2-digit',
    second: '2-digit',
  }).formatToParts(date)
  const get = (type: string) => Number(parts.find((p) => p.type === type)?.value ?? 0)
  return { year: get('year'), month: get('month'), day: get('day'), hour: get('hour') % 24, minute: get('minute'), second: get('second') }
}

/** Offset of `timeZone` from UTC at `date`, in ms (IST → +5.5 h). */
function zoneOffsetMs(date: Date, timeZone: string): number {
  const p = wallClockParts(date, timeZone)
  const asUtc = Date.UTC(p.year, p.month - 1, p.day, p.hour, p.minute, p.second)
  return asUtc - Math.floor(date.getTime() / 1000) * 1000
}

/**
 * Interprets a `datetime-local` value ("2026-03-14T10:00") as wall-clock time in `timeZone`
 * and returns RFC3339 UTC ("2026-03-14T04:30:00Z").
 */
export function zonedLocalToUtc(local: string, timeZone: string): string {
  const m = /^(\d{4})-(\d{2})-(\d{2})T(\d{2}):(\d{2})/.exec(local)
  if (!m) throw new Error(`Invalid local date-time: ${local}`)
  const [, y, mo, d, h, mi] = m.map(Number)
  const guess = Date.UTC(y, mo - 1, d, h, mi)
  let ts = guess - zoneOffsetMs(new Date(guess), timeZone)
  // Re-check once in case the guess crossed a DST boundary.
  const second = guess - zoneOffsetMs(new Date(ts), timeZone)
  if (second !== ts) ts = second
  return new Date(ts).toISOString().replace(/\.\d{3}Z$/, 'Z')
}

const pad = (n: number) => String(n).padStart(2, '0')

/** RFC3339 UTC → `datetime-local` value ("YYYY-MM-DDTHH:mm") in `timeZone`. */
export function utcToZonedLocal(iso: string, timeZone: string): string {
  const p = wallClockParts(new Date(iso), timeZone)
  return `${p.year}-${pad(p.month)}-${pad(p.day)}T${pad(p.hour)}:${pad(p.minute)}`
}

/** "Saturday, 14 March 2026" in the event's zone. */
export function formatEventDate(iso: string, timeZone: string): string {
  return new Intl.DateTimeFormat('en-GB', { timeZone, weekday: 'long', day: 'numeric', month: 'long', year: 'numeric' }).format(new Date(iso))
}

/** "10:00 am – 1:00 pm IST" (end date added when the event spans days). */
export function formatEventTimeRange(startIso: string, endIso: string, timeZone: string): string {
  const time = new Intl.DateTimeFormat('en-IN', { timeZone, hour: 'numeric', minute: '2-digit' })
  const timeWithZone = new Intl.DateTimeFormat('en-IN', { timeZone, hour: 'numeric', minute: '2-digit', timeZoneName: 'short' })
  const sameDay = utcToZonedLocal(startIso, timeZone).slice(0, 10) === utcToZonedLocal(endIso, timeZone).slice(0, 10)
  const end = sameDay
    ? timeWithZone.format(new Date(endIso))
    : `${new Intl.DateTimeFormat('en-GB', { timeZone, day: 'numeric', month: 'short' }).format(new Date(endIso))}, ${timeWithZone.format(new Date(endIso))}`
  return `${time.format(new Date(startIso))} – ${end}`
}

/** "14 Mar, 10:00 am" in the given zone, or "—" when there is no value. */
export function formatShortDateTime(iso: string | null | undefined, timeZone = DEFAULT_TIMEZONE): string {
  return iso ? new Intl.DateTimeFormat('en-IN', { timeZone, day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' }).format(new Date(iso)) : '—'
}
