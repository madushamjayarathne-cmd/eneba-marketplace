import { describe, expect, it } from 'vitest'
import { formatMajorInput, parseMajorToCents } from './money'

describe('parseMajorToCents', () => {
  it('converts whole and fractional amounts to integer cents', () => {
    expect(parseMajorToCents('12')).toBe(1200)
    expect(parseMajorToCents('12.5')).toBe(1250)
    expect(parseMajorToCents('12,50')).toBe(1250)
    expect(parseMajorToCents('0.07')).toBe(7)
  })

  it('rejects amounts with more than two decimals or non-numeric text', () => {
    expect(parseMajorToCents('1.234')).toBeNull()
    expect(parseMajorToCents('abc')).toBeNull()
    expect(parseMajorToCents('-5')).toBeNull()
  })
})

describe('formatMajorInput', () => {
  it('round-trips with parseMajorToCents', () => {
    for (const cents of [0, 5, 1200, 1250]) {
      expect(parseMajorToCents(formatMajorInput(cents))).toBe(cents)
    }
  })
})
