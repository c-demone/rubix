import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig({
  // Relative asset paths: the packaged app loads dist/index.html over file://,
  // where "/assets/..." would point at the filesystem root and render a blank window.
  base: './',
  plugins: [react()],
})
