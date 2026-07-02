import type { ButtonHTMLAttributes, ReactNode } from 'react'

/**
 * A single presentational keypad button. Purely visual: it forwards all native
 * button props (onClick, disabled, aria-label, ...) and only adds a `variant`
 * for colour.
 *
 * `aspect-square` keeps width == height so `rounded-full` renders a true circle
 * rather than an oval — the grid gives every cell an equal width, and the square
 * aspect turns that into a matching height.
 */

export type ButtonVariant = 'digit' | 'operator' | 'scientific' | 'clear' | 'equals'

// iOS-style palette (exact hex per the design spec) with slightly lighter
// hover/active shades so presses read clearly against the black background.
const VARIANT_CLASSES: Record<ButtonVariant, string> = {
  // Numbers & decimal — dark charcoal, crisp white text.
  digit: 'bg-[#333333] text-white hover:bg-[#3f3f3f] active:bg-[#4b4b4b]',
  // Basic arithmetic (÷ × − +) — vibrant orange, white text.
  operator: 'bg-[#FF9500] text-white hover:bg-[#ffa629] active:bg-[#ffb84d]',
  // Advanced operators (parentheses, ln, log, ^, √, %, ⌫) — slate grey, white.
  scientific: 'bg-[#424242] text-white hover:bg-[#4e4e4e] active:bg-[#5a5a5a]',
  // Clear (AC) — light grey, dark text.
  clear: 'bg-[#A5A5A5] text-black hover:bg-[#b5b5b5] active:bg-[#c4c4c4]',
  // Equals — the distinctive green "execute" accent.
  equals: 'bg-emerald-500 text-white hover:bg-emerald-400 active:bg-emerald-300',
}

interface CalcButtonProps extends ButtonHTMLAttributes<HTMLButtonElement> {
  variant?: ButtonVariant
  children: ReactNode
}

export function CalcButton({
  variant = 'digit',
  className = '',
  children,
  ...rest
}: CalcButtonProps) {
  return (
    <button
      type="button"
      className={[
        'flex aspect-square w-full select-none items-center justify-center rounded-full font-medium',
        'text-lg shadow-sm transition-colors duration-75 sm:text-xl',
        'focus:outline-none focus-visible:ring-2 focus-visible:ring-white/70 focus-visible:ring-offset-2 focus-visible:ring-offset-black',
        'disabled:cursor-not-allowed disabled:opacity-40',
        VARIANT_CLASSES[variant],
        className,
      ].join(' ')}
      {...rest}
    >
      {children}
    </button>
  )
}
