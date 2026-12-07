// Contact Picker API (Android Chrome, secure contexts only). Not in lib.dom yet.
// https://developer.mozilla.org/docs/Web/API/Contact_Picker_API

export interface PickedContact {
  name?: string[]
  tel?: string[]
  email?: string[]
}

type ContactProperty = 'name' | 'tel' | 'email' | 'address' | 'icon'

interface ContactsManager {
  select(properties: ContactProperty[], options?: { multiple?: boolean }): Promise<PickedContact[]>
  getProperties?(): Promise<ContactProperty[]>
}

function contactsManager(): ContactsManager | undefined {
  if (typeof window === 'undefined' || !window.isSecureContext) return undefined
  const nav = navigator as Navigator & { contacts?: ContactsManager }
  return nav.contacts && typeof nav.contacts.select === 'function' ? nav.contacts : undefined
}

/** True where the browser can open the phone's own contact picker (today: Android Chrome over HTTPS). */
export function isContactPickerSupported(): boolean {
  return contactsManager() !== undefined
}

/**
 * Opens the phone's contact picker. Resolves to [] when the user cancels.
 * Must be called from a user gesture (click/tap).
 */
export async function pickPhoneContacts(): Promise<PickedContact[]> {
  const mgr = contactsManager()
  if (!mgr) throw new Error('This browser cannot open your phone contacts.')
  let props: ContactProperty[] = ['name', 'tel']
  try {
    const available = (await mgr.getProperties?.()) ?? []
    if (available.includes('email')) props = [...props, 'email']
  } catch {
    // getProperties is optional; name + tel is enough.
  }
  return mgr.select(props, { multiple: true })
}

function clean(v: string): string {
  // One line per property; the backend parser unescapes "\,".
  return v.replace(/[\r\n]+/g, ' ').trim().replace(/,/g, '\\,')
}

/**
 * Turns picked contacts into a vCard 3.0 file so they go through the same
 * import → preview → commit flow as a phone export. Contacts with no number are dropped.
 */
export function contactsToVcf(contacts: PickedContact[]): string {
  const cards: string[] = []
  for (const c of contacts) {
    const tels = (c.tel ?? []).map((t) => t.trim()).filter(Boolean)
    if (tels.length === 0) continue
    const lines = ['BEGIN:VCARD', 'VERSION:3.0']
    const name = (c.name ?? []).map((n) => n.trim()).find(Boolean)
    lines.push(`FN:${clean(name ?? tels[0])}`)
    for (const t of new Set(tels)) lines.push(`TEL:${t.replace(/[\r\n]+/g, '')}`)
    const email = (c.email ?? []).map((e) => e.trim()).find(Boolean)
    if (email) lines.push(`EMAIL:${clean(email)}`)
    lines.push('END:VCARD')
    cards.push(lines.join('\r\n'))
  }
  return cards.length ? cards.join('\r\n') + '\r\n' : ''
}
