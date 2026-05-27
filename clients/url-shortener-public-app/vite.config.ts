import { defineConfig, loadEnv } from 'vite'
import react from '@vitejs/plugin-react'
import tailwindcss from '@tailwindcss/vite'

// https://vite.dev/config/
export default defineConfig(({ mode }) => {

  process.env = { ...process.env, ...loadEnv(mode, process.cwd())};

  return {
    plugins: [
      react(),
      tailwindcss()
    ],
    server: {
      proxy: {
        "^/(api/|[a-zA-Z0-9]+/?$)": {
          target: process.env.VITE_URL_SHORTENER_PUBLIC_API_BASE_URL || 'http://localhost:8080',
          changeOrigin: true
        }
      }
    }
  }
})