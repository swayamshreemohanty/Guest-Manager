import type { Contact, GuestEntry } from '@/api/types'

/** Local, unsaved edit for one contact on the invite screen. */
export interface GuestEdit {
  checked?: boolean
  displayName?: string
}

export type GuestEdits = Record<string, GuestEdit>

type GuestContact = Pick<Contact, 'id' | 'full_name' | 'default_display_name' | 'invitation'>

/** Suggested display name: saved invitation name → contact default → the full name. */
export function suggestedDisplayName(contact: GuestContact): string {
  const fromInvite = contact.invitation?.display_name?.trim()
  if (fromInvite) return fromInvite
  const fromDefault = contact.default_display_name?.trim()
  if (fromDefault) return fromDefault
  return contact.full_name.trim()
}

export function isChecked(contact: GuestContact, edits: GuestEdits): boolean {
  return edits[contact.id]?.checked ?? !!contact.invitation
}

/** What the display-name input shows (may be blank while the user is typing). */
export function displayNameValue(contact: GuestContact, edits: GuestEdits): string {
  return edits[contact.id]?.displayName ?? suggestedDisplayName(contact)
}

export interface GuestDiff {
  /** Every ticked contact with its display name — the PUT body's `guests`. */
  guests: GuestEntry[]
  /** Contacts that had an invitation and are now unticked. */
  removeContactIds: string[]
  /** Number of contacts whose state differs from what is saved. */
  changes: number
  /** Number of ticked contacts. */
  selected: number
}

/** Compares local edits with the saved invitations and builds the save request. */
export function computeGuestDiff(contacts: GuestContact[], edits: GuestEdits): GuestDiff {
  const guests: GuestEntry[] = []
  const removeContactIds: string[] = []
  let changes = 0

  for (const c of contacts) {
    const wasInvited = !!c.invitation
    const checked = isChecked(c, edits)
    const name = displayNameValue(c, edits).trim() || suggestedDisplayName({ ...c, invitation: null })

    if (checked) {
      guests.push({ contact_id: c.id, display_name: name })
      if (!wasInvited || name !== (c.invitation?.display_name ?? '')) changes++
    } else if (wasInvited) {
      removeContactIds.push(c.id)
      changes++
    }
  }

  return { guests, removeContactIds, changes, selected: guests.length }
}
