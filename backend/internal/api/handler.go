package api

import (
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"calculator-backend/internal/calculator"
)

// maxBodyBytes caps the accepted request body. Even a big parenthesised
// expression is a few hundred bytes; capping at 1 MiB bounds per-request memory
// and shrugs off trivial "giant body" denial-of-service attempts.
const maxBodyBytes = 1 << 20

// Handler bundles the HTTP handlers. It's a struct rather than free functions so
// future dependencies (a logger, metrics, a pluggable evaluator) can be added
// as fields without rewiring the routes, and so tests can construct it plainly.
type Handler struct{}

// NewHandler constructs a Handler.
func NewHandler() *Handler {
	return &Handler{}
}

// Routes builds the fully-wired router. Go 1.22+ method-aware patterns
// ("POST /api/calculate") give us automatic 405s for the wrong verb and 404s
// for unknown paths, with no extra code.
func (h *Handler) Routes() *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc("POST /api/calculate", h.Calculate)
	mux.HandleFunc("GET /api/health", h.Health)
	return mux
}

// Health is a liveness probe for container orchestrators / load balancers.
func (h *Handler) Health(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}

// Calculate is the core endpoint. It accepts a single expression string and
// validates in two phases mapped to the semantically-correct status:
//
//	Phase 1 — request shape (400): malformed JSON, unknown fields, or a missing/
//	          empty expression.
//	Phase 2 — evaluation: the evaluator returns a typed error which classifyError
//	          maps to 400 (bad syntax) or 422 (undefined maths, e.g. ÷0, 0^0).
func (h *Handler) Calculate(w http.ResponseWriter, r *http.Request) {
	// Bound the body, then decode strictly: DisallowUnknownFields turns a typo
	// like {"expresion": ...} into a 400 rather than a silently-empty request.
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	dec := json.NewDecoder(r.Body)
	dec.DisallowUnknownFields()

	var req CalculationRequest
	if err := dec.Decode(&req); err != nil {
		writeError(w, http.StatusBadRequest, "invalid_json",
			"Request body is not valid JSON matching the expected schema: "+err.Error())
		return
	}
	// Reject trailing content after the first JSON object so we never silently
	// ignore part of the payload.
	if dec.More() {
		writeError(w, http.StatusBadRequest, "invalid_json",
			"Request body must contain exactly one JSON object")
		return
	}

	// Trim once here so " 2+2 " is accepted and a whitespace-only body is
	// treated as "missing" rather than handed to the evaluator.
	expr := strings.TrimSpace(req.Expression)
	if expr == "" {
		writeError(w, http.StatusBadRequest, "missing_expression",
			"Field 'expression' is required and cannot be empty")
		return
	}

	result, err := calculator.Evaluate(expr)
	if err != nil {
		status, code := classifyError(err)
		writeError(w, status, code, err.Error())
		return
	}

	writeJSON(w, http.StatusOK, CalculationResponse{
		Expression: req.Expression,
		Result:     result,
	})
}

// classifyError maps a domain error to its HTTP status and stable code, using
// errors.Is (not string comparison) so it survives message-wording changes. The
// syntax errors are 400s (the caller sent something unparseable); the maths
// errors are 422s (well-formed, but undefined). Anything unrecognised is treated
// as a server bug (500) rather than leaked as a misleading 4xx.
func classifyError(err error) (status int, code string) {
	switch {
	case errors.Is(err, calculator.ErrEmptyExpression):
		return http.StatusBadRequest, "empty_expression"
	case errors.Is(err, calculator.ErrInvalidExpression):
		return http.StatusBadRequest, "invalid_expression"
	case errors.Is(err, calculator.ErrDivisionByZero):
		return http.StatusUnprocessableEntity, "division_by_zero"
	case errors.Is(err, calculator.ErrNegativeSquareRoot):
		return http.StatusUnprocessableEntity, "negative_square_root"
	case errors.Is(err, calculator.ErrLogDomain):
		return http.StatusUnprocessableEntity, "log_domain"
	case errors.Is(err, calculator.ErrIndeterminateForm):
		return http.StatusUnprocessableEntity, "indeterminate_form"
	case errors.Is(err, calculator.ErrOverflow):
		return http.StatusUnprocessableEntity, "overflow"
	case errors.Is(err, calculator.ErrIndeterminate):
		return http.StatusUnprocessableEntity, "indeterminate"
	default:
		return http.StatusInternalServerError, "internal_error"
	}
}

// writeJSON serialises payload with the given status and content type. Encode
// errors are ignored: the status/headers are already committed by then, so
// there's nothing useful left to do.
func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}

// writeError is a thin wrapper for the uniform error envelope.
func writeError(w http.ResponseWriter, status int, code, message string) {
	writeJSON(w, status, ErrorResponse{Error: code, Message: message})
}
