import { inQuietHours } from './Preflight'

const s = { quiet_hours_start: '21:30', quiet_hours_end: '08:00', timezone: 'Asia/Kolkata' }

describe('inQuietHours', () => {
  it('is quiet late at night and early morning (wraps midnight)', () => {
    expect(inQuietHours(s, new Date('2026-12-08T17:00:00Z'))).toBe(true) // 22:30 IST
    expect(inQuietHours(s, new Date('2026-12-08T01:00:00Z'))).toBe(true) // 06:30 IST
  })
  it('is not quiet during the day', () => {
    expect(inQuietHours(s, new Date('2026-12-08T06:30:00Z'))).toBe(false) // 12:00 IST
  })
})
