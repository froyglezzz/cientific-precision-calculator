# Frontend — Precision Calculator (React + TypeScript + Tailwind)

The single-page UI for the calculator. It performs **no arithmetic itself** —
every operation is a request to the Go backend. See the [root README](../README.md)
for architecture, design decisions, and the full API reference.

## Commands

```bash
npm install        # install dependencies (first time)
npm run dev        # dev server on http://localhost:5173 (proxies /api → :8080)
npm run build      # type-check (tsc -b) + production build to ./dist
npm run preview    # preview the production build
npm test           # run the Vitest suite
npm run coverage   # tests with a coverage report (./coverage)
npm run lint       # ESLint
```

## Structure

- `types/` — the wire contract, mirroring the Go structs exactly.
- `api/` — the single fetch choke-point with one typed error surface.
- `hooks/useCalculator.ts` — all state (a `useReducer` machine) + orchestration.
- `components/` — presentational, prop-driven components.
- `utils/` — display formatting and client-side input validation.

## Configuration

Copy `.env.example` to `.env` to override defaults (API origin / dev proxy
target). Both are optional; the app works out of the box against a backend on
`:8080`.
