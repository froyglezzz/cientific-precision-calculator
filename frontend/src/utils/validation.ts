/**
 * Client-side expression validation.
 *
 * This is the FIRST line of defence, not the only one. Its job is instant
 * feedback and avoiding a pointless round-trip for input the backend would
 * obviously reject. The Go evaluator re-parses and re-validates everything
 * independently (never trust the client), so I deliberately keep this cheap:
 * non-empty + balanced parentheses, and nothing more. Half-reimplementing the
 * parser here would just be a second thing to keep in sync.
 */

/** Discriminated result of validating a raw expression string. */
export type ExpressionValidation = { ok: true } | { ok: false; error: string }

export function validateExpression(raw: string): ExpressionValidation {
  const trimmed = raw.trim()
  if (trimmed === '') {
    return { ok: false, error: 'Enter an expression to calculate.' }
  }

  // Mismatched brackets are the single most common slip when typing a
  // parenthesised equation, and they're trivial to catch here — so we do.
  let depth = 0
  for (const ch of trimmed) {
    if (ch === '(') {
      depth++
    } else if (ch === ')') {
      depth--
      if (depth < 0) {
        // A ')' with no matching '(' before it.
        return { ok: false, error: 'Unbalanced parentheses.' }
      }
    }
  }
  if (depth !== 0) {
    return { ok: false, error: 'Unbalanced parentheses.' }
  }

  return { ok: true }
}
