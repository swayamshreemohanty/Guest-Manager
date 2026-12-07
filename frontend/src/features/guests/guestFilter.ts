import type { Contact } from '@/api/types'

export type InvitedFilter = 'all' | 'invited' | 'not_invited'

export interface GuestFilter {
  q: string
  tagId: string | null
  invited: InvitedFilter
}

const digits = (s: string) => s.replace(/\D/g, '')

/**
 * Client-side filter for the invite screen. All contacts are loaded once so ticks and names
 * survive filter changes; "invited" means a saved invitation exists (rows do not jump while ticking).
 */
export function filterGuests(contacts: Contact[], { q, tagId, invited }: GuestFilter): Contact[] {
  const needle = q.trim().toLowerCase()
  const needleDigits = digits(needle)
  const matches = contacts.filter((c) => {
    if (invited === 'invited' && !c.invitation) return false
    if (invited === 'not_invited' && c.invitation) return false
    if (tagId && !c.tags.some((t) => t.id === tagId)) return false
    if (!needle) return true
    return (
      c.full_name.toLowerCase().includes(needle) ||
      (c.default_display_name ?? '').toLowerCase().includes(needle) ||
      (needleDigits.length >= 3 && digits(c.phone_e164).includes(needleDigits))
    )
  })
  // The saved list shows the most recently added guests first; other views stay alphabetical.
  return invited === 'invited' ? newestAddedFirst(matches, (c) => c.invitation?.created_at) : matches
}

/** Stable sort: newest `added` timestamp first; ties and missing timestamps keep their incoming (alphabetical) order. */
export function newestAddedFirst<T>(items: T[], added: (item: T) => string | undefined): T[] {
  return items
    .map((item, i) => ({ item, i, t: Date.parse(added(item) ?? '') || 0 }))
    .sort((a, b) => b.t - a.t || a.i - b.i)
    .map((x) => x.item)
}
