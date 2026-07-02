import { describe, expect, it } from 'vitest'

import { validateExpression } from './validation'

describe('validateExpression', () => {
  it('accepts a normal expression', () => {
    expect(validateExpression('3*(58/5)/(5.5-6)')).toEqual({ ok: true })
    expect(validateExpression('ln(2)+sqrt(9)')).toEqual({ ok: true })
  })

  it('rejects empty or whitespace-only input', () => {
    expect(validateExpression('').ok).toBe(false)
    expect(validateExpression('   ').ok).toBe(false)
  })

  it('rejects unbalanced parentheses', () => {
    expect(validateExpression('(1+2').ok).toBe(false)
    expect(validateExpression('1+2)').ok).toBe(false)
    expect(validateExpression(')(').ok).toBe(false)
  })

  it('leaves deeper syntax checks to the backend (does not over-reject)', () => {
    // A dangling operator is invalid, but that's the evaluator's call — the
    // client only gates the cheap, unambiguous cases.
    expect(validateExpression('3+').ok).toBe(true)
  })
})
