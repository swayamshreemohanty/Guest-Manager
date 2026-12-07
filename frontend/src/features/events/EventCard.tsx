import { motion, useReducedMotion } from 'framer-motion'
import { CalendarDays, Clock, MapPin, Pencil, Shirt, Users } from 'lucide-react'
import { Link } from 'react-router-dom'
import type { GuestEvent } from '@/api/types'
import { Badge, type BadgeProps } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardFooter, CardHeader, CardTitle } from '@/components/ui/card'
import { formatEventDate, formatEventTimeRange } from '@/lib/datetime'

const TYPE_VARIANT: Record<GuestEvent['type'], BadgeProps['variant']> = {
  engagement: 'gold',
  marriage: 'default',
  reception: 'marigold',
  other: 'muted',
}

function mapHref(event: GuestEvent): string | null {
  if (event.map_url) return event.map_url
  const q = [event.venue_name, event.venue_address].filter(Boolean).join(', ')
  return q ? `https://www.google.com/maps/search/?api=1&query=${encodeURIComponent(q)}` : null
}

export function EventCard({ event, index, isAdmin, onEdit }: { event: GuestEvent; index: number; isAdmin: boolean; onEdit: () => void }) {
  const reduce = useReducedMotion()
  const map = mapHref(event)

  return (
    <motion.div
      initial={reduce ? false : { opacity: 0, y: 12 }}
      animate={{ opacity: 1, y: 0 }}
      transition={{ delay: reduce ? 0 : index * 0.06 }}
    >
      <Card className="flex h-full flex-col overflow-hidden">
        <div className="h-1.5 bg-gradient-to-r from-maroon via-gold to-maroon" />
        <CardHeader className="pb-3">
          <div className="flex items-start justify-between gap-2">
            <CardTitle className="text-2xl">{event.name}</CardTitle>
            <Badge variant={TYPE_VARIANT[event.type]} className="shrink-0 capitalize">
              {event.type}
            </Badge>
          </div>
        </CardHeader>
        <CardContent className="flex-1 space-y-2 text-sm text-maroon-900/85">
          <p className="flex items-start gap-2">
            <CalendarDays className="mt-0.5 h-4 w-4 shrink-0 text-gold-700" />
            {formatEventDate(event.starts_at, event.timezone)}
          </p>
          <p className="flex items-start gap-2">
            <Clock className="mt-0.5 h-4 w-4 shrink-0 text-gold-700" />
            {formatEventTimeRange(event.starts_at, event.ends_at, event.timezone)}
          </p>
          {(event.venue_name || event.venue_address) && (
            <p className="flex items-start gap-2">
              <MapPin className="mt-0.5 h-4 w-4 shrink-0 text-gold-700" />
              <span>
                {event.venue_name}
                {event.venue_address && <span className="block text-muted-foreground">{event.venue_address}</span>}
                {map && (
                  <a href={map} target="_blank" rel="noreferrer" className="text-xs font-medium text-maroon underline-offset-4 hover:underline">
                    Open map
                  </a>
                )}
              </span>
            </p>
          )}
          {event.dress_code && (
            <p className="flex items-start gap-2">
              <Shirt className="mt-0.5 h-4 w-4 shrink-0 text-gold-700" />
              {event.dress_code}
            </p>
          )}
          {event.description && <p className="pt-1 text-muted-foreground">{event.description}</p>}
        </CardContent>
        <div className="gold-hairline mx-6 mb-4" />
        <CardFooter className="flex-wrap gap-2">
          <span className="mr-auto flex items-center gap-1.5 text-sm text-maroon">
            <Users className="h-4 w-4 text-gold-700" />
            <span className="font-display text-lg">{event.my_guest_count}</span>
            <span className="text-muted-foreground">my guests</span>
          </span>
          {isAdmin && (
            <Button size="sm" variant="outline" onClick={onEdit}>
              <Pencil /> Edit
            </Button>
          )}
          <Button size="sm" asChild>
            <Link to={`/events/${event.id}/guests`}>Guest list</Link>
          </Button>
        </CardFooter>
      </Card>
    </motion.div>
  )
}
