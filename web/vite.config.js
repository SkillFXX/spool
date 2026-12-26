import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';

// En développement (npm run dev), l'API est celle du serveur Go lancé à côté.
export default defineConfig({
  plugins: [svelte()],
  server: { proxy: { '/api': 'http://127.0.0.1:8484' } },
  build: { outDir: 'dist', emptyOutDir: true },
});
