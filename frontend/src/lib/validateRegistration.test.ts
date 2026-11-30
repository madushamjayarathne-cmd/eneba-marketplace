import { describe, expect, it } from 'vitest'
import { validateRegistration, validateProfile, type RegistrationValues } from './validateRegistration'

const valid: RegistrationValues = {
  first_name: 'Ada',
  last_name: "O'Neil-Smith",
  email: 'ada@example.test',
  password: 'correct horse',
  confirm_password: 'correct horse',
}

describe('validateRegistration', () => {
  it('accepts a complete, consistent form', () => {
    expect(validateRegistration(valid)).toEqual({})
  })

  it.each([
    ['empty first name', { first_name: '   ' }, 'first_name', 'Required.'],
    ['digits in last name', { last_name: 'Smith2' }, 'last_name', 'Use 1 to 50 letters, spaces, hyphens, apostrophes or periods.'],
    ['name over 50 characters', { first_name: 'a'.repeat(51) }, 'first_name', 'Use 1 to 50 letters, spaces, hyphens, apostrophes or periods.'],
    ['malformed email', { email: 'ada@example' }, 'email', 'Enter a valid email address.'],
    ['short password', { password: 'short', confirm_password: 'short' }, 'password', 'Use at least 8 characters.'],
    ['password over 72 bytes', { password: 'é'.repeat(37), confirm_password: 'é'.repeat(37) }, 'password', 'Use at most 72 bytes.'],
    ['mismatched confirmation', { confirm_password: 'correct horsf' }, 'confirm_password', 'Passwords do not match.'],
  ])('reports %s on the right field', (_label, override, field, message) => {
    expect(validateRegistration({ ...valid, ...override })).toEqual({ [field]: message })
  })

  it('accepts a password of exactly 8 characters', () => {
    const values = { ...valid, password: '12345678', confirm_password: '12345678' }
    expect(validateRegistration(values)).toEqual({})
  })

  it('reports every missing field at once', () => {
    const errors = validateRegistration({ first_name: '', last_name: '', email: '', password: '', confirm_password: '' })
    expect(Object.keys(errors).sort()).toEqual(['confirm_password', 'email', 'first_name', 'last_name', 'password'])
  })
})

describe('validateProfile', () => {
  it('applies the same name rules to profile edits', () => {
    expect(validateProfile({ first_name: 'Ada', last_name: 'Lovelace' })).toEqual({})
    expect(validateProfile({ first_name: '', last_name: 'Bad$' })).toEqual({
      first_name: 'Required.',
      last_name: 'Use 1 to 50 letters, spaces, hyphens, apostrophes or periods.',
    })
  })
})
