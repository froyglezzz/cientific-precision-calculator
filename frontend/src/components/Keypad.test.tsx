import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'

import { Keypad } from './Keypad'

function setup(overrides: Partial<Parameters<typeof Keypad>[0]> = {}) {
  const handlers = {
    onInput: vi.fn(),
    onEquals: vi.fn(),
    onClear: vi.fn(),
    onBackspace: vi.fn(),
    disabled: false,
    ...overrides,
  }
  render(<Keypad {...handlers} />)
  return handlers
}

describe('Keypad', () => {
  it('sends the pressed digit to onInput', async () => {
    const user = userEvent.setup()
    const handlers = setup()
    await user.click(screen.getByRole('button', { name: '7' }))
    expect(handlers.onInput).toHaveBeenCalledWith('7')
  })

  it('sends an operator symbol to onInput', async () => {
    const user = userEvent.setup()
    const handlers = setup()
    await user.click(screen.getByRole('button', { name: 'Divide' }))
    expect(handlers.onInput).toHaveBeenCalledWith('/')
  })

  it('sends functions as their opening "name(" token', async () => {
    const user = userEvent.setup()
    const handlers = setup()
    await user.click(screen.getByRole('button', { name: 'Natural logarithm' }))
    expect(handlers.onInput).toHaveBeenCalledWith('ln(')
    await user.click(screen.getByRole('button', { name: 'Base-10 logarithm' }))
    expect(handlers.onInput).toHaveBeenCalledWith('log(')
    await user.click(screen.getByRole('button', { name: 'Square root' }))
    expect(handlers.onInput).toHaveBeenCalledWith('√(')
  })

  it('routes clear, backspace and equals to their own handlers', async () => {
    const user = userEvent.setup()
    const handlers = setup()
    await user.click(screen.getByRole('button', { name: 'All clear' }))
    expect(handlers.onClear).toHaveBeenCalledOnce()
    await user.click(screen.getByRole('button', { name: 'Backspace' }))
    expect(handlers.onBackspace).toHaveBeenCalledOnce()
    await user.click(screen.getByRole('button', { name: 'Equals' }))
    expect(handlers.onEquals).toHaveBeenCalledOnce()
  })

  it('disables every button while a calculation is in flight', () => {
    setup({ disabled: true })
    for (const button of screen.getAllByRole('button')) {
      expect(button).toBeDisabled()
    }
  })
})
