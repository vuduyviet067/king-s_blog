// @ts-check
import node from '@astrojs/node';
import tailwindcss from '@tailwindcss/vite';
import { defineConfig, envField } from 'astro/config';

// Bind mounts from a Windows/macOS host do not deliver file events into the dev
// container, so the dev compose stack enables polling.
const watchPolling = process.env.WATCH_POLLING === 'true';

export default defineConfig({
  site: process.env.PUBLIC_SITE_URL ?? 'http://localhost:8080',
  output: 'server',
  adapter: node({ mode: 'standalone' }),
  trailingSlash: 'never',

  i18n: {
    locales: ['vi', 'en'],
    defaultLocale: 'vi',
    routing: {
      prefixDefaultLocale: true,
      // `/` is handled by src/pages/index.astro (Accept-Language negotiation).
      redirectToDefaultLocale: false,
    },
  },

  env: {
    schema: {
      PUBLIC_SITE_URL: envField.string({ context: 'client', access: 'public', default: 'http://localhost:8080' }),
      // Base URL the Astro server uses to reach the Go API (container network in Docker).
      API_INTERNAL_URL: envField.string({ context: 'server', access: 'public', default: 'http://localhost:8081' }),
    },
  },

  server: { host: true, port: 4321 },

  vite: {
    plugins: [tailwindcss()],
    server: watchPolling ? { watch: { usePolling: true, interval: 300 } } : {},
  },
});
