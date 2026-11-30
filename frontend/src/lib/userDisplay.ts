import type { User } from '../api/types'

// Accounts created before names existed have empty names, so the email is the fallback label.
export function fullName(user: Pick<User, 'first_name' | 'last_name' | 'email'>): string {
  const name = [user.first_name, user.last_name].filter(Boolean).join(' ').trim()
  return name || user.email
}

export function initials(user: Pick<User, 'first_name' | 'last_name' | 'email'>): string {
  const letters = [user.first_name, user.last_name].map((part) => part.trim().charAt(0)).filter(Boolean)
  if (letters.length > 0) return letters.join('').toUpperCase()
  return (user.email.charAt(0) || '?').toUpperCase()
}
