interface DisplayProps {
  /** The main readout string (already formatted for humans). */
  value: string
  /** Pending operation preview, e.g. "12 +". Empty when idle. */
  previewText: string
  /** Whether a calculation is in flight (shows a spinner). */
  isBusy: boolean
  /** Whether the readout is an error label (styled differently, not tabular). */
  isError?: boolean
}

/**
 * The calculator readout: a small right-aligned preview line for the pending
 * operation, a large main value, and a spinner while the backend computes.
 * Announced to assistive tech via aria-live so screen-reader users hear updates.
 * When `isError` is set, the value is a message (e.g. "Indeterminate Form"),
 * so it is rendered in a warning colour and at a smaller size so it fits.
 */
export function Display({ value, previewText, isBusy, isError = false }: DisplayProps) {
  return (
    <div className="relative rounded-2xl bg-black px-5 py-6">
      <div
        className="flex h-6 items-center justify-end text-sm text-neutral-500"
        aria-hidden={previewText === ''}
      >
        {previewText}
      </div>

      <output
        className={[
          // Seamless, text-only readout: the scrollbar chrome is hidden
          // (scrollbar-none) so there is no gray scroll/adjustment handle beside
          // the number, while overflow-x stays scrollable so an unusually long
          // value is never clipped (formatNumber already bounds most values to
          // 12 significant digits / exponential notation).
          'mt-1 block overflow-x-auto scrollbar-none text-right font-semibold tracking-tight',
          isError
            ? 'text-3xl text-amber-400'
            : 'text-5xl text-white tabular-nums',
        ].join(' ')}
        role={isError ? 'alert' : undefined}
        aria-live="polite"
        aria-label={isError ? `Error: ${value}` : `Current value ${value}`}
      >
        {value}
      </output>

      {isBusy && (
        <div className="absolute left-5 top-6" aria-hidden="true">
          <span className="inline-block h-4 w-4 animate-spin rounded-full border-2 border-neutral-700 border-t-white" />
        </div>
      )}
    </div>
  )
}
