import { readFile, writeFile } from 'node:fs/promises'
import path from 'node:path'
import { expect, test } from '@playwright/test'

const appDir = process.env.APP_DIR ?? '.'

async function edit(file: string, from: string, to: string) {
  const full = path.join(appDir, file)
  const original = await readFile(full, 'utf8')
  if (!original.includes(from)) throw new Error(`${from} not found in ${file}`)
  await writeFile(full, original.replace(from, to))
  return () => writeFile(full, original)
}

test('edits hot-reload without a full page load', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toBeVisible()
  await page.evaluate(() => ((window as unknown as { marker: number }).marker = 1))

  const restoreRoute = await edit('src/routes/index.tsx', 'Every address, resolved to a point.', 'Hot reloaded route.')
  try {
    await expect(page.getByRole('heading', { level: 1 })).toHaveText('Hot reloaded route.')
  } finally {
    await restoreRoute()
  }
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Every address, resolved to a point.')

  const restoreComponent = await edit('src/components/theme-toggle.tsx', 'Toggle theme', 'Hot reloaded toggle')
  try {
    await expect(page.getByRole('button', { name: 'Hot reloaded toggle' })).toBeVisible()
  } finally {
    await restoreComponent()
  }
  await expect(page.getByRole('button', { name: 'Toggle theme' })).toBeVisible()

  expect(await page.evaluate(() => (window as unknown as { marker?: number }).marker)).toBe(1)
})
