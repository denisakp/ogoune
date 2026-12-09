import type { CloudStatusReason } from '@/types/cloud'

export const REASON_MESSAGES: Record<CloudStatusReason, string> = {
  invalid_token: 'Token rejected: create a new token and rotate it',
  insufficient_permission: 'Token lacks a permission: check the required permissions',
  rate_limited: 'Provider asked to slow down: retry later',
  unreachable: 'Provider could not be reached',
}

export const READ_ONLY_UNCONFIRMED_TIP =
  'Add the optional API Tokens Read permission so Ogoune can confirm it'

interface ErrLike {
  message?: string
  code?: string
  retryAfterSec?: number
  retry_after?: number
}

/** Distinct, actionable message per problem+json kind. */
export function cloudErrorMessage(err: unknown): string {
  const e = (err ?? {}) as ErrLike
  switch (e.code) {
    case 'TOKEN_INVALID':
      return 'The provider rejected this token. Create a new token and try again.'
    case 'TOKEN_WRITE_ACCESS':
      return `This token can change your account. Create a read-only token. ${e.message ?? ''}`.trim()
    case 'PROVIDER_RATE_LIMITED': {
      const s = e.retryAfterSec ?? e.retry_after
      return s
        ? `The provider asked to slow down. Retry in ${s} seconds.`
        : 'The provider asked to slow down. Retry in a few minutes.'
    }
    case 'PROVIDER_UNREACHABLE':
      return 'The provider could not be reached. Check its status page and retry shortly.'
    case 'PROVIDER_UNEXPECTED':
      return 'The provider returned an unexpected answer. Retry; if it persists, report it.'
    case 'DUPLICATE_CONNECTION':
      return 'A connection with this token already exists. Rotate that one instead.'
    case 'VALIDATION_FAILED':
      return e.message || 'Some fields are invalid. Fix them and retry.'
    default:
      return e.message || 'Something went wrong. Try again.'
  }
}
