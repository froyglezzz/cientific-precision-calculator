/**
 * The single choke-point for talking to the calculator backend.
 *
 * Everything the UI needs to know about a failure is expressed through one
 * typed error class (CalculatorApiError) with a discriminating `kind`, so
 * components never have to reason about raw fetch/Response/HTTP details.
 */

import type {
  ApiErrorBody,
  CalculationRequest,
  CalculationResponse,
} from '../types/calculator'

/**
 * Base URL for the API. Empty by default so requests are same-origin and
 * relative ("/api/..."): in dev the Vite proxy forwards them to the Go server,
 * and in the Docker image nginx reverse-proxies them. Override with
 * VITE_API_BASE_URL to point at a remote backend.
 */
const API_BASE_URL = import.meta.env.VITE_API_BASE_URL ?? ''

/** Abort a request that hangs longer than this, so the UI never gets stuck. */
const REQUEST_TIMEOUT_MS = 10_000

/** The category of failure, used by the UI to pick the right message/severity. */
export type ApiErrorKind =
  | 'validation' // 400 — bad request shape (should be rare; client pre-validates)
  | 'math' //       422 — well-formed request, undefined maths
  | 'network' //    could not reach the server
  | 'timeout' //    server did not answer in time
  | 'server' //     5xx
  | 'unknown'

/**
 * One error type to rule them all. Extends Error (with explicit field
 * declarations rather than TS parameter properties, which `erasableSyntaxOnly`
 * forbids) so it behaves like a normal error while carrying structured data.
 */
export class CalculatorApiError extends Error {
  readonly kind: ApiErrorKind
  readonly code: string
  readonly status?: number

  constructor(message: string, kind: ApiErrorKind, code: string, status?: number) {
    super(message)
    this.name = 'CalculatorApiError'
    this.kind = kind
    this.code = code
    this.status = status
  }
}

/** POST a calculation and resolve with the typed result, or throw CalculatorApiError. */
export async function calculate(
  request: CalculationRequest,
): Promise<CalculationResponse> {
  const controller = new AbortController()
  let didTimeout = false
  const timeoutId = setTimeout(() => {
    didTimeout = true
    controller.abort()
  }, REQUEST_TIMEOUT_MS)

  let response: Response
  try {
    response = await fetch(`${API_BASE_URL}/api/calculate`, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(request),
      signal: controller.signal,
    })
  } catch {
    // fetch rejects only on network failure or abort — never on HTTP status.
    if (didTimeout) {
      throw new CalculatorApiError(
        'The server took too long to respond. Please try again.',
        'timeout',
        'timeout',
      )
    }
    throw new CalculatorApiError(
      'Could not reach the calculator server. Check your connection and try again.',
      'network',
      'network_error',
    )
  } finally {
    clearTimeout(timeoutId)
  }

  if (!response.ok) {
    const body = await safeParseError(response)
    throw new CalculatorApiError(
      body?.message ?? `Request failed (HTTP ${response.status}).`,
      classifyStatus(response.status),
      body?.error ?? 'http_error',
      response.status,
    )
  }

  return (await response.json()) as CalculationResponse
}

function classifyStatus(status: number): ApiErrorKind {
  if (status === 400) return 'validation'
  if (status === 422) return 'math'
  if (status >= 500) return 'server'
  return 'unknown'
}

/** Parse the error envelope defensively — a non-JSON error body must not crash. */
async function safeParseError(response: Response): Promise<ApiErrorBody | null> {
  try {
    return (await response.json()) as ApiErrorBody
  } catch {
    return null
  }
}
