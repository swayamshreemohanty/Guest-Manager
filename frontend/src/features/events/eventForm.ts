import { z } from 'zod'
import type { EventInput, GuestEvent } from '@/api/types'
import { DEFAULT_TIMEZONE, utcToZonedLocal, zonedLocalToUtc } from '@/lib/datetime'

export const EVENT_TYPES = ['engagement', 'marriage', 'reception', 'other'] as const

export const eventSchema = z
  .object({
    name: z.string().trim().min(1, 'Name is required'),
    type: z.enum(EVENT_TYPES),
    timezone: z.string().min(1),
    starts_local: z.string().min(1, 'Start is required'),
    ends_local: z.string().min(1, 'End is required'),
    venue_name: z.string().trim(),
    venue_address: z.string().trim(),
    map_url: z.union([z.literal(''), z.string().trim().url('Enter a full link, e.g. https://maps.app.goo.gl/…')]),
    dress_code: z.string().trim(),
    description: z.string().trim(),
  })
  // Both values are "YYYY-MM-DDTHH:mm" in the same zone, so string order is time order.
  .refine((v) => !v.starts_local || !v.ends_local || v.ends_local > v.starts_local, { path: ['ends_local'], message: 'End must be after the start' })

export type EventFormValues = z.infer<typeof eventSchema>

export function toFormValues(event?: GuestEvent): EventFormValues {
  const tz = event?.timezone || DEFAULT_TIMEZONE
  return {
    name: event?.name ?? '',
    type: event?.type ?? 'engagement',
    timezone: tz,
    starts_local: event ? utcToZonedLocal(event.starts_at, tz) : '',
    ends_local: event ? utcToZonedLocal(event.ends_at, tz) : '',
    venue_name: event?.venue_name ?? '',
    venue_address: event?.venue_address ?? '',
    map_url: event?.map_url ?? '',
    dress_code: event?.dress_code ?? '',
    description: event?.description ?? '',
  }
}

/** Form values → API body, with start/end converted from the chosen zone to RFC3339 UTC. */
export function toEventInput(v: EventFormValues): EventInput {
  return {
    name: v.name,
    type: v.type,
    timezone: v.timezone,
    starts_at: zonedLocalToUtc(v.starts_local, v.timezone),
    ends_at: zonedLocalToUtc(v.ends_local, v.timezone),
    venue_name: v.venue_name,
    venue_address: v.venue_address,
    map_url: v.map_url,
    dress_code: v.dress_code,
    description: v.description,
  }
}
