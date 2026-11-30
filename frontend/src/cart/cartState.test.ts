import { describe, expect, it } from 'vitest'
import {
  CART_MAX_LINES,
  CART_MAX_QUANTITY,
  CART_STORAGE_KEY,
  addLine,
  loadCartLines,
  saveCartLines,
  sanitizeCartLines,
  type CartLine,
  type NewCartLine,
} from './cartState'

function newLine(id: number, overrides: Partial<NewCartLine> = {}): NewCartLine {
  return {
    offerId: `offer-${id}`,
    productSlug: `product-${id}`,
    productName: `Product ${id}`,
    sellerName: 'Seller',
    unitPriceCents: 1000,
    currency: 'EUR',
    ...overrides,
  }
}

function storedLine(id: number): CartLine {
  return { ...newLine(id), quantity: 1 }
}

describe('addLine', () => {
  it('merges quantities for an offer already in the cart and caps them at the maximum', () => {
    const first = addLine([], newLine(1), 8)
    const merged = addLine(first.lines, newLine(1), 5)
    expect(merged.lines).toHaveLength(1)
    expect(merged.lines[0].quantity).toBe(CART_MAX_QUANTITY)
  })

  it('rejects a new offer once the cart holds the maximum number of lines', () => {
    const full = Array.from({ length: CART_MAX_LINES }, (_, index) => storedLine(index))
    const result = addLine(full, newLine(999), 1)
    expect(result).toEqual({ lines: full, added: false, reason: 'cart_full' })
  })
})

describe('sanitizeCartLines', () => {
  it('drops malformed entries and duplicate offers from untrusted storage', () => {
    const lines = sanitizeCartLines([
      storedLine(1),
      storedLine(1),
      { ...storedLine(2), quantity: 99 },
      { ...storedLine(3), currency: 'eur' },
      { ...storedLine(4), offerId: '../../etc' },
      { ...storedLine(5), unitPriceCents: 10.5 },
      storedLine(6),
    ])
    expect(lines.map((line) => line.offerId)).toEqual(['offer-1', 'offer-6'])
  })

  it('returns an empty cart for non-array data', () => {
    expect(sanitizeCartLines({ offerId: 'offer-1' })).toEqual([])
  })
})

describe('loadCartLines', () => {
  it('returns an empty cart when stored JSON is corrupt', () => {
    const storage = { getItem: () => '{not json' }
    expect(loadCartLines(storage)).toEqual([])
  })

  it('restores lines that were saved', () => {
    const saved = new Map<string, string>()
    const storage = {
      getItem: (key: string) => saved.get(key) ?? null,
      setItem: (key: string, value: string) => saved.set(key, value),
    }
    saveCartLines(storage, [storedLine(1)])
    expect(saved.has(CART_STORAGE_KEY)).toBe(true)
    expect(loadCartLines(storage)).toEqual([storedLine(1)])
  })
})
