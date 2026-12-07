import { utcToZonedLocal, zonedLocalToUtc } from './datetime'
import { flagEmoji } from './regions'

describe('datetime helpers', () => {
  it('interprets datetime-local in the event time zone and returns UTC', () => {
    expect(zonedLocalToUtc('2026-03-14T10:00', 'Asia/Kolkata')).toBe('2026-03-14T04:30:00Z')
    expect(zonedLocalToUtc('2026-07-01T12:00', 'Europe/Amsterdam')).toBe('2026-07-01T10:00:00Z')
    expect(zonedLocalToUtc('2026-12-01T12:00', 'Europe/Amsterdam')).toBe('2026-12-01T11:00:00Z')
  })

  it('round-trips UTC back to the wall clock', () => {
    expect(utcToZonedLocal('2026-03-14T04:30:00Z', 'Asia/Kolkata')).toBe('2026-03-14T10:00')
    expect(utcToZonedLocal(zonedLocalToUtc('2027-01-20T19:45', 'Asia/Kolkata'), 'Asia/Kolkata')).toBe('2027-01-20T19:45')
  })

  it('builds a flag emoji from a region code', () => {
    expect(flagEmoji('IN')).toBe('🇮🇳')
    expect(flagEmoji('nl')).toBe('🇳🇱')
    expect(flagEmoji('')).toBe('🏳️')
  })
})
