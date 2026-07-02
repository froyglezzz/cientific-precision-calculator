import { createContext, useContext } from 'react'

/**
 * Toast context + consumer hook.
 *
 * Kept separate from the provider component (see components/Toast.tsx) so that
 * this module exports only plain values/types — no React component — which
 * keeps Fast Refresh happy and lets any module import the hook without pulling
 * in the provider's rendering code.
 */

export type ToastVariant = 'error' | 'success' | 'info' | 'warning'

export interface Toast {
  id: number
  variant: ToastVariant
  message: string
}

export interface ToastApi {
  /** Show a transient notification. */
  notify: (message: string, variant?: ToastVariant) => void
  /** Dismiss a specific toast early. */
  dismiss: (id: number) => void
}

export const ToastContext = createContext<ToastApi | null>(null)

export function useToast(): ToastApi {
  const ctx = useContext(ToastContext)
  if (!ctx) {
    throw new Error('useToast must be used within a <ToastProvider>')
  }
  return ctx
}
