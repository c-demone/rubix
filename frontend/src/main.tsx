import { StrictMode } from 'react'
import { createRoot } from 'react-dom/client'
import './index.css'
import App from './App.tsx'
import { LoaderShowcase } from './components/brand/LoaderShowcase'
import './lib/api.ts'

// e.g. "darwin": CSS keeps the nav rail clear of the macOS window buttons.
document.documentElement.dataset.platform = window.rubix?.platform ?? 'web'

createRoot(document.getElementById('root')!).render(
  <StrictMode>
    {new URLSearchParams(window.location.search).get('showcase') === 'loader' ? <LoaderShowcase /> : <App />}
  </StrictMode>,
)
