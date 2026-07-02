import { useEffect } from 'react'

import { useCalculator } from '../hooks/useCalculator'
import { useOnlineStatus } from '../hooks/useOnlineStatus'
import { useToast } from '../hooks/useToast'
import { Display } from './Display'
import { History } from './History'
import { Keypad } from './Keypad'

/**
 * The screen-level orchestrator. It wires the calculator hook to the toast
 * system, adds physical-keyboard support, shows an offline banner, and lays out
 * the display / keypad / history responsively (stacked on mobile, side-by-side
 * from the `md` breakpoint up). All the real work lives in useCalculator; this
 * component is composition + layout.
 */
export function Calculator() {
  const { notify } = useToast()
  const calc = useCalculator({ notify })
  const online = useOnlineStatus()

  // Mirror the physical keyboard onto the same handlers the on-screen keypad
  // uses, so the Keypad component can stay purely presentational. Only the
  // single-character tokens are mapped here; the ln/log/√ buttons are on-screen
  // (there's no sensible one-key shortcut for a multi-character function).
  useEffect(() => {
    function handleKeyDown(event: KeyboardEvent) {
      const { key } = event
      if (key >= '0' && key <= '9') calc.input(key)
      else if (key === '.') calc.input('.')
      else if (key === '+' || key === '-' || key === '*' || key === '^') calc.input(key)
      else if (key === '/') {
        event.preventDefault() // '/' triggers Firefox quick-find otherwise
        calc.input('/')
      } else if (key === '(' || key === ')' || key === '%') {
        calc.input(key)
      } else if (key === 'Enter' || key === '=') {
        event.preventDefault() // '=' shouldn't submit any surrounding form
        calc.equals()
      } else if (key === 'Backspace') calc.backspace()
      else if (key === 'Escape') calc.clearAll()
      else return
    }

    window.addEventListener('keydown', handleKeyDown)
    return () => window.removeEventListener('keydown', handleKeyDown)
  }, [calc])

  return (
    <div className="min-h-full bg-black px-4 py-8 text-slate-100">
      <main className="mx-auto flex w-full max-w-4xl flex-col gap-6">
        <header className="text-center">
          <h1 className="text-2xl font-bold tracking-tight text-white sm:text-3xl">Precision Calculator</h1>
        </header>

        {!online && (
          <div
            role="alert"
            className="rounded-xl border border-amber-500/40 bg-amber-950/60 px-4 py-2 text-center text-sm text-amber-200"
          >
            You are offline. Calculations are paused until your connection returns.
          </div>
        )}

        <div className="grid gap-6 md:grid-cols-[minmax(0,1fr)_minmax(0,20rem)]">
          <div className="flex flex-col gap-4 rounded-3xl bg-[#101010] p-4 shadow-2xl ring-1 ring-white/10 sm:p-6">
            <Display
              value={calc.display}
              previewText={calc.previewText}
              isBusy={calc.isBusy}
              isError={calc.isError}
            />
            <Keypad
              onInput={calc.input}
              onEquals={calc.equals}
              onClear={calc.clearAll}
              onBackspace={calc.backspace}
              disabled={calc.isBusy}
            />
          </div>

          <History
            entries={calc.history}
            onClear={calc.clearHistory}
            onRecall={calc.recallHistory}
          />
        </div>

        <footer className="text-center text-xs text-neutral-500">
          All computations are performed by the Go backend — the UI never does the maths itself.
        </footer>
      </main>
    </div>
  )
}
