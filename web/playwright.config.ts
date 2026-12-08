import { defineConfig } from '@playwright/test';

const port = Number(process.env.E2E_PORT ?? 4329);

// e2e tests run against the production build (`pnpm build` first), served by
// the standalone Node adapter exactly as in the runtime image.
export default defineConfig({
  testDir: './e2e',
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: process.env.CI ? 'github' : 'list',
  use: { baseURL: `http://127.0.0.1:${port}` },
  webServer: {
    command: 'node ./dist/server/entry.mjs',
    url: `http://127.0.0.1:${port}/vi`,
    env: { HOST: '127.0.0.1', PORT: String(port) },
    reuseExistingServer: false,
    timeout: 30_000,
  },
});
