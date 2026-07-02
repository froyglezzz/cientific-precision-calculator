import type { HistoryEntry } from '../hooks/useCalculator'
import { formatNumber } from '../utils/format'

/**
 * The running log of past calculations. Each entry is a button: clicking it
 * recalls that result into the display so it can be reused as the next operand.
 */

interface HistoryProps {
  entries: HistoryEntry[]
  onClear: () => void
  onRecall: (entry: HistoryEntry) => void
}

export function History({ entries, onClear, onRecall }: HistoryProps) {
  return (
    <section
      aria-label="Calculation history"
      className="flex max-h-[28rem] min-h-[16rem] flex-col rounded-2xl bg-[#101010] p-4 ring-1 ring-white/10 md:max-h-none"
    >
      <header className="mb-3 flex items-center justify-between">
        <h2 className="text-sm font-semibold uppercase tracking-wider text-neutral-400">
          History
        </h2>
        {entries.length > 0 && (
          <button
            type="button"
            onClick={onClear}
            className="rounded-md px-2 py-1 text-xs text-neutral-400 transition hover:bg-white/10 hover:text-neutral-100"
          >
            Clear
          </button>
        )}
      </header>

      {entries.length === 0 ? (
        <p className="flex flex-1 items-center justify-center px-4 text-center text-sm text-neutral-500">
          No calculations yet. Your results will appear here.
        </p>
      ) : (
        <ul className="flex flex-1 flex-col gap-1 overflow-y-auto pr-1">
          {entries.map((entry) => (
            <li key={entry.id}>
              <button
                type="button"
                onClick={() => onRecall(entry)}
                title="Reuse this result"
                className="w-full rounded-lg px-3 py-2 text-right transition hover:bg-white/5"
              >
                <span className="block text-xs text-neutral-400">{entry.expression} =</span>
                <span className="block text-lg font-medium text-white tabular-nums">
                  {formatNumber(entry.result)}
                </span>
              </button>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}
