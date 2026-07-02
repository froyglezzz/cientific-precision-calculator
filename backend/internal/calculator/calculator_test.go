package calculator

import (
	"errors"
	"math"
	"testing"
)

// relTol is the relative tolerance for comparing irrational / rounded results
// (e.g. ln(e)). Exact integer results compare fine against it too, since their
// error is zero.
const relTol = 1e-12

func approxEqual(got, want float64) bool {
	if got == want {
		return true
	}
	diff := math.Abs(got - want)
	if want == 0 {
		return diff < relTol
	}
	return diff / math.Abs(want) < relTol
}

func TestEvaluate_Success(t *testing.T) {
	tests := []struct {
		name string
		expr string
		want float64
	}{
		// --- basic arithmetic ---
		{"addition", "2+3", 5},
		{"subtraction", "10-4", 6},
		{"multiplication", "6*7", 42},
		{"division", "20/4", 5},
		{"decimals", "3.5+1.5", 5},
		{"leading dot decimals", ".5+.25", 0.75},

		// --- precedence & associativity (PEMDAS) ---
		{"mul before add", "3+4*2", 11},
		{"parens override precedence", "(3+4)*2", 14},
		{"exponent right associative", "2^3^2", 512}, // 2^(3^2), not (2^3)^2
		{"exponent before mul", "3*2^3", 24},
		{"nested parens", "((2+3))*2", 10},
		{"the brief's sample expression", "3*(58/5)/(5.5-6)", -69.6},

		// --- unary minus ---
		{"leading negative", "-5+3", -2},
		{"negative operand", "2*-3", -6},
		{"negated parenthesis", "-(2+3)", -5},
		{"exponent binds tighter than unary minus", "-3^2", -9},

		// --- postfix percent ---
		{"percent of a literal", "50%", 0.5},
		{"percent inside a product", "200*10%", 20},

		// --- functions ---
		{"square root", "sqrt(144)", 12},
		{"square root glyph", "√(16)", 4},
		{"natural log of one", "ln(1)", 0},
		{"natural log of e", "ln(2.718281828459045)", 1},
		{"log base 10", "log(1000)", 3},
		{"function inside expression", "2+sqrt(9)*2", 8},

		// --- honest floating point (server never rounds) ---
		{"exact ieee-754 sum", "0.1+0.2", 0.1 + 0.2},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := Evaluate(tt.expr)
			if err != nil {
				t.Fatalf("Evaluate(%q) unexpected error: %v", tt.expr, err)
			}
			if !approxEqual(got, tt.want) {
				t.Errorf("Evaluate(%q) = %v, want %v", tt.expr, got, tt.want)
			}
		})
	}
}

// Math errors: well-formed expressions whose maths is undefined. These are the
// cases the brief asks to intercept and surface as 422s upstream.
func TestEvaluate_MathErrors(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr error
	}{
		{"division by zero", "1/0", ErrDivisionByZero},
		{"division by a zero subexpression", "10/(5-5)", ErrDivisionByZero},
		{"square root of negative", "sqrt(-9)", ErrNegativeSquareRoot},
		{"square root glyph of negative", "√(-1)", ErrNegativeSquareRoot},
		{"ln of zero", "ln(0)", ErrLogDomain},
		{"ln of negative", "ln(-2)", ErrLogDomain},
		{"log of zero", "log(0)", ErrLogDomain},
		{"log of negative", "log(-5)", ErrLogDomain},
		{"zero to the zero", "0^0", ErrIndeterminateForm},
		{"overflow", "10^400", ErrOverflow},
		{"negative base fractional exponent", "(-8)^0.5", ErrIndeterminate},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Evaluate(tt.expr)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Evaluate(%q) error = %v, want (errors.Is) %v", tt.expr, err, tt.wantErr)
			}
		})
	}
}

// Syntax errors: malformed input that never becomes a valid expression. These
// map to 400s upstream.
func TestEvaluate_SyntaxErrors(t *testing.T) {
	tests := []struct {
		name    string
		expr    string
		wantErr error
	}{
		{"empty", "", ErrEmptyExpression},
		{"whitespace only", "   ", ErrEmptyExpression},
		{"trailing operator", "3+", ErrInvalidExpression},
		{"leading binary operator", "*3", ErrInvalidExpression},
		{"lone unary minus", "-", ErrInvalidExpression},         // neg with no operand
		{"percent with no operand", "%5", ErrInvalidExpression}, // postfix % applied to nothing
		{"empty function argument", "sqrt()", ErrInvalidExpression},
		{"dangling exponent", "2^", ErrInvalidExpression},
		{"unbalanced open paren", "(1+2", ErrInvalidExpression},
		{"unbalanced close paren", "1+2)", ErrInvalidExpression},
		{"two numbers no operator", "3 4", ErrInvalidExpression},
		{"function without parens", "ln 5", ErrInvalidExpression},
		{"unknown function", "sin(1)", ErrInvalidExpression}, // trig is intentionally unsupported
		{"malformed number", "1.2.3", ErrInvalidExpression},
		{"stray character", "3 & 4", ErrInvalidExpression},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Evaluate(tt.expr)
			if !errors.Is(err, tt.wantErr) {
				t.Errorf("Evaluate(%q) error = %v, want (errors.Is) %v", tt.expr, err, tt.wantErr)
			}
		})
	}
}

// Defensive branches that a well-formed parse can never reach, exercised
// directly (white-box) so the guards can't silently rot. In practice the
// tokenizer/shunting-yard guarantee these functions only ever see valid input,
// but the fallbacks matter if the pipeline is ever refactored.
func TestDefensiveGuards(t *testing.T) {
	if precedence("&") != 0 {
		t.Errorf("precedence of an unknown operator should be 0")
	}
	if _, err := applyOperator("&", 1, 2); !errors.Is(err, ErrInvalidExpression) {
		t.Errorf("applyOperator with an unknown op should return ErrInvalidExpression, got %v", err)
	}
	if _, err := applyFunction("cot", 1); !errors.Is(err, ErrInvalidExpression) {
		t.Errorf("applyFunction with an unknown name should return ErrInvalidExpression, got %v", err)
	}
	// A stray '(' should never appear in RPN; if it somehow does, evalRPN must
	// fail closed rather than misbehave.
	if _, err := evalRPN([]token{{kind: tokLeftParen}}); !errors.Is(err, ErrInvalidExpression) {
		t.Errorf("evalRPN on a stray paren token should return ErrInvalidExpression, got %v", err)
	}
}

// Underflow is documented, non-error behaviour: a result too small for float64
// rounds to 0 per IEEE-754 rather than failing an otherwise-valid calculation.
// 1 / 1e200 / 1e200 == 1e-400, which underflows to 0.
func TestEvaluate_UnderflowRoundsToZero(t *testing.T) {
	got, err := Evaluate("1/10^200/10^200")
	if err != nil {
		t.Fatalf("underflow must not error, got %v", err)
	}
	if got != 0 {
		t.Errorf("expected underflow to round to 0, got %v", got)
	}
}
