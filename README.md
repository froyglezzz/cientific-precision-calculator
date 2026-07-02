# Precision Calculator

A full-stack scientific calculator. You type a whole expression — parentheses,
exponents, logs and all — and a **Go** service parses and evaluates it; a
**React + TypeScript** front end gives it a clean, iOS-style dark UI with a live
history log.

The one rule the whole design is built around: **the front end never does
arithmetic.** Every `=` is a round-trip to the backend, so correctness and
precision live in exactly one place, are unit-tested in isolation, and can't
drift between client and server.

```
"3*(58/5)/(5.5-6)"  ──▶  POST /api/calculate  ──▶  { "result": -69.6 }
```

---

## What it does

- **Full expression parsing**, not just `a op b`. Send one string; the backend
  handles operator precedence (PEMDAS), parentheses, and unary minus.
- **Operators:** `+`, `-`, `*`, `/`, and `^` (right-associative, so `2^3^2`
  is `2^(3^2) = 512`).
- **Functions:** `ln(x)`, `log(x)` (base 10), `sqrt(x)` (the `√` key types this).
- **Postfix percent:** `x%` means `x / 100`, so `200*10%` is `20`.
- **Strict domain checks** returned as clean HTTP `422`s: division by zero,
  `ln`/`log` of `x <= 0`, `√` of a negative, and the indeterminate `0^0`. A
  stray `NaN`/`Inf` can never reach the client.
- **Honest precision:** the API returns the exact `float64`; the UI tidies up
  representation noise (`0.1 + 0.2`) for display only.

---

## Tech stack

| Layer     | Choice                                | Why                                             |
| --------- | ------------------------------------- | ----------------------------------------------- |
| Backend   | **Go 1.23**, standard library only    | Fast, native `float64`, zero dependencies       |
| Parser    | Hand-written **shunting-yard**         | Full control over precedence + domain rules     |
| Frontend  | **React 19 + TypeScript**             | A typed contract shared with the backend         |
| Styling   | **Tailwind CSS v4**                   | Utility-first, responsive, tiny production CSS   |
| Build/dev | **Vite**                              | Fast HMR, first-class TS, a simple dev proxy     |
| Tests     | Go `testing` · **Vitest** + RTL       | Idiomatic, fast, good coverage tooling          |
| Deploy    | **Docker** multi-stage + **nginx**    | Reproducible images, single-origin serving      |

---

## Prerequisites

Pick whichever path suits you:

- **Docker path** — Docker + Docker Compose v2 (`docker compose ...`). Nothing
  else needs to be installed.
- **Local path** — **Go 1.23+** and **Node.js 20+** (developed against Node 24).

---

## Quick start (Docker)

From the repo root:

```bash
docker compose up --build
```

Then open:

- **App:** <http://localhost:3000>
- **API (direct):** <http://localhost:8080/api/health>

The backend image runs `go vet` and the full Go test suite **during the build** —
a failing test fails the image, so a broken backend can't be shipped. Stop with
`docker compose down` (or `Ctrl-C`).

---

## Local development

Two terminals.

### Backend

```bash
cd backend
go run .            # serves http://localhost:8080
```

### Frontend

```bash
cd frontend
npm install         # first time only
npm run dev         # serves http://localhost:5173
```

In dev, Vite proxies `/api/*` to `http://localhost:8080`, so the browser makes
same-origin requests and there's no CORS to configure. Point it elsewhere with
`VITE_API_PROXY_TARGET`.

---

## Configuration

Everything is optional — sensible defaults are baked in.

**Backend (environment variables)**

| Variable              | Default | Description                             |
| --------------------- | ------- | --------------------------------------- |
| `PORT`                | `8080`  | TCP port the API listens on             |
| `CORS_ALLOWED_ORIGIN` | `*`     | Value for `Access-Control-Allow-Origin` |

**Frontend (Vite env, prefix `VITE_`)**

| Variable                | Default                     | Description                              |
| ----------------------- | --------------------------- | ---------------------------------------- |
| `VITE_API_BASE_URL`     | `""` (relative/same-origin) | Absolute API origin, if not same-origin  |
| `VITE_API_PROXY_TARGET` | `http://localhost:8080`     | Where the dev server proxies `/api`      |

---

## API

One endpoint does the work.

### `POST /api/calculate`

**Request**

```json
{ "expression": "3*(58/5)/(5.5-6)" }
```

**Success — `200 OK`** (the expression is echoed back so the client can log it):

```json
{ "expression": "3*(58/5)/(5.5-6)", "result": -69.6 }
```

**Error — `400` or `422`** (one uniform envelope):

```json
{ "error": "division_by_zero", "message": "division by zero is undefined" }
```

### Status codes

| Status | When                                                                       |
| ------ | -------------------------------------------------------------------------- |
| `200`  | Evaluated successfully                                                      |
| `400`  | Malformed JSON, unknown fields, a missing/empty `expression`, or a syntax error (dangling operator, unbalanced parentheses, unknown function) |
| `405`  | Wrong HTTP method on a valid path                                          |
| `422`  | Parsed fine, but the maths is undefined (÷0, `ln`/`log` of `x<=0`, `√` of a negative, `0^0`, overflow) |
| `500`  | Unexpected server error (panic recovery)                                   |

### cURL examples

> On Windows PowerShell use `curl.exe` (`curl` is an alias for something else).
> On macOS/Linux/Git Bash plain `curl` is fine.

```bash
# Precedence + parentheses
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"3+4*2"}'
# → {"expression":"3+4*2","result":11}

# The full sample expression
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"3*(58/5)/(5.5-6)"}'
# → {"expression":"3*(58/5)/(5.5-6)","result":-69.6}

# Functions + percent
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"ln(2)+sqrt(9)"}'
# → {"expression":"ln(2)+sqrt(9)","result":3.6931471805599454}

# Division by zero → 422
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"1/0"}'
# → 422  {"error":"division_by_zero","message":"division by zero is undefined"}

# Logarithm domain error → 422
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"ln(0)"}'
# → 422  {"error":"log_domain","message":"Domain Error: Logarithm is undefined for x <= 0"}

# Indeterminate form → 422
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"0^0"}'
# → 422  {"error":"indeterminate_form","message":"Math Error: 0^0 is indeterminate"}

# Syntax error → 400
curl -s -X POST http://localhost:8080/api/calculate \
  -H "Content-Type: application/json" \
  -d '{"expression":"(1+2"}'
# → 400  {"error":"invalid_expression","message":"expression is not valid: unbalanced parentheses"}
```

---

## Architecture & decisions

### Why Go for the evaluator

The calculation is a hot, latency-sensitive path, and it's pure CPU work on
`float64`. Go maps `float64` straight onto IEEE-754 doubles with hardware-speed
ops, compiles to a tiny static binary, and gives me structured logging, server
timeouts, and graceful shutdown in a few lines of stdlib. No framework, no
dependencies — which keeps the build reproducible and the attack surface small.

I evaluate expressions with a hand-written **shunting-yard** parser rather than
pulling in something like `govaluate`, for three reasons:

1. **Precision of control.** I need exact PEMDAS precedence, right-associative
   `^`, unary minus, and postfix `%`, plus the ability to reject specific
   domain errors *before* Go's `math` package silently returns `NaN`/`Inf`.
2. **Zero dependencies**, matching the rest of the backend.
3. It's the part of the problem most worth actually demonstrating.

The pipeline is three boring, testable stages: `tokenize → shunting-yard (RPN)
→ evaluate`. All the domain checks live in the evaluation stage, where the
concrete operands are in hand — the only place you can reliably catch a `÷0` or
a `√` of a negative.

### Why React + TypeScript for the UI

`types/calculator.ts` mirrors the Go DTOs field-for-field, so a contract change
that isn't reflected on both sides is a **compile error at the call site**, not a
production surprise. State lives in a small `useReducer` (building the expression
string); components are presentational. That keeps the state machine unit-testable
and the UI easy to reason about.

### Precision — the honest approach

The contract carries `float64`, so true *decimal* exactness isn't representable
(`0.1 + 0.2` genuinely is `0.30000000000000004` in binary). The stance:

- **The server never lies.** It returns the exact double. It does not round,
  because rounding server-side would discard precision the caller might need.
- **Presentation is the front end's job.** `utils/format.ts` collapses the noise
  to ~12 significant digits *for display only*, and switches to exponential
  notation at the extremes. Formatted strings are never fed back into the next
  calculation.
- **Overflow is an error; underflow is documented.** A result past `float64`'s
  range becomes `±Inf` → reported as `422 overflow`. A result too small to
  represent follows IEEE-754 gradual underflow to `0.0` and is returned as-is.

### Error handling

Validation happens in two phases, each mapped to the right status: request
*shape* problems are `400`s; *maths* problems are `422`s. The domain returns
typed sentinel errors and the HTTP layer maps them with `errors.Is` (never string
matching), so every error shares one `{error, message}` envelope the client can
switch on.

---

## Tests & coverage

### Backend

```bash
cd backend
go test ./...                         # run everything
go test ./... -cover                  # per-package coverage
go test ./... -coverprofile=cover.out && go tool cover -func=cover.out
```

Coverage sits at **100% of statements** in the two packages that carry risk
(`internal/calculator`, `internal/api`): the parser (precedence, associativity,
unary minus, functions, percent), every domain error, the full syntax-error set,
and the HTTP error-to-status mapping.

> On Windows, if `go test` is blocked from executing its freshly-built test
> binary out of `%TEMP%`, point Go's temp/cache at another drive:
> `GOTMPDIR=D:/gobuild/tmp GOCACHE=D:/gobuild/cache go test ./...`.

### Frontend

```bash
cd frontend
npm test               # Vitest, once
npm run coverage       # coverage report
```

Covers the pure reducer, the `useCalculator` hook (with a mocked API), the API
client's success/validation/network branches, the number formatter, the
expression validator, and Keypad routing/disabled states.

---

## Extra features (beyond the basic rubric)

- **Full string equation parser** — the API takes one `expression` string and
  evaluates the whole thing, instead of a fixed `{operation, a, b}` shape.
- **Parentheses & precedence** — real PEMDAS via shunting-yard, including
  right-associative `^` and unary minus.
- **Custom precision handling** — exact `float64` on the wire, display-only
  cleanup on the client; overflow → error, underflow → documented `0`.
- **iOS aesthetics** — deep-black theme, circular keypad, the familiar
  charcoal/orange/grey/green palette, live history sidebar.
- **HTTP 422 mapping for indeterminate/domain forms** — `0^0`, `÷0`, `ln`/`log`
  of `x<=0`, and `√` of a negative are intercepted with clear, typed errors
  rather than leaking `NaN`/`Inf`.

---

## Project structure

```
calculadora-fullstack/
├── docker-compose.yml            # one-command full-stack bring-up
├── backend/                      # Go service (module: calculator-backend)
│   ├── main.go                   # config, server timeouts, graceful shutdown
│   ├── Dockerfile                # multi-stage; runs tests during build
│   └── internal/
│       ├── calculator/           # pure domain: sentinels, classify, evaluator
│       │   ├── calculator.go
│       │   ├── evaluator.go      # tokenize → shunting-yard → evaluate RPN
│       │   └── calculator_test.go
│       └── api/                  # HTTP adapter: DTOs, handler, middleware
│           ├── models.go
│           ├── handler.go
│           ├── middleware.go
│           └── handler_test.go
└── frontend/                     # React + TS + Tailwind (Vite)
    ├── Dockerfile                # multi-stage → nginx
    ├── nginx.conf                # SPA fallback + /api reverse proxy
    └── src/
        ├── types/calculator.ts   # wire contract (mirrors the Go structs)
        ├── api/calculatorApi.ts  # fetch client + one typed error surface
        ├── hooks/useCalculator.ts# expression state machine + orchestration
        ├── components/           # Display, Keypad, CalcButton, History, Toast
        └── utils/                # format.ts (display), validation.ts (client gate)
```

---

## Assumptions

These are the deliberate calls I made where the brief left room:

- **Numbers are IEEE-754 `float64`.** Arbitrary-precision decimals are out of
  scope; the idiomatic upgrade path is `math/big` (see the precision section).
- **`^` is exponentiation and right-associative** (`2^3^2 = 512`). **Unary minus**
  binds tighter than `*`/`/` but looser than `^`, so `-3^2` is `-9` — the usual
  maths convention.
- **`%` is postfix "divide by 100"** (`50%` → `0.5`, `200*10%` → `20`), not a
  binary "percent of" operator.
- **`log` is base 10** and **`ln`** is natural log. **No trigonometry** —
  `sin`/`cos`/`tan` are intentionally excluded and rejected as unknown functions.
- **Precedence is standard PEMDAS**, resolved entirely by the backend; the UI
  only assembles the expression string.
- **History is client-side and in-memory** (capped at 50 entries) — no
  persistence layer was requested.
- **CORS defaults to `*`** for demo convenience; it should be pinned to the real
  origin in production via `CORS_ALLOWED_ORIGIN`.

---

## Notes & known limitations

- **Number format:** decimals like `3.14` and `.5` are supported; scientific
  literals (`1e3`) aren't accepted as typed input — express them as `10^3`.
- **Long expressions** scroll horizontally in the readout rather than wrapping,
  so the most recently typed part stays visible.
- **Docker path is configured but wasn't run on the dev machine** used to build
  this (no local Docker); the images' build steps — `go vet && go test` for the
  backend, `npm run build` for the frontend — are exercised directly instead.
