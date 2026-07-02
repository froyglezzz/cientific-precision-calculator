// Package calculator is the pure computation core of the service: it turns a
// human-typed arithmetic expression (e.g. "3*(58/5)/(5.5-6)") into a single
// float64 result, or a typed error describing exactly what went wrong.
//
// It knows nothing about HTTP or JSON — that lives in package api. Keeping the
// maths isolated means the parser/evaluator is trivially unit-testable and
// could be reused from a CLI or a different transport without change.
//
// The evaluation pipeline is deliberately boring and predictable:
//
//	tokenize  ->  shunting-yard (produce RPN)  ->  evaluate the RPN
//
// I hand-wrote the shunting-yard instead of pulling in something like
// `govaluate` for three reasons: it keeps the module dependency-free (matching
// the rest of the backend), it lets me enforce the exact PEMDAS precedence and
// the exact domain checks the brief asks for (÷0, ln(x<=0), √ of a negative,
// 0^0), and it's the part of this exercise most worth actually demonstrating.
package calculator

import (
	"errors"
	"math"
)

// Typed sentinel errors. The HTTP layer matches on these with errors.Is to pick
// a status code, so it never has to string-match on error text.
//
// They fall into two buckets by intent:
//   - "syntax" errors  -> 400: the request was malformed and couldn't be parsed;
//   - "maths"  errors  -> 422: it parsed fine, but the maths is undefined.
var (
	// --- 400: the expression could not be parsed ---

	// ErrEmptyExpression means there was nothing to evaluate (empty or
	// whitespace-only input).
	ErrEmptyExpression = errors.New("expression is empty")
	// ErrInvalidExpression covers every "you typed something that isn't a valid
	// expression" case: unbalanced parentheses, a dangling operator, an unknown
	// function, two numbers with no operator between them, and so on. The
	// evaluator wraps it with a short detail via fmt.Errorf so the message is
	// still helpful while errors.Is keeps working.
	ErrInvalidExpression = errors.New("expression is not valid")

	// --- 422: the maths is undefined ---

	// ErrDivisionByZero: x / 0 has no value.
	ErrDivisionByZero = errors.New("division by zero is undefined")
	// ErrNegativeSquareRoot: the real square root of a negative number doesn't
	// exist (we don't do complex numbers here).
	ErrNegativeSquareRoot = errors.New("cannot take the square root of a negative number")
	// ErrLogDomain: ln/log are only defined for a strictly positive argument.
	// (Message is the exact product copy the UI surfaces.)
	ErrLogDomain = errors.New("Domain Error: Logarithm is undefined for x <= 0")
	// ErrIndeterminateForm: 0^0. Go's math.Pow returns 1 by convention, but for
	// a calculator that's a misleading answer, so we intercept and reject it.
	ErrIndeterminateForm = errors.New("Math Error: 0^0 is indeterminate")
	// ErrOverflow: the true result is finite in principle but exceeds float64's
	// range, so the operation produced ±Inf.
	ErrOverflow = errors.New("result magnitude overflows the range of a 64-bit float")
	// ErrIndeterminate: the operation produced NaN — e.g. a negative base raised
	// to a fractional power — a value with no meaningful number to return.
	ErrIndeterminate = errors.New("operation produced an indeterminate result")
)

// classify funnels every raw arithmetic result through a single choke-point and
// converts the two pathological IEEE-754 states into typed errors. Because both
// operands are always finite (numbers come from the parser, never from the
// wire), a non-finite *result* can only mean the operation itself overflowed or
// went indeterminate — so this is where we catch a stray Inf/NaN before it can
// escape to the caller and, ultimately, the frontend.
func classify(v float64) (float64, error) {
	switch {
	case math.IsInf(v, 0):
		return 0, ErrOverflow
	case math.IsNaN(v):
		return 0, ErrIndeterminate
	default:
		return v, nil
	}
}
