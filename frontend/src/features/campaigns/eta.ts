/** Rough duration of a campaign from one number: ~14 s per message plus a ~10 min break after every 50. */
export function estimateMinutes(n: number): number {
  if (n <= 1) return 0
  const seconds = (n - 1) * 14 + Math.floor((n - 1) / 50) * 600
  return Math.ceil(seconds / 60)
}

export function eligibleForKind(kind: 'invite' | 'reminder', status: string): boolean {
  if (kind === 'reminder') return status === 'sent' || status === 'delivered' || status === 'read'
  return status === 'draft' || status === 'failed'
}

/** Guests who already received the invite (any delivery stage). Messaging them again is a "resend". */
export function isAlreadyMessaged(status: string): boolean {
  return status === 'sent' || status === 'delivered' || status === 'read'
}

/** Whether a guest can be ticked in the send dialog. Guests already in flight are never selectable. */
export function selectableForKind(kind: 'invite' | 'reminder', status: string): boolean {
  if (kind === 'reminder') return isAlreadyMessaged(status)
  return status !== 'queued'
}

export type Segment = 'pending' | 'failed' | 'undelivered' | 'unread' | 'everyone'

export const SEGMENTS: { id: Segment; label: string; hint: string }[] = [
  { id: 'pending', label: 'Not sent yet', hint: 'Guests who have not been messaged' },
  { id: 'failed', label: 'Failed', hint: 'The last send failed' },
  { id: 'undelivered', label: 'Not delivered', hint: 'Sent over 6 hours ago but never delivered' },
  { id: 'unread', label: 'Not read', hint: 'Delivered but not read' },
  { id: 'everyone', label: 'Everyone', hint: 'All guests, including those already messaged' },
]

export const UNDELIVERED_AFTER_MS = 6 * 3_600_000

/** Whether a guest belongs to a one-click recipient group. `lastSentAt` is the newest send time (ISO). */
export function inSegment(seg: Segment, status: string, lastSentAt: string | null | undefined, now = Date.now()): boolean {
  switch (seg) {
    case 'pending':
      return status === 'draft'
    case 'failed':
      return status === 'failed'
    case 'undelivered':
      return status === 'sent' && !!lastSentAt && now - new Date(lastSentAt).getTime() >= UNDELIVERED_AFTER_MS
    case 'unread':
      return status === 'delivered'
    case 'everyone':
      return status !== 'queued'
  }
}
