/**
 * Wire-contract types.
 *
 * These mirror the Go structs in `backend/internal/api/models.go`
 * field-for-field. Keeping them in lock-step is what makes the client/server
 * boundary type-safe: a change on one side that isn't reflected here surfaces
 * as a TypeScript error at the call site rather than a runtime surprise.
 *
 * The contract is deliberately tiny — the whole calculation travels as a single
 * expression string, and all the arithmetic/precedence work happens server-side.
 */

/** Mirrors Go `CalculationRequest`. */
export interface CalculationRequest {
  expression: string
}

/** Mirrors Go `CalculationResponse`. The backend echoes the expression back so
 *  the client can pair a result with its input for the history log. */
export interface CalculationResponse {
  expression: string
  result: number
}

/** Mirrors Go `ErrorResponse` (the uniform error envelope). */
export interface ApiErrorBody {
  error: string
  message: string
}
