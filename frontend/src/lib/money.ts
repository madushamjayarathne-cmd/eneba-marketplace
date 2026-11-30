const formatters = new Map<string, Intl.NumberFormat>()

// Amounts stay as integer cents everywhere. Division happens only here, for display.
export function formatMoney(cents: number, currency: string): string {
  let formatter = formatters.get(currency)
  if (!formatter) {
    formatter = new Intl.NumberFormat('en-IE', { style: 'currency', currency })
    formatters.set(currency, formatter)
  }
  return formatter.format(cents / 100)
}

// Parses user input such as "12", "12.5" or "12,50" into cents using integer arithmetic only.
export function parseMajorToCents(input: string): number | null {
  const match = /^(\d{1,9})(?:[.,](\d{1,2}))?$/.exec(input.trim())
  if (!match) return null
  const whole = Number(match[1])
  const fraction = Number((match[2] ?? '').padEnd(2, '0'))
  return whole * 100 + fraction
}

// Inverse of parseMajorToCents, used to pre-fill price inputs from URL params.
export function formatMajorInput(cents: number): string {
  const whole = Math.floor(cents / 100)
  const fraction = cents % 100
  return fraction === 0 ? String(whole) : `${whole}.${String(fraction).padStart(2, '0')}`
}
