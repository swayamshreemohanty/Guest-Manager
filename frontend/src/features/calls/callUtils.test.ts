import { describe, expect, it } from 'vitest'
import type { CallGuest } from '@/api/types'
import { filterCallGuests, isInvited, outcomeLabel, splitCallGuests, telHref } from './callUtils'

const g = (over: Partial<CallGuest>): CallGuest => ({
  invitation_id: 'i', full_name: 'Asha Rao', display_name: 'Asha Mausi', phone_e164: '+919876543210', international: '+91 98765 43210',
  status: 'sent', rsvp: 'pending', call_count: 0, last_called_at: null, last_outcome: '', needs_call: true, ...over,
})

describe('call utils', () => {
  it('splits by needs_call', () => {
    const r = splitCallGuests([g({ invitation_id: 'a' }), g({ invitation_id: 'b', needs_call: false, call_count: 1, last_outcome: 'reached' })])
    expect(r.to_call.map((x) => x.invitation_id)).toEqual(['a'])
    expect(r.called.map((x) => x.invitation_id)).toEqual(['b'])
  })
  it('filters by name, display name and phone digits', () => {
    const list = [g({}), g({ invitation_id: 'z', full_name: 'Ravi', display_name: 'Ravi Bhai', phone_e164: '+911112223333' })]
    expect(filterCallGuests(list, 'mausi')).toHaveLength(1)
    expect(filterCallGuests(list, '1112')).toHaveLength(1)
    expect(filterCallGuests(list, '')).toHaveLength(2)
  })
  it('labels the in-person outcome', () => expect(outcomeLabel('in_person')).toBe('Told in person'))
  it('builds a tel link', () => expect(telHref('+91 98765-43210')).toBe('tel:+919876543210'))
  it('only already-messaged guests count as invited', () => {
    expect(['draft', 'queued', 'failed'].some(isInvited)).toBe(false)
    expect(['sent', 'delivered', 'read'].every(isInvited)).toBe(true)
  })
})
