package api

// This file defines the wire contract (Data Transfer Objects) for the REST API.
// The JSON field tags are the single source of truth the frontend's TypeScript
// interfaces mirror — keep the two in sync.

// CalculationRequest is the JSON body accepted by POST /api/calculate:
//
//	{ "expression": "3*(58/5)/(5.5-6)" }
//
// The whole calculation travels as one string. That keeps the contract tiny and
// pushes all precedence/parenthesis handling to the backend, where a single
// evaluator is the sole source of arithmetic truth — the UI never does maths.
type CalculationRequest struct {
	Expression string `json:"expression"`
}

// CalculationResponse is returned on a successful (HTTP 200) calculation. We
// echo the original expression back so the client can pair a result with the
// input that produced it (handy for the history log) without holding state.
type CalculationResponse struct {
	Expression string  `json:"expression"`
	Result     float64 `json:"result"`
}

// ErrorResponse is the uniform envelope for every non-2xx response. `error` is a
// stable machine-readable code the frontend can switch on (e.g. "log_domain");
// `message` is a human-readable explanation safe to drop straight into a toast.
type ErrorResponse struct {
	Error   string `json:"error"`
	Message string `json:"message"`
}
