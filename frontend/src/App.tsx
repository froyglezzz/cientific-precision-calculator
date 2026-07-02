import { Calculator } from './components/Calculator'
import { ToastProvider } from './components/Toast'

/**
 * App root. Its only job is to provide global context (toasts) around the
 * screen-level Calculator component. Kept intentionally thin so the composition
 * of the app is obvious at a glance.
 */
export default function App() {
  return (
    <ToastProvider>
      <Calculator />
    </ToastProvider>
  )
}
