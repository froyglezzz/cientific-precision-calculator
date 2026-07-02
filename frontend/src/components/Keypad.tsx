import { CalcButton } from './CalcButton'

/**
 * The button grid. Deliberately "dumb": every key just calls a callback, so all
 * calculator logic stays in the hook and this component is trivial to test.
 *
 * Because the calculator now builds a string expression, most keys funnel
 * through a single `onInput(token)` — a digit, an operator, a parenthesis, or a
 * function's opening "name(". Only clear/backspace/equals get their own props.
 *
 * A 5×5 grid keeps every circle identical in size (no wide/pill keys to distort)
 * and puts the arithmetic operators ÷ × − + down the rightmost column with the
 * green "=" beneath them, the way the iOS layout reads:
 *
 *   (    )    ln   log   ÷
 *   7    8    9    xʸ    ×
 *   4    5    6    √     −
 *   1    2    3    %     +
 *   0    .    AC   ⌫    =
 */

interface KeypadProps {
  /** Append a token (digit, operator, "(", "ln(", "%", ...) to the expression. */
  onInput: (text: string) => void
  onEquals: () => void
  onClear: () => void
  onBackspace: () => void
  disabled: boolean
}

export function Keypad({ onInput, onEquals, onClear, onBackspace, disabled }: KeypadProps) {
  return (
    <div className="grid grid-cols-5 gap-2 sm:gap-3">
      {/* Row 1 — grouping, logs, divide */}
      <CalcButton variant="scientific" onClick={() => onInput('(')} disabled={disabled} aria-label="Open parenthesis">
        (
      </CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput(')')} disabled={disabled} aria-label="Close parenthesis">
        )
      </CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput('ln(')} disabled={disabled} aria-label="Natural logarithm">
        ln
      </CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput('log(')} disabled={disabled} aria-label="Base-10 logarithm">
        log
      </CalcButton>
      <CalcButton variant="operator" onClick={() => onInput('/')} disabled={disabled} aria-label="Divide">
        ÷
      </CalcButton>

      {/* Row 2 */}
      <CalcButton onClick={() => onInput('7')} disabled={disabled}>7</CalcButton>
      <CalcButton onClick={() => onInput('8')} disabled={disabled}>8</CalcButton>
      <CalcButton onClick={() => onInput('9')} disabled={disabled}>9</CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput('^')} disabled={disabled} aria-label="Exponent">
        xʸ
      </CalcButton>
      <CalcButton variant="operator" onClick={() => onInput('*')} disabled={disabled} aria-label="Multiply">
        ×
      </CalcButton>

      {/* Row 3 */}
      <CalcButton onClick={() => onInput('4')} disabled={disabled}>4</CalcButton>
      <CalcButton onClick={() => onInput('5')} disabled={disabled}>5</CalcButton>
      <CalcButton onClick={() => onInput('6')} disabled={disabled}>6</CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput('√(')} disabled={disabled} aria-label="Square root">
        √
      </CalcButton>
      <CalcButton variant="operator" onClick={() => onInput('-')} disabled={disabled} aria-label="Subtract">
        −
      </CalcButton>

      {/* Row 4 */}
      <CalcButton onClick={() => onInput('1')} disabled={disabled}>1</CalcButton>
      <CalcButton onClick={() => onInput('2')} disabled={disabled}>2</CalcButton>
      <CalcButton onClick={() => onInput('3')} disabled={disabled}>3</CalcButton>
      <CalcButton variant="scientific" onClick={() => onInput('%')} disabled={disabled} aria-label="Percent">
        %
      </CalcButton>
      <CalcButton variant="operator" onClick={() => onInput('+')} disabled={disabled} aria-label="Add">
        +
      </CalcButton>

      {/* Row 5 — zero, decimal, clear, delete, equals */}
      <CalcButton onClick={() => onInput('0')} disabled={disabled}>0</CalcButton>
      <CalcButton onClick={() => onInput('.')} disabled={disabled} aria-label="Decimal point">.</CalcButton>
      <CalcButton variant="clear" onClick={onClear} disabled={disabled} aria-label="All clear">
        AC
      </CalcButton>
      <CalcButton variant="scientific" onClick={onBackspace} disabled={disabled} aria-label="Backspace">
        ⌫
      </CalcButton>
      <CalcButton variant="equals" onClick={onEquals} disabled={disabled} aria-label="Equals">
        =
      </CalcButton>
    </div>
  )
}
