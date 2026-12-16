import { defineConfig } from 'vite';
import { svelte } from '@sveltejs/vite-plugin-svelte';
import { playgroundConfig } from '@go-openapi/playground/vite';

// Swagger UI is 1.4 MB in one chunk, behind a dynamic import: it is fetched only when its tab opens,
// so the chunk-size warning is raised past it.
export default defineConfig(playgroundConfig({
  port: 5174,
  chunkSizeWarningLimit: 1600,
  plugins: [svelte()],
}));
