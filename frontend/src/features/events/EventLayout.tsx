import { ArrowLeft } from 'lucide-react'
import { Link, NavLink, Outlet, useParams } from 'react-router-dom'
import { useListCallGuestsQuery } from '@/api/calls'
import { useGetEventQuery } from '@/api/events'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { ReminderButton } from '@/features/calls/ReminderButton'
import { formatEventDate } from '@/lib/datetime'
import { cn } from '@/lib/utils'

/** One event, one place: header with the Reminder button, then tabs for the guest list and the calls. */
export default function EventLayout() {
  const { id: eventId = '' } = useParams()
  const { data: event } = useGetEventQuery(eventId, { skip: !eventId })
  const { data: callGuests = [] } = useListCallGuestsQuery(eventId, { skip: !eventId })
  const toCall = callGuests.filter((g) => g.needs_call).length

  const tabs = [
    { to: 'guests', label: 'Guests' },
    { to: 'calls', label: 'Calls', badge: toCall },
  ]

  return (
    <>
      <PageHeader
        title={event?.name ?? 'Event'}
        description={event ? `${formatEventDate(event.starts_at, event.timezone)}${event.venue_name ? ` · ${event.venue_name}` : ''}` : undefined}
        actions={
          <>
            <ReminderButton eventId={eventId} />
            <Button variant="outline" asChild>
              <Link to="/events">
                <ArrowLeft /> Events
              </Link>
            </Button>
          </>
        }
      />
      <nav className="-mt-2 mb-5 flex gap-1 overflow-x-auto border-b border-gold/40" aria-label="Event sections">
        {tabs.map((t) => (
          <NavLink
            key={t.to}
            to={t.to}
            className={({ isActive }) =>
              cn(
                'flex min-h-[44px] items-center gap-2 whitespace-nowrap border-b-2 px-4 text-sm font-medium',
                isActive ? 'border-maroon text-maroon' : 'border-transparent text-muted-foreground hover:text-maroon',
              )
            }
          >
            {t.label}
            {!!t.badge && <span className="rounded-full bg-marigold-100 px-2 py-0.5 text-xs text-maroon-900">{t.badge} to call</span>}
          </NavLink>
        ))}
      </nav>
      <Outlet />
    </>
  )
}
