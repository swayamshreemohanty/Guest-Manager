import { useState } from 'react'
import { CalendarHeart, Plus } from 'lucide-react'
import { useListEventsQuery } from '@/api/events'
import type { GuestEvent } from '@/api/types'
import { MandalaWatermark } from '@/components/MandalaWatermark'
import { ErrorNote } from '@/components/StateNote'
import { PageHeader } from '@/components/PageHeader'
import { Button } from '@/components/ui/button'
import { Card, CardContent } from '@/components/ui/card'
import { useAppSelector } from '@/store'
import { EventCard } from './EventCard'
import { EventFormDialog } from './EventFormDialog'

export default function EventsPage() {
  const isAdmin = useAppSelector((s) => s.auth.user?.role === 'admin')
  const { data: events = [], isLoading, error } = useListEventsQuery()
  const [editing, setEditing] = useState<GuestEvent | undefined>()
  const [dialogOpen, setDialogOpen] = useState(false)

  const openDialog = (event?: GuestEvent) => {
    setEditing(event)
    setDialogOpen(true)
  }

  return (
    <>
      <PageHeader
        title="Events"
        description="Events are shared by all users. Build your own guest list for each."
        actions={
          isAdmin && (
            <Button onClick={() => openDialog()}>
              <Plus /> New event
            </Button>
          )
        }
      />

      {isLoading ? (
        <p className="text-sm text-muted-foreground">Loading events…</p>
      ) : error ? (
        <ErrorNote error={error} padded={false} />
      ) : events.length === 0 ? (
        <Card className="relative overflow-hidden">
          <MandalaWatermark className="absolute -right-24 -top-24 h-80 w-80 opacity-[0.08]" />
          <CardContent className="relative flex flex-col items-center gap-3 p-10 text-center">
            <CalendarHeart className="h-10 w-10 text-gold-700" />
            <p className="font-display text-xl text-maroon">No events yet</p>
            <p className="text-sm text-muted-foreground">
              {isAdmin ? 'Create an event to start building guest lists.' : 'Ask an admin to create the event.'}
            </p>
            {isAdmin && (
              <Button onClick={() => openDialog()}>
                <Plus /> New event
              </Button>
            )}
          </CardContent>
        </Card>
      ) : (
        <div className="grid gap-6 md:grid-cols-2 xl:grid-cols-3">
          {events.map((e, i) => (
            <EventCard key={e.id} event={e} index={i} isAdmin={isAdmin} onEdit={() => openDialog(e)} />
          ))}
        </div>
      )}

      {isAdmin && dialogOpen && <EventFormDialog event={editing} open onOpenChange={setDialogOpen} />}
    </>
  )
}
