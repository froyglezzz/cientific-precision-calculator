/**
 * Presentation-layer number formatting.
 *
 * The backend intentionally returns the exact IEEE-754 double (it will send
 * 0.30000000000000004 for 0.1 + 0.2 — the honest value). That's the right thing
 * to *transmit*, but not what a person wants to *read*. This module cleans up
 * representation noise for DISPLAY ONLY; the formatted string is never fed back
 * into another calculation, so no precision is silently lost across operations.
 */

// Doubles carry ~15-17 significant decimal digits. Rounding the display to 12
// collapses the tail of representation noise while preserving every digit a
// user could reasonably have typed.
const MAX_SIGNIFICANT_DIGITS = 12

/**
 * Format a numeric value for the readout. Collapses float noise, trims trailing
 * zeros, normalises -0 to 0, and switches to exponential notation for
 * magnitudes that would otherwise render as an unreadable wall of digits.
 */
export function formatNumber(value: number): string {
  if (Number.isNaN(value)) return 'Error'
  if (!Number.isFinite(value)) return value > 0 ? '∞' : '−∞'
  if (value === 0) return '0' // also normalises -0

  const abs = Math.abs(value)
  if (abs < 1e-9 || abs >= 1e15) {
    return trimExponential(value.toExponential(6))
  }

  // toPrecision collapses the float tail ("0.1+0.2" -> "0.300000000000"),
  // then Number() drops the now-meaningless trailing zeros.
  return Number(value.toPrecision(MAX_SIGNIFICANT_DIGITS)).toString()
}

/** Strip trailing zeros from the mantissa of an exponential string. */
function trimExponential(s: string): string {
  const [mantissa, exponent] = s.split('e')
  const cleaned = mantissa.includes('.')
    ? mantissa.replace(/0+$/, '').replace(/\.$/, '')
    : mantissa
  return `${cleaned}e${exponent}`
}
