import { ApiError } from '../api/client'

// Server messages are shown only for client errors. Server failures get the fallback so internal details are not exposed.
export function errorMessage(error: unknown, fallback: string): string {
  if (error instanceof ApiError && error.status < 500) return error.message
  return fallback
}
