import { existsSync } from 'node:fs'
import { defineConfig, devices } from '@playwright/test'

// Load the repository-root .env for the test database URL and secrets. Values are never printed.
if (existsSync('../.env')) {
  process.loadEnvFile('../.env')
}

const testDatabaseUrl = process.env.TEST_DATABASE_URL ?? ''
if (!testDatabaseUrl) {
  throw new Error('TEST_DATABASE_URL must be set (see .env.example). End-to-end tests never use DATABASE_URL.')
}
// Safety guard: E2E registers users and places orders, so it may only write to a database named *_test.
const testDbName = decodeURIComponent(new URL(testDatabaseUrl).pathname.replace(/^\//, ''))
if (!testDbName.endsWith('_test')) {
  throw new Error(`Refusing to run end-to-end tests against database "${testDbName}". Use a *_test database.`)
}

const API_PORT = 8081
const WEB_PORT = 5174

// The API and Vite run on their own ports, so an existing dev server or dev database is never reused.
// KEY_ENCRYPTION_KEY is the fixed test key from backend/internal/testutil (base64 of "0123456789abcdef0123456789abcdef").
// Integration tests seed the same database with that key, so E2E must use it too or stored keys fail to decrypt.
const apiEnv = {
  ...process.env,
  APP_ENV: 'test',
  PORT: String(API_PORT),
  DATABASE_URL: testDatabaseUrl,
  KEY_ENCRYPTION_KEY: Buffer.from('0123456789abcdef0123456789abcdef').toString('base64'),
} as Record<string, string>

export default defineConfig({
  testDir: './e2e',
  // The journey shares one database and creates real records, so it runs serially.
  fullyParallel: false,
  workers: 1,
  retries: 0,
  reporter: [['list'], ['html', { open: 'never', outputFolder: 'playwright-report' }]],
  outputDir: 'test-results',
  use: {
    baseURL: `http://localhost:${WEB_PORT}`,
    trace: 'retain-on-failure',
    screenshot: 'only-on-failure',
  },
  projects: [{ name: 'chromium', use: { ...devices['Desktop Chrome'] } }],
  webServer: [
    {
      command: 'go run ./cmd/migrate reset && go run ./cmd/migrate up && go run ./cmd/seed && go run ./cmd/server',
      cwd: '../backend',
      url: `http://localhost:${API_PORT}/healthz`,
      env: apiEnv,
      reuseExistingServer: false,
      timeout: 180_000,
    },
    {
      // --bypass-lock: the user's own dev server may hold Vite's project lock; E2E uses its own ports and must still start.
      command: `npm run dev -- --port ${WEB_PORT} --strictPort --bypass-lock`,
      url: `http://localhost:${WEB_PORT}`,
      env: { ...process.env, API_PROXY_TARGET: `http://localhost:${API_PORT}` } as Record<string, string>,
      reuseExistingServer: false,
      timeout: 120_000,
    },
  ],
})
