import { act, renderHook } from '@testing-library/react'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import * as api from '../api/calculatorApi'
import { reducer, useCalculator } from './useCalculator'

// Mock only the network call; keep the real CalculatorApiError class so the
// hook's `instanceof` check still works.
vi.mock('../api/calculatorApi', async (importOriginal) => {
  const actual = await importOriginal<typeof import('../api/calculatorApi')>()
  return { ...actual, calculate: vi.fn() }
})

describe('reducer — expression builder', () => {
  const base = { expression: '', result: null as string | null, errorLabel: null as string | null }

  it('appends tokens as they are pressed', () => {
    let s = reducer(base, { type: 'INPUT', text: '3' })
    s = reducer(s, { type: 'INPUT', text: '+' })
    s = reducer(s, { type: 'INPUT', text: '5' })
    expect(s.expression).toBe('3+5')
  })

  it('supports multi-character function tokens', () => {
    const s = reducer(base, { type: 'INPUT', text: 'ln(' })
    expect(s.expression).toBe('ln(')
  })

  it('continues from a result when an operator is pressed', () => {
    const withResult = { expression: '2+3', result: '5', errorLabel: null }
    const s = reducer(withResult, { type: 'INPUT', text: '*' })
    expect(s.expression).toBe('5*')
    expect(s.result).toBeNull()
  })

  it('starts fresh when a digit is pressed after a result', () => {
    const withResult = { expression: '2+3', result: '5', errorLabel: null }
    const s = reducer(withResult, { type: 'INPUT', text: '7' })
    expect(s.expression).toBe('7')
  })

  it('backspace removes the last character', () => {
    let s = reducer(base, { type: 'INPUT', text: '4' })
    s = reducer(s, { type: 'INPUT', text: '2' })
    s = reducer(s, { type: 'BACKSPACE' })
    expect(s.expression).toBe('4')
  })

  it('clears everything on CLEAR', () => {
    let s = reducer(base, { type: 'INPUT', text: '9' })
    s = reducer(s, { type: 'CLEAR' })
    expect(s.expression).toBe('')
  })

  it('typing after an error starts a clean expression', () => {
    const errored = { expression: '1/0', result: null, errorLabel: 'Math Error' }
    const s = reducer(errored, { type: 'INPUT', text: '8' })
    expect(s).toEqual({ expression: '8', result: null, errorLabel: null })
  })
})

describe('useCalculator — backend integration', () => {
  beforeEach(() => {
    vi.mocked(api.calculate).mockReset()
  })

  it('evaluates the expression and records history', async () => {
    vi.mocked(api.calculate).mockResolvedValue({ expression: '2+3', result: 5 })
    const notify = vi.fn()
    const { result } = renderHook(() => useCalculator({ notify }))

    act(() => {
      result.current.input('2')
      result.current.input('+')
      result.current.input('3')
    })
    await act(async () => {
      await result.current.equals()
    })

    expect(api.calculate).toHaveBeenCalledWith({ expression: '2+3' })
    expect(result.current.display).toBe('5')
    expect(result.current.previewText).toBe('2+3')
    expect(result.current.history).toHaveLength(1)
    expect(result.current.history[0].expression).toBe('2+3')
    expect(notify).not.toHaveBeenCalled()
  })

  it('surfaces a math error on the readout and via notify, then recovers', async () => {
    vi.mocked(api.calculate).mockRejectedValue(
      new api.CalculatorApiError('division by zero is undefined', 'math', 'division_by_zero', 422),
    )
    const notify = vi.fn()
    const { result } = renderHook(() => useCalculator({ notify }))

    act(() => {
      result.current.input('1')
      result.current.input('/')
      result.current.input('0')
    })
    await act(async () => {
      await result.current.equals()
    })

    expect(notify).toHaveBeenCalledWith('division by zero is undefined', 'error')
    expect(result.current.display).toBe('Math Error')
    expect(result.current.isError).toBe(true)

    // Typing clears the error and starts fresh.
    act(() => result.current.input('9'))
    expect(result.current.display).toBe('9')
    expect(result.current.isError).toBe(false)
  })

  it('gates an empty expression client-side without calling the API', async () => {
    const notify = vi.fn()
    const { result } = renderHook(() => useCalculator({ notify }))

    await act(async () => {
      await result.current.equals()
    })

    expect(api.calculate).not.toHaveBeenCalled()
    expect(notify).toHaveBeenCalled()
  })
})
