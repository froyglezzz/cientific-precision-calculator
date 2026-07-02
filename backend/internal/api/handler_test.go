package api

import (
	"encoding/json"
	"errors"
	"io"
	"log/slog"
	"math"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator-backend/internal/calculator"
)

// newTestServer returns the wired router under test.
func newTestServer() http.Handler {
	return NewHandler().Routes()
}

// post fires a POST with a JSON string body and returns the recorder.
func post(t *testing.T, srv http.Handler, path, body string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	return rec
}

func decodeResult(t *testing.T, r io.Reader) CalculationResponse {
	t.Helper()
	var resp CalculationResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		t.Fatalf("failed to decode success body: %v", err)
	}
	return resp
}

func decodeError(t *testing.T, r io.Reader) ErrorResponse {
	t.Helper()
	var resp ErrorResponse
	if err := json.NewDecoder(r).Decode(&resp); err != nil {
		t.Fatalf("failed to decode error body: %v", err)
	}
	return resp
}

func TestCalculate_Success(t *testing.T) {
	srv := newTestServer()
	rec := post(t, srv, "/api/calculate", `{"expression":"2+3"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if ct := rec.Header().Get("Content-Type"); !strings.HasPrefix(ct, "application/json") {
		t.Errorf("Content-Type = %q, want application/json", ct)
	}
	resp := decodeResult(t, rec.Body)
	if resp.Result != 5 {
		t.Errorf("result = %v, want 5", resp.Result)
	}
	if resp.Expression != "2+3" {
		t.Errorf("echoed expression = %q, want %q", resp.Expression, "2+3")
	}
}

// A parenthesised, mixed-precedence expression should evaluate end-to-end.
func TestCalculate_ComplexExpression(t *testing.T) {
	srv := newTestServer()
	rec := post(t, srv, "/api/calculate", `{"expression":"3*(58/5)/(5.5-6)"}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	got := decodeResult(t, rec.Body).Result
	if math.Abs(got-(-69.6)) > 1e-9 {
		t.Errorf("result = %v, want -69.6", got)
	}
}

// Leading/trailing whitespace around a valid expression is trimmed, not rejected.
func TestCalculate_TrimsWhitespace(t *testing.T) {
	srv := newTestServer()
	rec := post(t, srv, "/api/calculate", `{"expression":"  7*6  "}`)

	if rec.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200 (body: %s)", rec.Code, rec.Body.String())
	}
	if got := decodeResult(t, rec.Body).Result; got != 42 {
		t.Errorf("result = %v, want 42", got)
	}
}

func TestCalculate_ErrorMatrix(t *testing.T) {
	srv := newTestServer()
	tests := []struct {
		name       string
		body       string
		wantStatus int
		wantCode   string
	}{
		// --- 400 Bad Request: request shape ---
		{"malformed json", `{"expression":`, http.StatusBadRequest, "invalid_json"},
		{"unknown field", `{"expression":"1+1","x":3}`, http.StatusBadRequest, "invalid_json"},
		{"wrong field type", `{"expression":5}`, http.StatusBadRequest, "invalid_json"},
		{"two json objects", `{"expression":"1+1"}{"x":1}`, http.StatusBadRequest, "invalid_json"},
		{"missing expression", `{}`, http.StatusBadRequest, "missing_expression"},
		{"empty expression", `{"expression":""}`, http.StatusBadRequest, "missing_expression"},
		{"whitespace expression", `{"expression":"   "}`, http.StatusBadRequest, "missing_expression"},

		// --- 400 Bad Request: expression syntax ---
		{"trailing operator", `{"expression":"3+"}`, http.StatusBadRequest, "invalid_expression"},
		{"unbalanced parens", `{"expression":"(1+2"}`, http.StatusBadRequest, "invalid_expression"},
		{"unknown function (no trig)", `{"expression":"sin(1)"}`, http.StatusBadRequest, "invalid_expression"},
		{"two operands no operator", `{"expression":"3 4"}`, http.StatusBadRequest, "invalid_expression"},

		// --- 422 Unprocessable Entity: undefined maths ---
		{"division by zero", `{"expression":"1/0"}`, http.StatusUnprocessableEntity, "division_by_zero"},
		{"square root of negative", `{"expression":"sqrt(-9)"}`, http.StatusUnprocessableEntity, "negative_square_root"},
		{"ln of zero", `{"expression":"ln(0)"}`, http.StatusUnprocessableEntity, "log_domain"},
		{"log of negative", `{"expression":"log(-1)"}`, http.StatusUnprocessableEntity, "log_domain"},
		{"zero to the zero", `{"expression":"0^0"}`, http.StatusUnprocessableEntity, "indeterminate_form"},
		{"overflow", `{"expression":"10^400"}`, http.StatusUnprocessableEntity, "overflow"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			rec := post(t, srv, "/api/calculate", tt.body)
			if rec.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d (body: %s)", rec.Code, tt.wantStatus, rec.Body.String())
			}
			if got := decodeError(t, rec.Body).Error; got != tt.wantCode {
				t.Errorf("error code = %q, want %q", got, tt.wantCode)
			}
		})
	}
}

func TestCalculate_MethodNotAllowed(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/calculate", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("status = %d, want 405", rec.Code)
	}
}

func TestHealth(t *testing.T) {
	srv := newTestServer()
	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
}

func TestCORS_Preflight(t *testing.T) {
	srv := Chain(newTestServer(), CORS("*"))

	req := httptest.NewRequest(http.MethodOptions, "/api/calculate", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusNoContent {
		t.Errorf("preflight status = %d, want 204", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "*" {
		t.Errorf("Access-Control-Allow-Origin = %q, want *", got)
	}
}

// A non-preflight request must pass through the CORS middleware to the handler
// while still carrying the CORS headers.
func TestCORS_PassThrough(t *testing.T) {
	srv := Chain(newTestServer(), CORS("https://example.com"))

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("status = %d, want 200", rec.Code)
	}
	if got := rec.Header().Get("Access-Control-Allow-Origin"); got != "https://example.com" {
		t.Errorf("Access-Control-Allow-Origin = %q, want https://example.com", got)
	}
}

// classifyError maps every domain sentinel to the correct status + code, and
// falls back to 500 for anything unrecognised. Tested directly so the defensive
// branches HTTP input can't easily reach (the empty-expression sentinel, the
// 500 fallback) are still covered.
func TestClassifyError(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
		wantCode   string
	}{
		{"empty expression", calculator.ErrEmptyExpression, http.StatusBadRequest, "empty_expression"},
		{"invalid expression", calculator.ErrInvalidExpression, http.StatusBadRequest, "invalid_expression"},
		{"division by zero", calculator.ErrDivisionByZero, http.StatusUnprocessableEntity, "division_by_zero"},
		{"negative sqrt", calculator.ErrNegativeSquareRoot, http.StatusUnprocessableEntity, "negative_square_root"},
		{"log domain", calculator.ErrLogDomain, http.StatusUnprocessableEntity, "log_domain"},
		{"indeterminate form (0^0)", calculator.ErrIndeterminateForm, http.StatusUnprocessableEntity, "indeterminate_form"},
		{"overflow", calculator.ErrOverflow, http.StatusUnprocessableEntity, "overflow"},
		{"indeterminate", calculator.ErrIndeterminate, http.StatusUnprocessableEntity, "indeterminate"},
		{"unknown error falls back to 500", errors.New("boom"), http.StatusInternalServerError, "internal_error"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			status, code := classifyError(tt.err)
			if status != tt.wantStatus || code != tt.wantCode {
				t.Errorf("classifyError = (%d, %q), want (%d, %q)", status, code, tt.wantStatus, tt.wantCode)
			}
		})
	}
}

// Recover middleware must convert a downstream panic into a 500, not crash.
func TestRecover_Turns_Panic_Into_500(t *testing.T) {
	panicky := http.HandlerFunc(func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	srv := Chain(panicky, Recover(logger))

	req := httptest.NewRequest(http.MethodPost, "/api/calculate", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusInternalServerError {
		t.Errorf("status = %d, want 500", rec.Code)
	}
	if got := decodeError(t, rec.Body).Error; got != "internal_error" {
		t.Errorf("error code = %q, want internal_error", got)
	}
}

// Logging middleware must pass the request through unchanged and capture the
// downstream status code (exercising the statusRecorder wrapper).
func TestLogging_PassesThroughAndRecordsStatus(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	inner := http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusTeapot)
		_, _ = w.Write([]byte("brewing"))
	})
	srv := Chain(inner, Logging(logger))

	req := httptest.NewRequest(http.MethodGet, "/api/health", nil)
	rec := httptest.NewRecorder()
	srv.ServeHTTP(rec, req)

	if rec.Code != http.StatusTeapot {
		t.Errorf("status = %d, want 418", rec.Code)
	}
	if rec.Body.String() != "brewing" {
		t.Errorf("body = %q, want brewing", rec.Body.String())
	}
}
