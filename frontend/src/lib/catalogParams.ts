export const SORT_VALUES = ['popularity', 'price_asc', 'price_desc', 'name_asc'] as const
export type SortValue = (typeof SORT_VALUES)[number]

export const SORT_LABELS: Record<SortValue, string> = {
  popularity: 'Popularity',
  price_asc: 'Price: low to high',
  price_desc: 'Price: high to low',
  name_asc: 'Name: A to Z',
}

export const KIND_VALUES = ['game', 'gift_card', 'subscription'] as const
export type KindValue = (typeof KIND_VALUES)[number]

export const KIND_LABELS: Record<KindValue, string> = {
  game: 'Games',
  gift_card: 'Gift cards',
  subscription: 'Subscriptions',
}

export interface CatalogFilters {
  q: string
  platform: string
  region: string
  kind: KindValue | ''
  minPriceCents: number | null
  maxPriceCents: number | null
  sort: SortValue
  page: number
}

export const DEFAULT_FILTERS: CatalogFilters = {
  q: '',
  platform: '',
  region: '',
  kind: '',
  minPriceCents: null,
  maxPriceCents: null,
  sort: 'popularity',
  page: 1,
}

const CODE_PATTERN = /^[a-z0-9_-]{1,32}$/
const INTEGER_PATTERN = /^\d{1,12}$/
const MAX_QUERY_LENGTH = 100

function parseCode(raw: string | null): string {
  return raw !== null && CODE_PATTERN.test(raw) ? raw : ''
}

function parseWholeNumber(raw: string | null): number | null {
  return raw !== null && INTEGER_PATTERN.test(raw) ? Number(raw) : null
}

// Unknown or malformed URL values fall back to defaults instead of failing the page.
export function parseCatalogParams(params: URLSearchParams): CatalogFilters {
  const sortRaw = params.get('sort')
  const kindRaw = params.get('kind')
  const page = parseWholeNumber(params.get('page'))

  return {
    q: (params.get('q') ?? '').trim().slice(0, MAX_QUERY_LENGTH),
    platform: parseCode(params.get('platform')),
    region: parseCode(params.get('region')),
    kind: KIND_VALUES.find((value) => value === kindRaw) ?? '',
    minPriceCents: parseWholeNumber(params.get('min_price')),
    maxPriceCents: parseWholeNumber(params.get('max_price')),
    sort: SORT_VALUES.find((value) => value === sortRaw) ?? DEFAULT_FILTERS.sort,
    page: page && page > 0 ? page : 1,
  }
}

// Defaults are omitted so shareable URLs stay short. The same query string is sent to the API.
export function serializeCatalogParams(filters: CatalogFilters): URLSearchParams {
  const params = new URLSearchParams()
  const q = filters.q.trim()
  if (q) params.set('q', q)
  if (filters.platform) params.set('platform', filters.platform)
  if (filters.region) params.set('region', filters.region)
  if (filters.kind) params.set('kind', filters.kind)
  if (filters.minPriceCents !== null) params.set('min_price', String(filters.minPriceCents))
  if (filters.maxPriceCents !== null) params.set('max_price', String(filters.maxPriceCents))
  if (filters.sort !== DEFAULT_FILTERS.sort) params.set('sort', filters.sort)
  if (filters.page > 1) params.set('page', String(filters.page))
  return params
}
