export interface RegistrationValues {
  first_name: string
  last_name: string
  email: string
  password: string
  confirm_password: string
}

export type RegistrationErrors = Partial<Record<keyof RegistrationValues, string>>

// These rules mirror the backend (service/auth.go). The server stays the authority and its details are shown too.
const NAME_CHARS = /^[\p{L} '.-]+$/u
const EMAIL_SHAPE = /^[^\s@]+@[^\s@]+\.[^\s@]+$/
const NAME_MESSAGE = 'Use 1 to 50 letters, spaces, hyphens, apostrophes or periods.'

function nameError(raw: string): string | undefined {
  const name = raw.trim()
  if (!name) return 'Required.'
  if (name.length > 50 || !NAME_CHARS.test(name) || !/\p{L}/u.test(name)) return NAME_MESSAGE
  return undefined
}

export function validateRegistration(values: RegistrationValues): RegistrationErrors {
  const errors: RegistrationErrors = {}
  errors.first_name = nameError(values.first_name)
  errors.last_name = nameError(values.last_name)

  const email = values.email.trim()
  if (!email) errors.email = 'Required.'
  else if (email.length > 254 || !EMAIL_SHAPE.test(email)) errors.email = 'Enter a valid email address.'

  if (!values.password) errors.password = 'Required.'
  else if ([...values.password].length < 8) errors.password = 'Use at least 8 characters.'
  else if (new TextEncoder().encode(values.password).length > 72) errors.password = 'Use at most 72 bytes.'

  if (!values.confirm_password) errors.confirm_password = 'Required.'
  else if (values.confirm_password !== values.password) errors.confirm_password = 'Passwords do not match.'

  return Object.fromEntries(Object.entries(errors).filter(([, v]) => v)) as RegistrationErrors
}

export interface ProfileValues {
  first_name: string
  last_name: string
}

export type ProfileErrors = Partial<Record<keyof ProfileValues, string>>

export function validateProfile(values: ProfileValues): ProfileErrors {
  const errors: ProfileErrors = {
    first_name: nameError(values.first_name),
    last_name: nameError(values.last_name),
  }
  return Object.fromEntries(Object.entries(errors).filter(([, v]) => v)) as ProfileErrors
}
