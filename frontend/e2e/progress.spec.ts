import { expect, test, type Route } from '@playwright/test'
import { mockAPI, signInAsAdmin } from './mock-api'

test('bulk upload reports overall progress per file', async ({ page }) => {
  await mockAPI(page)
  await signInAsAdmin(page)
  const held: Route[] = []
  await page.route('**/api/v1/admin/datasets/upload', (route) => {
    held.push(route)
  })
  const release = () => held.shift()!.fulfill({ json: { success: true, data: { id: 9 } } })

  await page.goto('/data-manager')
  await page.getByRole('button', { name: 'Bulk Upload' }).click()
  const dialog = page.getByRole('dialog')
  await dialog.getByLabel('State Code').fill('oh')
  await dialog.locator('#bulk-files').setInputFiles(
    ['adams', 'brown'].map((name) => ({ name: `${name}.geojson`, mimeType: 'application/geo+json', buffer: Buffer.from('{}') })),
  )
  await dialog.getByRole('button', { name: 'Upload 2 Files' }).click()

  const overall = dialog.getByRole('progressbar').first()
  await expect.poll(() => held.length).toBe(1)
  // src/components/ui/progress.tsx draws the value itself and leaves Radix indeterminate.
  await expect(overall).toHaveAttribute('data-state', 'indeterminate')
  await expect(overall).toHaveAttribute('aria-valuemax', '100')
  await expect(overall.locator('div')).toHaveAttribute('style', /translateX\(-100%\)/)
  await expect(dialog.getByText('1 / 2 files')).toBeVisible()

  await release()
  await expect.poll(() => held.length).toBe(1)
  await expect(dialog.getByText('2 / 2 files')).toBeVisible()
  await expect(overall.locator('div')).toHaveAttribute('style', /translateX\(-50%\)/)

  await release()
  await expect(page.locator('[data-sonner-toast]')).toHaveText('All 2 files uploaded successfully!')
  await expect(dialog.getByRole('progressbar')).toHaveCount(0)
  // The disabled Upload button must not leave focus on <body>.
  expect(await page.evaluate(() => document.activeElement?.getAttribute('role'))).toBe('dialog')
})
