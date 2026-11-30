const BASE_ORIGIN = 'http://localhost'

function hasControlCharacter(value: string): boolean {
  for (const char of value) {
    const code = char.codePointAt(0) ?? 0
    if (code <= 0x1f || code === 0x7f) return true
  }
  return false
}

// Only same-site relative paths are allowed, which blocks open redirects such as //evil.example.
export function safeNextPath(raw: string | null | undefined): string {
  if (!raw || raw.length > 512) return '/'
  if (!raw.startsWith('/') || raw.startsWith('//') || raw.startsWith('/\\')) return '/'
  if (hasControlCharacter(raw)) return '/'
  return new URL(raw, BASE_ORIGIN).origin === BASE_ORIGIN ? raw : '/'
}

export type SafeLink = { kind: 'internal'; to: string } | { kind: 'external'; href: string }

// CMS-driven links are untrusted. Internal paths go through the router; only https URLs open externally.
export function classifyLink(href: string): SafeLink | null {
  if (safeNextPath(href) === href) return { kind: 'internal', to: href }
  try {
    const url = new URL(href)
    if (url.protocol === 'https:') return { kind: 'external', href: url.toString() }
  } catch {
    return null
  }
  return null
}
