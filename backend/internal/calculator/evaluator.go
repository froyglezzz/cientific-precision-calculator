package calculator

import (
	"fmt"
	"math"
	"strconv"
	"strings"
	"unicode"
)

// Evaluate parses and evaluates a full arithmetic expression string.
//
// Supported grammar (standard PEMDAS precedence):
//   - parentheses:            ( )
//   - binary operators:       +  -  *  /  ^     (^ is right-associative)
//   - unary minus:            -3,  2*-3,  (-5)^2
//   - postfix percent:        x%   ==   x / 100
//   - functions:              ln(x), log(x) [base 10], sqrt(x)   (√ == sqrt)
//
// On any failure it returns one of this package's sentinel errors so the HTTP
// layer can map it to the right status code.
//
// Note on trigonometry: sin/cos/tan are intentionally NOT supported — the
// tokenizer rejects them as unknown functions. That's a product decision for
// this build, not an oversight.
func Evaluate(expression string) (float64, error) {
	tokens, err := tokenize(expression)
	if err != nil {
		return 0, err
	}
	if len(tokens) == 0 {
		// Empty or whitespace-only input tokenizes to nothing.
		return 0, ErrEmptyExpression
	}

	rpn, err := toRPN(tokens)
	if err != nil {
		return 0, err
	}
	return evalRPN(rpn)
}

// tokenKind enumerates the lexical categories the tokenizer emits.
type tokenKind uint8

const (
	tokNumber tokenKind = iota
	tokOperator          // + - * / ^  and the synthetic unary "neg"
	tokFunction          // ln log sqrt
	tokLeftParen
	tokRightParen
	tokPercent // postfix %
)

// token is one lexical unit. `value` carries the parsed number for tokNumber;
// `text` carries the symbol for operators/functions. Bundling both onto one
// struct is a touch loose, but for a grammar this small it reads far better
// than a sealed-interface hierarchy would.
type token struct {
	kind  tokenKind
	value float64
	text  string
}

// tokenize scans the raw string into a flat token slice. It works on runes, not
// bytes, so the multi-byte '√' glyph the UI sends is handled like any other
// character.
func tokenize(expr string) ([]token, error) {
	runes := []rune(expr)
	tokens := make([]token, 0, len(runes))

	// Whether a '+'/'-' is unary (prefix) or binary depends entirely on what
	// came just before it: it's unary at the very start, or right after another
	// operator, an opening paren, or a function — anywhere a value is *expected*
	// rather than already *available*.
	unaryContext := func() bool {
		if len(tokens) == 0 {
			return true
		}
		switch tokens[len(tokens)-1].kind {
		case tokOperator, tokLeftParen, tokFunction:
			return true
		default:
			return false
		}
	}

	for i := 0; i < len(runes); {
		c := runes[i]
		switch {
		case unicode.IsSpace(c):
			i++

		case (c >= '0' && c <= '9') || c == '.':
			// Grab the maximal run of digits and dots, then let strconv decide if
			// it's actually a number — that way "1.2.3" and a lone "." are
			// rejected in one place instead of me re-implementing float parsing.
			start := i
			for i < len(runes) && ((runes[i] >= '0' && runes[i] <= '9') || runes[i] == '.') {
				i++
			}
			raw := string(runes[start:i])
			v, err := strconv.ParseFloat(raw, 64)
			if err != nil {
				return nil, fmt.Errorf("%w: %q is not a number", ErrInvalidExpression, raw)
			}
			tokens = append(tokens, token{kind: tokNumber, value: v})

		case c == '+' || c == '-':
			if unaryContext() {
				// Unary plus is a no-op, so we simply drop it. Unary minus
				// becomes a dedicated "neg" operator so the shunting-yard can
				// give it a precedence that sits above * / but below ^ (so
				// -3^2 == -(3^2), the usual maths convention).
				if c == '-' {
					tokens = append(tokens, token{kind: tokOperator, text: "neg"})
				}
			} else {
				tokens = append(tokens, token{kind: tokOperator, text: string(c)})
			}
			i++

		case c == '*' || c == '/' || c == '^':
			tokens = append(tokens, token{kind: tokOperator, text: string(c)})
			i++

		case c == '(':
			tokens = append(tokens, token{kind: tokLeftParen})
			i++

		case c == ')':
			tokens = append(tokens, token{kind: tokRightParen})
			i++

		case c == '%':
			tokens = append(tokens, token{kind: tokPercent})
			i++

		case c == '√':
			// The keypad sends "√(", so treat the glyph as the sqrt function.
			tokens = append(tokens, token{kind: tokFunction, text: "sqrt"})
			i++

		case unicode.IsLetter(c):
			start := i
			for i < len(runes) && unicode.IsLetter(runes[i]) {
				i++
			}
			name := strings.ToLower(string(runes[start:i]))
			switch name {
			case "ln", "log", "sqrt":
				tokens = append(tokens, token{kind: tokFunction, text: name})
			default:
				// Anything else (including sin/cos/tan) is deliberately unknown.
				return nil, fmt.Errorf("%w: unknown function %q", ErrInvalidExpression, name)
			}

		default:
			return nil, fmt.Errorf("%w: unexpected character %q", ErrInvalidExpression, string(c))
		}
	}

	return tokens, nil
}

// precedence returns the binding strength of an operator. Higher binds tighter.
func precedence(op string) int {
	switch op {
	case "+", "-":
		return 2
	case "*", "/":
		return 3
	case "neg":
		return 4
	case "^":
		return 5
	default:
		return 0
	}
}

// rightAssociative reports operators that group right-to-left. That's what
// makes "2^3^2" == 2^(3^2) == 512 and lets unary minus stack ("--5" == 5).
func rightAssociative(op string) bool {
	return op == "^" || op == "neg"
}

// toRPN runs Dijkstra's shunting-yard algorithm, turning the infix token stream
// into Reverse Polish Notation. RPN is trivial to evaluate with a single value
// stack and, crucially, has already baked in all the precedence/associativity
// decisions — so evalRPN below stays dead simple.
func toRPN(tokens []token) ([]token, error) {
	output := make([]token, 0, len(tokens))
	var ops []token // operator / function / left-paren stack

	for i, tok := range tokens {
		switch tok.kind {
		case tokNumber:
			output = append(output, tok)

		case tokFunction:
			// A function is only meaningful applied to a parenthesised argument
			// (e.g. "ln(2)"). Checking that up front turns "ln5" into a clear
			// error here rather than a confusing stack underflow later.
			if i+1 >= len(tokens) || tokens[i+1].kind != tokLeftParen {
				return nil, fmt.Errorf("%w: %s must be followed by '('", ErrInvalidExpression, tok.text)
			}
			ops = append(ops, tok)

		case tokPercent:
			// Postfix and tightest-binding: it applies to the value immediately
			// to its left, which is already on the output, so we can emit it the
			// moment we see it. This gives the intuitive "200*10%" == 20.
			output = append(output, tok)

		case tokOperator:
			// Pop operators that bind at least as tightly (accounting for right
			// associativity) before pushing this one.
			for len(ops) > 0 {
				top := ops[len(ops)-1]
				if top.kind != tokOperator {
					break // a '(' or function — leave it for the ')' handler
				}
				higher := precedence(top.text) > precedence(tok.text)
				equalLeft := precedence(top.text) == precedence(tok.text) && !rightAssociative(tok.text)
				if higher || equalLeft {
					output = append(output, top)
					ops = ops[:len(ops)-1]
					continue
				}
				break
			}
			ops = append(ops, tok)

		case tokLeftParen:
			ops = append(ops, tok)

		case tokRightParen:
			// Drain operators back to the matching '('.
			matched := false
			for len(ops) > 0 {
				top := ops[len(ops)-1]
				ops = ops[:len(ops)-1]
				if top.kind == tokLeftParen {
					matched = true
					break
				}
				output = append(output, top)
			}
			if !matched {
				return nil, fmt.Errorf("%w: unbalanced parentheses", ErrInvalidExpression)
			}
			// If that '(' opened a function's argument list, the function is now
			// on top — pop it out so it's applied right after its argument.
			if len(ops) > 0 && ops[len(ops)-1].kind == tokFunction {
				output = append(output, ops[len(ops)-1])
				ops = ops[:len(ops)-1]
			}
		}
	}

	// Flush the stack. A leftover '(' means it was never closed.
	for len(ops) > 0 {
		top := ops[len(ops)-1]
		ops = ops[:len(ops)-1]
		if top.kind == tokLeftParen {
			return nil, fmt.Errorf("%w: unbalanced parentheses", ErrInvalidExpression)
		}
		output = append(output, top)
	}

	return output, nil
}

// evalRPN walks the RPN stream with a single value stack. All the domain checks
// (÷0, √ of a negative, ln/log(x<=0), 0^0, overflow) happen here, at the exact
// moment we have the concrete operands — which is the only place they can be
// checked reliably.
func evalRPN(rpn []token) (float64, error) {
	stack := make([]float64, 0, len(rpn))

	pop := func() (float64, bool) {
		if len(stack) == 0 {
			return 0, false
		}
		v := stack[len(stack)-1]
		stack = stack[:len(stack)-1]
		return v, true
	}

	for _, tok := range rpn {
		switch tok.kind {
		case tokNumber:
			stack = append(stack, tok.value)

		case tokPercent:
			a, ok := pop()
			if !ok {
				return 0, ErrInvalidExpression
			}
			stack = append(stack, a/100)

		case tokFunction:
			a, ok := pop()
			if !ok {
				return 0, ErrInvalidExpression
			}
			v, err := applyFunction(tok.text, a)
			if err != nil {
				return 0, err
			}
			stack = append(stack, v)

		case tokOperator:
			if tok.text == "neg" {
				a, ok := pop()
				if !ok {
					return 0, ErrInvalidExpression
				}
				stack = append(stack, -a)
				continue
			}
			// Order matters: the second operand was pushed last, so it pops
			// first. Getting this backwards silently breaks "-" and "/".
			b, ok1 := pop()
			a, ok2 := pop()
			if !ok1 || !ok2 {
				return 0, ErrInvalidExpression
			}
			v, err := applyOperator(tok.text, a, b)
			if err != nil {
				return 0, err
			}
			stack = append(stack, v)

		default:
			// Parens are consumed during toRPN and never reach here; hitting
			// this branch would mean a bug in the parser.
			return 0, ErrInvalidExpression
		}
	}

	// A well-formed expression collapses to exactly one value. Anything else
	// ("3 4" leaves two, "3+" leaves the stack starved) is a syntax error.
	if len(stack) != 1 {
		return 0, ErrInvalidExpression
	}
	return stack[0], nil
}

// applyOperator computes a single binary operation, intercepting the two maths
// errors that can arise from otherwise-valid operands before classify() gets a
// look at the raw result.
func applyOperator(op string, a, b float64) (float64, error) {
	switch op {
	case "+":
		return classify(a + b)
	case "-":
		return classify(a - b)
	case "*":
		return classify(a * b)
	case "/":
		if b == 0 {
			return 0, ErrDivisionByZero
		}
		return classify(a / b)
	case "^":
		if a == 0 && b == 0 {
			return 0, ErrIndeterminateForm
		}
		// math.Pow yields NaN for a negative base with a fractional exponent and
		// ±Inf on overflow; classify() maps both to the right typed error.
		return classify(math.Pow(a, b))
	default:
		return 0, ErrInvalidExpression
	}
}

// applyFunction computes a single unary function, guarding each one's domain.
func applyFunction(name string, a float64) (float64, error) {
	switch name {
	case "sqrt":
		if a < 0 {
			return 0, ErrNegativeSquareRoot
		}
		return classify(math.Sqrt(a))
	case "ln":
		if a <= 0 {
			return 0, ErrLogDomain
		}
		return classify(math.Log(a))
	case "log":
		if a <= 0 {
			return 0, ErrLogDomain
		}
		return classify(math.Log10(a))
	default:
		return 0, ErrInvalidExpression
	}
}
