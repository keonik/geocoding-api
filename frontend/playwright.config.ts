import { defineConfig, devices } from '@playwright/test'

// APP_DIR points at the frontend to serve, so the same tests run against
// main's build (to record screenshots) and this branch's (to compare).
const appDir = process.env.APP_DIR ?? '.'
const previewPort = Number(process.env.PREVIEW_PORT ?? 47301)
const devPort = Number(process.env.DEV_PORT ?? 47302)
const preview = `http://127.0.0.1:${previewPort}`
const dev = `http://127.0.0.1:${devPort}`

export default defineConfig({
  testDir: './e2e',
  snapshotPathTemplate: '{snapshotDir}/{testFilePath}/{arg}-{projectName}{ext}',
  snapshotDir: process.env.SNAPSHOT_DIR ?? './e2e/__screenshots__',
  workers: 1,
  reporter: [['list']],
  expect: { toHaveScreenshot: { maxDiffPixels: 0 } },
  use: {
    baseURL: preview,
    locale: 'en-US',
    timezoneId: 'UTC',
    colorScheme: 'light',
    viewport: { width: 1280, height: 900 },
  },
  projects: [
    { name: 'chromium', use: { ...devices['Desktop Chrome'], viewport: { width: 1280, height: 900 } }, testIgnore: /hmr/ },
    { name: 'webkit', use: { ...devices['Desktop Safari'], viewport: { width: 1280, height: 900 } }, testIgnore: /hmr/ },
    { name: 'hmr', use: { ...devices['Desktop Chrome'], baseURL: dev }, testMatch: /hmr/ },
  ],
  webServer: [
    { command: `bun run preview --host 127.0.0.1 --port ${previewPort} --strictPort`, cwd: appDir, url: preview, reuseExistingServer: false },
    { command: `bun run dev --host 127.0.0.1 --port ${devPort} --strictPort`, cwd: appDir, url: dev, reuseExistingServer: false },
  ],
})
