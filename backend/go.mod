// Module name required by the assignment. Kept dependency-free on purpose:
// the entire service is built on the Go standard library, which keeps the
// build reproducible, the attack surface small, and the container image tiny.
//
// go 1.23 is required for the method-aware ServeMux routing patterns
// (e.g. "POST /api/calculate") introduced in Go 1.22.
module calculator-backend

go 1.23
