import { afterEach, describe, expect, it, vi } from 'vitest'

import { calculate, CalculatorApiError } from './calculatorApi'

describe('calculate', () => {
  const originalFetch = globalThis.fetch

  afterEach(() => {
    globalThis.fetch = originalFetch
    vi.restoreAllMocks()
  })

  it('returns the parsed result on a 200 response', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: true,
      status: 200,
      json: async () => ({ expression: '2+3', result: 5 }),
    }) as unknown as typeof fetch

    const res = await calculate({ expression: '2+3' })
    expect(res.result).toBe(5)
    expect(res.expression).toBe('2+3')
  })

  it('maps a 422 error envelope to a "math" CalculatorApiError', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 422,
      json: async () => ({
        error: 'division_by_zero',
        message: 'division by zero is undefined',
      }),
    }) as unknown as typeof fetch

    await expect(calculate({ expression: '1/0' })).rejects.toMatchObject({
      kind: 'math',
      code: 'division_by_zero',
      status: 422,
    })
  })

  it('maps a 400 error envelope to a "validation" CalculatorApiError', async () => {
    globalThis.fetch = vi.fn().mockResolvedValue({
      ok: false,
      status: 400,
      json: async () => ({
        error: 'invalid_expression',
        message: 'expression is not valid',
      }),
    }) as unknown as typeof fetch

    await expect(calculate({ expression: '3+' })).rejects.toMatchObject({
      kind: 'validation',
      code: 'invalid_expression',
      status: 400,
    })
  })

  it('wraps a network failure as a "network" CalculatorApiError', async () => {
    globalThis.fetch = vi
      .fn()
      .mockRejectedValue(new TypeError('Failed to fetch')) as unknown as typeof fetch

    const err = await calculate({ expression: '1+2' }).catch((e) => e)
    expect(err).toBeInstanceOf(CalculatorApiError)
    expect(err.kind).toBe('network')
  })
})
