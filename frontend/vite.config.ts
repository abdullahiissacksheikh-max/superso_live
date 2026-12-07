import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
export default defineConfig(({ command, mode }) => {
  // A local dev server must never talk to Production. Builds are unaffected.
  const api = loadEnv(mode, process.cwd(), 'VITE_').VITE_API_URL ?? ''
  if (command === 'serve' && /(^|\/\/|\.)superso\.live(?=[:/]|$)/i.test(api)) {
    throw new Error('Refusing to start the local dev server against the Production API')
  }
  // SUPERSO_HMR=off keeps an open page (for example a half-filled credential
  // form) from reloading while source files change.
  return { plugins: [react()], server: { hmr: process.env.SUPERSO_HMR !== 'off' } }
})
