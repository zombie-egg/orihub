import { defineConfig } from 'vite'
import tailwindcss from '@tailwindcss/vite'
import vue from '@vitejs/plugin-vue'
export default defineConfig(({ mode }) => ({
  root: { admin: 'admin', app: 'customer-h5', courier: 'courier-h5' }[mode],
  publicDir: '../packages/public',
  base: '/' + mode + '/',
  resolve: { alias: { '@': process.cwd() } },
  optimizeDeps: {
    include: [
      'react/jsx-runtime',
      'react/jsx-dev-runtime',
      'react-dom/client',
      'motion/react',
    ],
  },
  esbuild: { jsx: 'automatic' },
  plugins: [vue(), tailwindcss()],
  server: {
    host: '127.0.0.1',
    fs: { allow: [process.cwd()] },
    proxy: {
      '/_AMapService': { target: 'http://127.0.0.1:8765', changeOrigin: true },
      '/api': { target: 'http://127.0.0.1:8765', changeOrigin: true },
    },
  },
  build: {
    rollupOptions: {
      onwarn(w, warn) {
        if (
          w.code !== 'MODULE_LEVEL_DIRECTIVE' ||
          !w.message.includes('use client')
        )
          warn(w)
      },
    },
    outDir: '../dist/' + mode,
    emptyOutDir: true,
    chunkSizeWarningLimit: 1500,
  },
}))
