import { CalendarClock, CheckCheck, Eye, Send, Users, XCircle } from 'lucide-react'
import { useMemo, useState } from 'react'
import { Link } from 'react-router-dom'
import { useGetDashboardStatsQuery } from '@/api/dashboard'
import { useListEventsQuery } from '@/api/events'
import { MarigoldPetals } from '@/animations/MarigoldPetals'
import { MandalaWatermark } from '@/components/MandalaWatermark'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardDescription, CardHeader, CardTitle } from '@/components/ui/card'
import { useAppSelector } from '@/store'
import { BRAND_TITLE } from '@/app/brand'
import { formatEventDate } from '@/lib/datetime'

function daysUntil(date: Date) {
  const ms = date.getTime() - Date.now()
  return Math.max(0, Math.ceil(ms / 86_400_000))
}

const STATS = [
  { label: 'Guests', key: 'guests', icon: Users },
  { label: 'Sent', key: 'sent', icon: Send },
  { label: 'Delivered', key: 'delivered', icon: CheckCheck },
  { label: 'Read', key: 'read', icon: Eye },
  { label: 'Failed', key: 'failed', icon: XCircle },
] as const

export default function DashboardPage() {
  const user = useAppSelector((s) => s.auth.user)
  const isAdmin = user?.role === 'admin'
  const [scope, setScope] = useState<'mine' | 'all'>('mine')
  const [picked, setPicked] = useState<string | null>(null)
  const { data: events = [] } = useListEventsQuery()
  // Live: refresh every 10 s and whenever the tab regains focus.
  const { data: stats = [] } = useGetDashboardStatsQuery(
    { scope },
    { pollingInterval: 10_000, refetchOnFocus: true, refetchOnReconnect: true },
  )

  // Default to the next upcoming event (or the most recent one once all are past).
  const defaultId = useMemo(() => {
    const now = Date.now()
    const upcoming = events.find((e) => new Date(e.ends_at).getTime() >= now)
    return (upcoming ?? events[events.length - 1])?.id ?? null
  }, [events])
  const selectedId = picked ?? defaultId
  const byEvent = useMemo(() => new Map(stats.map((x) => [x.event_id, x])), [stats])
  const current = selectedId ? byEvent.get(selectedId) : undefined
  const selected = events.find((e) => e.id === selectedId)
  const days = selected ? daysUntil(new Date(selected.starts_at)) : null

  return (
    <div className="space-y-8">
      <section className="relative overflow-hidden rounded-xl bg-maroon px-5 py-8 sm:px-8 sm:py-10 text-ivory shadow-card">
        <MandalaWatermark className="absolute -right-24 -top-24 h-96 w-96 text-gold opacity-20" />
        <MarigoldPetals />
        <div className="relative">
          <p className="text-sm uppercase tracking-[0.3em] text-gold-300">Namaskar, {user?.name?.split(' ')[0] ?? 'friend'}</p>
          <h1 className="mt-3 font-script text-5xl text-gold-300 sm:text-6xl">{selected?.name ?? BRAND_TITLE}</h1>
          {selected && (
            <p className="mt-3 max-w-xl font-display text-lg text-ivory/90">
              {[selected.venue_name, formatEventDate(selected.starts_at, selected.timezone)].filter(Boolean).join(' — ')}
            </p>
          )}
          <div className="mt-6 h-px w-48 bg-gradient-to-r from-gold/80 to-transparent" />
          <div className="mt-6 flex flex-wrap items-center gap-6">
            {days !== null && (
              <div>
                <p className="font-display text-4xl text-gold-300">{days}</p>
                <p className="text-xs uppercase tracking-widest text-ivory/70">days to go</p>
              </div>
            )}
            <Button variant="gold" asChild>
              <Link to="/contacts">Import contacts</Link>
            </Button>
          </div>
        </div>
      </section>

      {events.length === 0 && (
        <Card>
          <CardHeader>
            <CardTitle>No events yet</CardTitle>
            <CardDescription>
              {isAdmin
                ? 'Create your first event and your guest counts will appear here.'
                : 'An admin needs to create an event first. Once guests are invited, their delivery counts will appear here.'}
            </CardDescription>
          </CardHeader>
          <CardContent>
            <Button variant="gold" asChild>
              <Link to="/events">{isAdmin ? 'Create an event' : 'View events'}</Link>
            </Button>
          </CardContent>
        </Card>
      )}

      {events.length > 0 && (
        <>
          <section className="flex flex-wrap items-center gap-2">
            {events.map((e) => (
              <Button key={e.id} size="sm" variant={e.id === selectedId ? 'default' : 'outline'} onClick={() => setPicked(e.id)}>
                {e.name}
              </Button>
            ))}
            {isAdmin && (
              <Button size="sm" variant="ghost" className="ml-auto" onClick={() => setScope(scope === 'mine' ? 'all' : 'mine')}>
                {scope === 'mine' ? 'Showing my guests · show everyone' : 'Showing everyone · show mine'}
              </Button>
            )}
          </section>

          <section className="grid gap-4 sm:grid-cols-2 lg:grid-cols-5">
            {STATS.map(({ label, key, icon: Icon }) => (
              <Card key={label}>
                <CardContent className="flex items-center gap-4 p-5">
                  <span className="flex h-10 w-10 items-center justify-center rounded-full bg-gold-50 text-maroon ring-1 ring-gold/40">
                    <Icon className="h-5 w-5" />
                  </span>
                  <div>
                    <p className="font-display text-2xl text-maroon">{current ? current[key] : 0}</p>
                    <p className="text-xs uppercase tracking-wide text-muted-foreground">{label}</p>
                  </div>
                </CardContent>
              </Card>
            ))}
          </section>
        </>
      )}

      {selected && current && current.queued > 0 && (
        <p className="text-sm text-muted-foreground">
          {current.queued} message(s) queued for {selected.name} — counts update as they send.
        </p>
      )}

      {events.length > 1 && (
        <Card>
          <CardHeader>
            <CardTitle>All events</CardTitle>
            <CardDescription>Delivery funnel per event ({scope === 'all' ? "everyone's guests" : 'your guests'}).</CardDescription>
          </CardHeader>
          <CardContent className="overflow-x-auto">
            <table className="w-full text-sm">
              <thead>
                <tr className="text-left text-xs uppercase tracking-wide text-muted-foreground">
                  <th className="py-2">Event</th>
                  <th>Guests</th>
                  <th>Sent</th>
                  <th>Delivered</th>
                  <th>Read</th>
                  <th>Failed</th>
                </tr>
              </thead>
              <tbody>
                {events.map((e) => {
                  const x = byEvent.get(e.id)
                  return (
                    <tr key={e.id} className="cursor-pointer border-t hover:bg-gold-50" onClick={() => setPicked(e.id)}>
                      <td className="py-2 font-medium text-maroon">{e.name}</td>
                      <td>{x?.guests ?? 0}</td>
                      <td>{x?.sent ?? 0}</td>
                      <td>{x?.delivered ?? 0}</td>
                      <td>{x?.read ?? 0}</td>
                      <td>{x?.failed ?? 0}</td>
                    </tr>
                  )
                })}
              </tbody>
            </table>
          </CardContent>
        </Card>
      )}

      <Card>
        <CardHeader>
          <div className="flex items-center gap-3">
            <CalendarClock className="h-5 w-5 text-gold-700" />
            <CardTitle>Next scheduled send</CardTitle>
          </div>
          <CardDescription>
            Suggested plan: primary invite on 8 Dec at 10:00 IST, reminder on 10 Dec at 10:00 IST. Counts above refresh every 10 seconds.
          </CardDescription>
        </CardHeader>
      </Card>
    </div>
  )
}
