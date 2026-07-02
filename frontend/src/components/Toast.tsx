import { useCallback, useMemo, useRef, useState, type ReactNode } from 'react'

import {
  ToastContext,
  type Toast,
  type ToastApi,
  type ToastVariant,
} from '../hooks/useToast'

/**
 * ToastProvider owns the toast queue and renders the viewport. Notifications
 * auto-dismiss after a few seconds but can also be closed manually. The
 * `notify`/`dismiss` API is exposed via context and consumed with useToast().
 */

const AUTO_DISMISS_MS = 5000

const VARIANT_STYLES: Record<ToastVariant, string> = {
  error: 'border-red-500/40 bg-red-950/90 text-red-100',
  success: 'border-emerald-500/40 bg-emerald-950/90 text-emerald-100',
  info: 'border-sky-500/40 bg-sky-950/90 text-sky-100',
  warning: 'border-amber-500/40 bg-amber-950/90 text-amber-100',
}

const VARIANT_ICON: Record<ToastVariant, string> = {
  error: '⚠',
  success: '✓',
  info: 'ℹ',
  warning: '!',
}

export function ToastProvider({ children }: { children: ReactNode }) {
  const [toasts, setToasts] = useState<Toast[]>([])
  const nextId = useRef(0)

  const dismiss = useCallback((id: number) => {
    setToasts((prev) => prev.filter((t) => t.id !== id))
  }, [])

  const notify = useCallback(
    (message: string, variant: ToastVariant = 'info') => {
      const id = nextId.current++
      setToasts((prev) => [...prev, { id, message, variant }])
      window.setTimeout(() => dismiss(id), AUTO_DISMISS_MS)
    },
    [dismiss],
  )

  // Memoise the context value so consumers don't re-render on every provider
  // render (only when notify/dismiss identities change, i.e. never after mount).
  const api = useMemo<ToastApi>(() => ({ notify, dismiss }), [notify, dismiss])

  return (
    <ToastContext.Provider value={api}>
      {children}
      <ToastViewport toasts={toasts} onDismiss={dismiss} />
    </ToastContext.Provider>
  )
}

function ToastViewport({
  toasts,
  onDismiss,
}: {
  toasts: Toast[]
  onDismiss: (id: number) => void
}) {
  return (
    <div
      className="pointer-events-none fixed inset-x-0 top-0 z-50 flex flex-col items-center gap-2 p-4 sm:items-end"
      aria-live="polite"
      aria-atomic="false"
    >
      {toasts.map((toast) => (
        <div
          key={toast.id}
          role="alert"
          className={`pointer-events-auto flex w-full max-w-sm items-start gap-3 rounded-xl border px-4 py-3 shadow-lg backdrop-blur ${VARIANT_STYLES[toast.variant]}`}
        >
          <span aria-hidden="true" className="mt-0.5 text-lg leading-none">
            {VARIANT_ICON[toast.variant]}
          </span>
          <p className="flex-1 text-sm leading-snug">{toast.message}</p>
          <button
            type="button"
            onClick={() => onDismiss(toast.id)}
            aria-label="Dismiss notification"
            className="shrink-0 rounded-md px-1 text-lg leading-none opacity-70 transition hover:opacity-100"
          >
            ×
          </button>
        </div>
      ))}
    </div>
  )
}
