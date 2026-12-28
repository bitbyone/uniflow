import { defineConfig, devices } from '@playwright/test'

// The tests of the web UI. `make test-browser` starts a server for each of
// the projects and says where it is (internal/e2e/browser_test.go).
export default defineConfig({
  testDir: 'test',
  outputDir: 'node_modules/.playwright',
  // One server holds what they change.
  workers: 1,
  forbidOnly: !!process.env.CI,
  retries: process.env.CI ? 1 : 0,
  reporter: 'list',
  timeout: 20_000,
  expect: { timeout: 5_000 },
  // A trace without pictures on a Mac: while its display sleeps, macOS keeps
  // a surface for every one taken of WebKit, gigabytes a run, until it
  // wakes (microsoft/playwright#43066).
  use: { baseURL: process.env.UNIFLOW_URL ?? 'http://127.0.0.1:8080', trace: { mode: 'retain-on-failure', screenshots: process.platform !== 'darwin' } },
  projects: [
    { name: 'desktop', use: { ...devices['Desktop Chrome'], viewport: { width: 1300, height: 900 } } },
    { name: 'phone', use: { ...devices['iPhone 15'] } },
  ],
})
