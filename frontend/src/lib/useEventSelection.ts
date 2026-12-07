import { useEffect, useState } from 'react'
import { useListEventsQuery } from '@/api/events'

/** Selected event id, defaulting to `initial` or else the first event once events load. */
export function useEventSelection(initial = '') {
  const { data: events = [] } = useListEventsQuery()
  const [eventId, setEventId] = useState(initial)
  useEffect(() => {
    if (!eventId && events.length) setEventId(events[0].id)
  }, [events, eventId])
  return [eventId, setEventId] as const
}
