/// <reference types="vite/client" />

// Augment Vite's env typing with the variables this app understands, so
// `import.meta.env.VITE_API_BASE_URL` is strongly typed rather than `any`.
interface ImportMetaEnv {
  /** Optional absolute API origin. Defaults to "" (same-origin, relative). */
  readonly VITE_API_BASE_URL?: string
}

interface ImportMeta {
  readonly env: ImportMetaEnv
}
