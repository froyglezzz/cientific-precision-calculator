import { useCallback, useReducer, useRef, useState } from 'react'

import { calculate, CalculatorApiError } from '../api/calculatorApi'
import { formatNumber } from '../utils/format'
import { validateExpression } from '../utils/validation'
import type { ToastVariant } from './useToast'

/**
 * useCalculator — the single owner of calculator state and the orchestrator of
 * backend calls.
 *
 * The model shifted from an operand/operator state machine to a plain
 * *expression string* the user builds up (e.g. "3*(58/5)"). That's a much better
 * fit now that the backend evaluates whole expressions: the UI's only job is to
 * assemble a string and hand it over, so there's nothing here that "does maths".
 *
 * Structure:
 *   - a useReducer holds the synchronous editing state (append a token, delete,
 *     clear). Pure and trivially testable.
 *   - equals() is the one async action: it validates cheaply, calls the API, and
 *     dispatches the result (or an error) back into the reducer.
 */

export interface HistoryEntry {
  id: number
  /** The exact expression that was evaluated, e.g. "3*(58/5)". */
  expression: string
  result: number
}

interface CalcState {
  /** The expression the user is building. Single source of truth for the API. */
  expression: string
  /** After a successful "=", the formatted result shown large on the readout,
   *  with `expression` (what we evaluated) shown small above it. null while
   *  the user is actively editing. */
  result: string | null
  /** Non-null puts the readout into an error state showing this short label;
   *  the precise reason is delivered separately as a toast. */
  errorLabel: string | null
}

type Action =
  | { type: 'INPUT'; text: string }
  | { type: 'BACKSPACE' }
  | { type: 'CLEAR' }
  | { type: 'RESULT'; expression: string; result: string }
  | { type: 'ERROR'; label: string }
  | { type: 'RECALL'; value: string }

/** Keep the expression from growing without bound (paranoia against a stuck key). */
const MAX_EXPRESSION_LENGTH = 120
/** Keep the history bounded so the log can't grow forever. */
const MAX_HISTORY = 50

// Tokens that, when pressed right after a result, should *continue* from that
// result ("7" then "+" -> "7+...") rather than start a fresh expression. These
// are exactly the operators that take a left-hand operand; a digit, "(", or a
// function instead begins a brand-new calculation.
const CONTINUES_FROM_RESULT = new Set(['+', '-', '*', '/', '^', '%'])

const initialState: CalcState = { expression: '', result: null, errorLabel: null }

/** Pure, synchronous transitions for building the expression. */
export function reducer(state: CalcState, action: Action): CalcState {
  switch (action.type) {
    case 'INPUT': {
      const { text } = action

      // Any input after an error wipes the error and starts clean.
      if (state.errorLabel !== null) {
        return { expression: text, result: null, errorLabel: null }
      }

      // Just showed a result: either keep operating on it (operator pressed) or
      // begin a new expression (digit/paren/function pressed).
      if (state.result !== null) {
        const next = CONTINUES_FROM_RESULT.has(text) ? state.result + text : text
        return { expression: next, result: null, errorLabel: null }
      }

      if (state.expression.length >= MAX_EXPRESSION_LENGTH) return state
      return { ...state, expression: state.expression + text }
    }

    case 'BACKSPACE': {
      if (state.errorLabel !== null) return initialState
      // Deleting after a result drops you into editing that result's digits.
      const base = state.result ?? state.expression
      return { expression: base.slice(0, -1), result: null, errorLabel: null }
    }

    case 'CLEAR':
      return initialState

    case 'RESULT':
      return { expression: action.expression, result: action.result, errorLabel: null }

    case 'ERROR':
      // Keep `expression` so the failed input stays visible above the label.
      return { ...state, result: null, errorLabel: action.label }

    case 'RECALL':
      // Pull a past result back onto the readout as editable input.
      return { expression: action.value, result: null, errorLabel: null }

    default:
      return state
  }
}

/**
 * Short label shown ON the readout when the backend rejects a calculation. The
 * precise, human reason (e.g. "Domain Error: Logarithm is undefined for x <= 0")
 * is delivered separately via a toast, so this only needs to categorise.
 */
function screenLabelForError(err: CalculatorApiError): string {
  switch (err.code) {
    case 'division_by_zero':
    case 'overflow':
      return 'Math Error'
    case 'log_domain':
    case 'negative_square_root':
      return 'Domain Error'
    case 'indeterminate_form':
    case 'indeterminate':
      return 'Indeterminate'
    case 'invalid_expression':
    case 'empty_expression':
    case 'missing_expression':
    case 'invalid_json':
      return 'Syntax Error'
    default:
      return 'Error'
  }
}

export interface UseCalculatorOptions {
  /** Injected notifier for surfacing errors to the user (decoupled from toasts). */
  notify?: (message: string, variant?: ToastVariant) => void
}

export interface UseCalculator {
  /** Large readout text: the result, the expression being typed, or an error. */
  display: string
  /** Small line above the readout: the evaluated expression once a result shows. */
  previewText: string
  history: HistoryEntry[]
  isBusy: boolean
  isError: boolean
  /** Append a token (digit, operator, "(", "ln(", "%", ...) to the expression. */
  input: (text: string) => void
  backspace: () => void
  clearAll: () => void
  equals: () => void
  clearHistory: () => void
  recallHistory: (entry: HistoryEntry) => void
}

export function useCalculator(options: UseCalculatorOptions = {}): UseCalculator {
  const { notify } = options
  const [state, dispatch] = useReducer(reducer, initialState)
  const [history, setHistory] = useState<HistoryEntry[]>([])
  const [isBusy, setIsBusy] = useState(false)

  // busyRef mirrors isBusy but updates synchronously, so it can guard against
  // overlapping submits (a double-tapped "=") before React re-renders.
  const busyRef = useRef(false)
  const historyId = useRef(0)

  const notifyError = useCallback(
    (message: string) => notify?.(message, 'error'),
    [notify],
  )

  const equals = useCallback(async () => {
    if (busyRef.current) return

    const expression = state.expression
    // Cheap client-side gate: skip the round-trip for empty / obviously-broken
    // input. The backend still re-validates everything.
    const check = validateExpression(expression)
    if (!check.ok) {
      notifyError(check.error)
      return
    }

    if (typeof navigator !== 'undefined' && !navigator.onLine) {
      notifyError('You appear to be offline. Reconnect and try again.')
      return
    }

    busyRef.current = true
    setIsBusy(true)
    try {
      const res = await calculate({ expression })
      const entry: HistoryEntry = {
        id: historyId.current++,
        expression: res.expression,
        result: res.result,
      }
      setHistory((prev) => [entry, ...prev].slice(0, MAX_HISTORY))
      dispatch({ type: 'RESULT', expression: res.expression, result: formatNumber(res.result) })
    } catch (err) {
      if (err instanceof CalculatorApiError) {
        notifyError(err.message)
        // Syntax (400) and maths (422) errors are shown on the readout itself;
        // transient network/timeout errors only toast and leave the input alone.
        if (err.kind === 'math' || err.kind === 'validation') {
          dispatch({ type: 'ERROR', label: screenLabelForError(err) })
        }
      } else {
        notifyError('Something went wrong. Please try again.')
      }
    } finally {
      busyRef.current = false
      setIsBusy(false)
    }
  }, [state.expression, notifyError])

  const input = useCallback((text: string) => dispatch({ type: 'INPUT', text }), [])
  const backspace = useCallback(() => dispatch({ type: 'BACKSPACE' }), [])
  const clearAll = useCallback(() => dispatch({ type: 'CLEAR' }), [])
  const clearHistory = useCallback(() => setHistory([]), [])
  const recallHistory = useCallback(
    (entry: HistoryEntry) => dispatch({ type: 'RECALL', value: formatNumber(entry.result) }),
    [],
  )

  // Readout composition. While editing we show the expression (or "0" when
  // empty); after "=" the result takes the big line and the expression moves to
  // the small preview above it; an error swaps the big line for a short label.
  const display = state.errorLabel ?? state.result ?? (state.expression === '' ? '0' : state.expression)
  const previewText =
    state.result !== null || state.errorLabel !== null ? state.expression : ''

  return {
    display,
    previewText,
    history,
    isBusy,
    isError: state.errorLabel !== null,
    input,
    backspace,
    clearAll,
    equals,
    clearHistory,
    recallHistory,
  }
}
