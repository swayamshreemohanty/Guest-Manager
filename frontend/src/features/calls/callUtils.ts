import type { CallGuest, CallOutcome } from '@/api/types'

export const OUTCOMES: { value: CallOutcome; label: string; hint: string }[] = [
  { value: 'reached', label: 'Spoke to them', hint: 'The call connected' },
  { value: 'in_person', label: 'Told in person', hint: 'Met them face to face' },
  { value: 'no_answer', label: 'No answer', hint: 'Try again later' },
  { value: 'busy', label: 'Busy', hint: 'Try again later' },
  { value: 'call_back_later', label: 'Asked to call back', hint: 'Try again later' },
  { value: 'wrong_number', label: 'Wrong number', hint: 'Check the contact' },
]

export const outcomeLabel = (o: string) => OUTCOMES.find((x) => x.value === o)?.label ?? o

export type CallTab = 'to_call' | 'called'

/** "To call": never phoned, or the last call did not get through. "Called": everyone else. */
export function splitCallGuests(guests: CallGuest[]): Record<CallTab, CallGuest[]> {
  return { to_call: guests.filter((g) => g.needs_call), called: guests.filter((g) => !g.needs_call) }
}

/** Case-insensitive match on name, display name or phone digits. */
export function filterCallGuests(guests: CallGuest[], query: string): CallGuest[] {
  const q = query.trim().toLowerCase()
  if (!q) return guests
  const digits = q.replace(/\D/g, '')
  return guests.filter(
    (g) =>
      g.full_name.toLowerCase().includes(q) ||
      g.display_name.toLowerCase().includes(q) ||
      (digits !== '' && g.phone_e164.replace(/\D/g, '').includes(digits)),
  )
}

/** A tel: link the phone dialer understands (E.164 already has the country code). */
export const telHref = (phoneE164: string) => `tel:${phoneE164.replace(/[^\d+]/g, '')}`

/** Guests an invite or reminder has already gone to: the only ones a reminder may reach. */
export const isInvited = (status: string) => status === 'sent' || status === 'delivered' || status === 'read'
