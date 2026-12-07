import { describe, expect, it } from 'vitest'
import { eligibleForKind, estimateMinutes, inSegment, isAlreadyMessaged, selectableForKind } from './eta'
import { formatWhatsApp } from '@/components/whatsapp/whatsappFormat'

describe('estimateMinutes', () => {
  it('is zero for one guest and includes breaks after 50', () => {
    expect(estimateMinutes(1)).toBe(0)
    expect(estimateMinutes(10)).toBe(3)
    expect(estimateMinutes(51)).toBe(22)
  })
})

describe('eligibleForKind', () => {
  it('invites only drafts and failures; reminds only invited guests', () => {
    expect(eligibleForKind('invite', 'draft')).toBe(true)
    expect(eligibleForKind('invite', 'sent')).toBe(false)
    expect(eligibleForKind('reminder', 'read')).toBe(true)
    expect(eligibleForKind('reminder', 'draft')).toBe(false)
  })
})

describe('formatWhatsApp', () => {
  it('turns *bold*, _italic_ and links into nodes', () => {
    const nodes = formatWhatsApp('Hi *Mama*, see _you_ at https://x.y/z')
    expect(nodes).toHaveLength(6)
    expect(nodes[0]).toBe('Hi ')
  })
})

describe('resend helpers', () => {
  it('knows who was already messaged', () => {
    expect(['sent', 'delivered', 'read'].every(isAlreadyMessaged)).toBe(true)
    expect(['draft', 'failed', 'queued'].some(isAlreadyMessaged)).toBe(false)
  })
  it('never lets an in-flight guest be selected', () => {
    expect(selectableForKind('invite', 'queued')).toBe(false)
    expect(selectableForKind('invite', 'read')).toBe(true)
    expect(selectableForKind('reminder', 'draft')).toBe(false)
  })
  it('groups guests into recipient segments', () => {
    const now = new Date('2026-12-08T12:00:00Z').getTime()
    expect(inSegment('pending', 'draft', null, now)).toBe(true)
    expect(inSegment('failed', 'failed', null, now)).toBe(true)
    expect(inSegment('undelivered', 'sent', '2026-12-08T05:00:00Z', now)).toBe(true)
    expect(inSegment('undelivered', 'sent', '2026-12-08T10:00:00Z', now)).toBe(false) // only 2 h ago
    expect(inSegment('unread', 'delivered', null, now)).toBe(true)
    expect(inSegment('everyone', 'queued', null, now)).toBe(false)
    expect(inSegment('everyone', 'read', null, now)).toBe(true)
  })
})

describe('newestAddedFirst', () => {
  it('puts the latest added first and keeps alphabetical order for ties', async () => {
    const { newestAddedFirst } = await import('@/features/guests/guestFilter')
    const rows = [
      { n: 'A', t: '2026-12-08T10:00:00Z' },
      { n: 'B', t: '2026-12-08T12:00:00Z' },
      { n: 'C', t: '2026-12-08T12:00:00Z' },
    ]
    expect(newestAddedFirst(rows, (r) => r.t).map((r) => r.n)).toEqual(['B', 'C', 'A'])
  })
})
