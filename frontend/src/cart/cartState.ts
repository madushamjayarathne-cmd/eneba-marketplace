export const CART_MAX_LINES = 20
export const CART_MAX_QUANTITY = 10
export const CART_STORAGE_KEY = 'key-market.cart.v1'

const ID_PATTERN = /^[A-Za-z0-9_-]{1,64}$/
const SLUG_PATTERN = /^[a-z0-9-]{1,120}$/
const CURRENCY_PATTERN = /^[A-Z]{3}$/
const MAX_UNIT_PRICE_CENTS = 100_000_000

// Only the display snapshot is stored. Checkout always reprices on the server, and no tokens or personal data are kept.
export interface CartLine {
  offerId: string
  productSlug: string
  productName: string
  sellerName: string
  unitPriceCents: number
  currency: string
  quantity: number
}

export type NewCartLine = Omit<CartLine, 'quantity'>

export type AddLineResult = { lines: CartLine[]; added: true } | { lines: CartLine[]; added: false; reason: 'cart_full' }

export function clampQuantity(quantity: number): number {
  return Math.min(CART_MAX_QUANTITY, Math.max(1, Math.trunc(quantity)))
}

export function addLine(lines: CartLine[], line: NewCartLine, quantity: number): AddLineResult {
  const requested = clampQuantity(quantity)
  const index = lines.findIndex((existing) => existing.offerId === line.offerId)

  if (index >= 0) {
    const updated = lines.slice()
    updated[index] = { ...updated[index], quantity: clampQuantity(updated[index].quantity + requested) }
    return { lines: updated, added: true }
  }

  if (lines.length >= CART_MAX_LINES) {
    return { lines, added: false, reason: 'cart_full' }
  }

  return { lines: [...lines, { ...line, quantity: requested }], added: true }
}

export function setLineQuantity(lines: CartLine[], offerId: string, quantity: number): CartLine[] {
  return lines.map((line) => (line.offerId === offerId ? { ...line, quantity: clampQuantity(quantity) } : line))
}

export function removeLine(lines: CartLine[], offerId: string): CartLine[] {
  return lines.filter((line) => line.offerId !== offerId)
}

export function cartItemCount(lines: CartLine[]): number {
  return lines.reduce((total, line) => total + line.quantity, 0)
}

// Returns null when lines mix currencies, because a single estimated total would be misleading.
export function cartSubtotal(lines: CartLine[]): { cents: number; currency: string } | null {
  if (lines.length === 0) return null
  const currency = lines[0].currency
  if (lines.some((line) => line.currency !== currency)) return null
  const cents = lines.reduce((total, line) => total + line.unitPriceCents * line.quantity, 0)
  return { cents, currency }
}

function isSafeInteger(value: unknown): value is number {
  return typeof value === 'number' && Number.isSafeInteger(value)
}

function parseLine(value: unknown): CartLine | null {
  if (typeof value !== 'object' || value === null) return null
  const raw = value as Record<string, unknown>

  const { offerId, productSlug, productName, sellerName, unitPriceCents, currency, quantity } = raw
  if (typeof offerId !== 'string' || !ID_PATTERN.test(offerId)) return null
  if (typeof productSlug !== 'string' || !SLUG_PATTERN.test(productSlug)) return null
  if (typeof productName !== 'string' || productName.trim().length === 0 || productName.length > 200) return null
  if (typeof sellerName !== 'string' || sellerName.trim().length === 0 || sellerName.length > 100) return null
  if (!isSafeInteger(unitPriceCents) || unitPriceCents < 0 || unitPriceCents > MAX_UNIT_PRICE_CENTS) return null
  if (typeof currency !== 'string' || !CURRENCY_PATTERN.test(currency)) return null
  if (!isSafeInteger(quantity) || quantity < 1 || quantity > CART_MAX_QUANTITY) return null

  return { offerId, productSlug, productName, sellerName, unitPriceCents, currency, quantity }
}

// Stored data is untrusted: invalid or duplicate entries are dropped rather than rendered.
export function sanitizeCartLines(raw: unknown): CartLine[] {
  if (!Array.isArray(raw)) return []
  const seen = new Set<string>()
  const lines: CartLine[] = []
  for (const item of raw) {
    const line = parseLine(item)
    if (!line || seen.has(line.offerId)) continue
    seen.add(line.offerId)
    lines.push(line)
    if (lines.length === CART_MAX_LINES) break
  }
  return lines
}

export function loadCartLines(storage: Pick<Storage, 'getItem'>): CartLine[] {
  try {
    const stored = storage.getItem(CART_STORAGE_KEY)
    return stored === null ? [] : sanitizeCartLines(JSON.parse(stored))
  } catch {
    return []
  }
}

export function saveCartLines(storage: Pick<Storage, 'setItem'>, lines: CartLine[]): void {
  try {
    storage.setItem(CART_STORAGE_KEY, JSON.stringify(lines))
  } catch {
    // Storage can be full or disabled. The cart still works for this session.
  }
}
