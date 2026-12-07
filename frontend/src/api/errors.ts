import type { FetchBaseQueryError } from '@reduxjs/toolkit/query'
import type { SerializedError } from '@reduxjs/toolkit'
import type { ApiErrorBody } from './types'

function isApiErrorBody(data: unknown): data is ApiErrorBody {
  return (
    typeof data === 'object' &&
    data !== null &&
    'error' in data &&
    typeof (data as ApiErrorBody).error?.message === 'string'
  )
}

/** Turns an RTK Query error into a human-readable message. */
export function errorMessage(err: unknown, fallback = 'Something went wrong. Please try again.'): string {
  if (!err) return fallback
  const e = err as FetchBaseQueryError | SerializedError
  if ('status' in e) {
    if (isApiErrorBody(e.data)) return e.data.error.message
    if (e.status === 'FETCH_ERROR') return 'Cannot reach the server.'
    if (typeof e.status === 'number' && e.status === 401) return 'Your session has expired. Please sign in again.'
    if (typeof e.status === 'number' && e.status === 403) return 'You do not have permission to do that.'
    return fallback
  }
  return e.message ?? fallback
}
