import type { Contact } from '@/api/types'
import { computeGuestDiff, suggestedDisplayName, type GuestEdits } from './guestDiff'

function contact(id: string, full_name: string, extra: Partial<Contact> = {}): Contact {
  return {
    id,
    full_name,
    phone_e164: '+919800000000',
    phone_region: 'IN',
    international: '+91 98000 00000',
    email: null,
    default_display_name: null,
    source: 'vcf',
    notes: null,
    tags: [],
    created_at: '2026-12-01T00:00:00Z',
    invitation: null,
    also_invited_by: [],
    ...extra,
  }
}

const invited = (display_name: string, status: 'draft' | 'sent' = 'draft') => ({ id: `inv-${display_name}`, display_name, status, created_at: '2026-12-01T00:00:00Z' })

describe('suggestedDisplayName', () => {
  it('prefers the invitation name, then the contact default, then the full name', () => {
    expect(suggestedDisplayName(contact('a', 'Rina Das', { invitation: invited('Mausi'), default_display_name: 'Rina' }))).toBe('Mausi')
    expect(suggestedDisplayName(contact('a', 'Sahil Kumar', { default_display_name: 'Sahil Bhai' }))).toBe('Sahil Bhai')
    expect(suggestedDisplayName(contact('a', '  Priya   Mohanty '))).toBe('Priya   Mohanty')
  })
})

describe('computeGuestDiff', () => {
  const contacts = [
    contact('kept', 'Rina Das', { invitation: invited('Mausi') }),
    contact('renamed', 'Sahil Kumar', { invitation: invited('Sahil') }),
    contact('removed', 'Old Friend', { invitation: invited('Friend', 'sent') }),
    contact('added', 'Priya Mohanty', { default_display_name: 'Priya Didi' }),
    contact('untouched', 'Ravi Patra'),
  ]

  it('reports no changes when nothing was edited', () => {
    const diff = computeGuestDiff(contacts, {})
    expect(diff.changes).toBe(0)
    expect(diff.removeContactIds).toEqual([])
    expect(diff.guests.map((g) => g.contact_id)).toEqual(['kept', 'renamed', 'removed'])
  })

  it('sends every ticked row as a guest and unticked invited rows as removals', () => {
    const edits: GuestEdits = {
      renamed: { displayName: '  Sahil Bhai ' },
      removed: { checked: false },
      added: { checked: true },
      untouched: { checked: false },
    }
    const diff = computeGuestDiff(contacts, edits)
    expect(diff.guests).toEqual([
      { contact_id: 'kept', display_name: 'Mausi' },
      { contact_id: 'renamed', display_name: 'Sahil Bhai' },
      { contact_id: 'added', display_name: 'Priya Didi' },
    ])
    expect(diff.removeContactIds).toEqual(['removed'])
    expect(diff.changes).toBe(3)
    expect(diff.selected).toBe(3)
  })

  it('does not count ticking then unticking a new contact as a change', () => {
    const diff = computeGuestDiff(contacts, { untouched: { checked: false, displayName: 'Ravi Mama' } })
    expect(diff.changes).toBe(0)
    expect(diff.removeContactIds).toEqual([])
  })

  it('falls back to a default name when the input is cleared', () => {
    const diff = computeGuestDiff(contacts, { added: { checked: true, displayName: '   ' }, kept: { displayName: '' } })
    expect(diff.guests.find((g) => g.contact_id === 'added')?.display_name).toBe('Priya Didi')
    // Cleared invitation name falls back to the contact default / full name, which differs from "Mausi".
    expect(diff.guests.find((g) => g.contact_id === 'kept')?.display_name).toBe('Rina Das')
  })
})
