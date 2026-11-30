import { describe, expect, it } from 'vitest'
import { DEFAULT_FILTERS, parseCatalogParams, serializeCatalogParams } from './catalogParams'

describe('parseCatalogParams', () => {
  it('falls back to defaults for unknown sort, kind and malformed values', () => {
    const filters = parseCatalogParams(
      new URLSearchParams('sort=drop_table&kind=bogus&platform=PC%20X&page=-2&min_price=abc'),
    )
    expect(filters.sort).toBe(DEFAULT_FILTERS.sort)
    expect(filters.kind).toBe('')
    expect(filters.platform).toBe('')
    expect(filters.page).toBe(1)
    expect(filters.minPriceCents).toBeNull()
  })

  it('reads price bounds as integer cents', () => {
    const filters = parseCatalogParams(new URLSearchParams('min_price=1000&max_price=2500'))
    expect(filters.minPriceCents).toBe(1000)
    expect(filters.maxPriceCents).toBe(2500)
  })
})

describe('serializeCatalogParams', () => {
  it('omits default values so shareable URLs stay short', () => {
    expect(serializeCatalogParams(DEFAULT_FILTERS).toString()).toBe('')
  })

  it('round-trips a populated filter set through the URL', () => {
    const original = new URLSearchParams('q=ember&platform=pc&region=eu&kind=game&min_price=500&sort=price_desc&page=3')
    const filters = parseCatalogParams(original)
    expect(serializeCatalogParams(filters).toString()).toBe(original.toString())
  })
})
