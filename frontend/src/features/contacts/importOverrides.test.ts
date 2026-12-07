import type { PreviewRow } from '@/api/types'
import { buildOverrides, countToSave } from './importOverrides'

const row = (index: number, extra: Partial<PreviewRow> = {}): PreviewRow => ({
  index,
  row: index + 2,
  full_name: `Person ${index}`,
  raw_phone: '98000 00000',
  phone_e164: '+919800000000',
  phone_region: 'IN',
  international: '+91 98000 00000',
  valid: true,
  duplicate: false,
  existing: false,
  ...extra,
})

describe('import overrides', () => {
  const rows = [row(0), row(1, { valid: false, error: 'too short' }), row(2, { duplicate: true }), row(3, { existing: true })]

  it('only sends fields that changed', () => {
    expect(
      buildOverrides(rows, {
        0: { full_name: 'Person 0' },
        1: { region: 'NL' },
        2: { skip: true },
        3: { full_name: ' Mamu ', region: 'NL' },
      }),
    ).toEqual([
      { index: 1, region: 'NL' },
      { index: 2, skip: true },
      { index: 3, full_name: 'Mamu' },
    ])
  })

  it('counts rows that will be saved', () => {
    expect(countToSave(rows, {})).toBe(2)
    expect(countToSave(rows, { 1: { region: 'NL' }, 0: { skip: true } })).toBe(2)
  })
})
