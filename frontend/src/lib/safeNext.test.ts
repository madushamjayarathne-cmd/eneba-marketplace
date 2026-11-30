import { describe, expect, it } from 'vitest'
import { classifyLink, safeNextPath } from './safeNext'

describe('safeNextPath', () => {
  it('keeps same-site relative paths including query strings', () => {
    expect(safeNextPath('/store?q=ember&page=2')).toBe('/store?q=ember&page=2')
  })

  it('rejects protocol-relative, backslash, absolute and control-character targets', () => {
    expect(safeNextPath('//evil.example')).toBe('/')
    expect(safeNextPath('/\\evil.example')).toBe('/')
    expect(safeNextPath('https://evil.example')).toBe('/')
    expect(safeNextPath('/store\r\nSet-Cookie: x')).toBe('/')
    expect(safeNextPath(undefined)).toBe('/')
  })
})

describe('classifyLink', () => {
  it('sends only https URLs outside the router', () => {
    expect(classifyLink('https://example.com/a')).toEqual({ kind: 'external', href: 'https://example.com/a' })
    expect(classifyLink('javascript:alert(1)')).toBeNull()
    expect(classifyLink('http://example.com')).toBeNull()
  })
})
