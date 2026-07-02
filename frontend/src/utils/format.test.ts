import { describe, expect, it } from 'vitest'

import { formatNumber } from './format'

describe('formatNumber', () => {
  it('cleans up floating-point representation noise for display', () => {
    // The backend sends the exact double 0.30000000000000004; we show 0.3.
    expect(formatNumber(0.1 + 0.2)).toBe('0.3')
  })

  it('normalises negative zero to 0', () => {
    expect(formatNumber(-0)).toBe('0')
  })

  it('formats plain integers without decimals', () => {
    expect(formatNumber(1024)).toBe('1024')
  })

  it('preserves meaningful decimals', () => {
    expect(formatNumber(0.125)).toBe('0.125')
  })

  it('handles negative results', () => {
    expect(formatNumber(-69.6)).toBe('-69.6')
  })

  it('switches to exponential notation for very large magnitudes', () => {
    expect(formatNumber(1e21)).toBe('1e+21')
  })
})
