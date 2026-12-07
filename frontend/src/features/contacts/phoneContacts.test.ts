import { describe, expect, it } from 'vitest'
import { contactsToVcf } from './phoneContacts'

describe('contactsToVcf', () => {
  it('writes one card per contact with all numbers', () => {
    const vcf = contactsToVcf([
      { name: ['Ravi Kumar'], tel: ['+91 98765 43210', '+91 98765 43210', '040 1234'], email: ['ravi@example.com'] },
    ])
    expect(vcf).toBe(
      [
        'BEGIN:VCARD',
        'VERSION:3.0',
        'FN:Ravi Kumar',
        'TEL:+91 98765 43210',
        'TEL:040 1234',
        'EMAIL:ravi@example.com',
        'END:VCARD',
        '',
      ].join('\r\n'),
    )
  })

  it('drops contacts with no number and falls back to the number as name', () => {
    const vcf = contactsToVcf([{ name: ['No Phone'] }, { name: [], tel: ['+31 6 12345678'] }])
    expect(vcf).not.toContain('No Phone')
    expect(vcf).toContain('FN:+31 6 12345678')
  })

  it('escapes commas and strips newlines in names', () => {
    expect(contactsToVcf([{ name: ['Das, Mitra\nAunty'], tel: ['1'] }])).toContain('FN:Das\\, Mitra Aunty')
  })

  it('returns empty string when nothing has a number', () => {
    expect(contactsToVcf([])).toBe('')
  })
})
