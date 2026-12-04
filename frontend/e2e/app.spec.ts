import { expect, test } from '@playwright/test'
import { mockAPI, signInAsAdmin } from './mock-api'

test.beforeEach(async ({ page }) => {
  await mockAPI(page)
})

test('home page renders', async ({ page }) => {
  await page.goto('/')
  await expect(page.getByRole('heading', { level: 1 })).toHaveText('Every address, resolved to a point.')
  await expect(page).toHaveScreenshot('home.png', { fullPage: true })
})

test('router navigates to sign in', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('link', { name: 'Sign in' }).first().click()
  await expect(page).toHaveURL(/\/auth\/signin$/)
  await expect(page.getByRole('heading', { name: 'Sign in' })).toBeVisible()
  await expect(page).toHaveScreenshot('signin.png', { fullPage: true })
})

test('theme menu switches to dark', async ({ page }) => {
  await page.goto('/')
  await page.getByRole('button', { name: 'Toggle theme' }).click()
  const menu = page.getByRole('menu')
  await expect(menu).toBeVisible()
  await expect(menu).toHaveScreenshot('theme-menu.png')
  await menu.getByRole('menuitem', { name: 'Dark' }).click()
  await expect(menu).toBeHidden()
  await expect(page.locator('html')).toHaveClass(/dark/)
})

test('sign-up page renders', async ({ page }) => {
  await page.goto('/auth/signup')
  await expect(page.getByRole('button', { name: /sign up|create account/i })).toBeVisible()
  // Vite 8's Lightning CSS turns the logo gradient's oklch() into hex/lab() fallbacks: at most 1/255 per channel.
  await expect(page).toHaveScreenshot('signup.png', { fullPage: true, threshold: 0.01 })
})

test.describe('signed-in pages', () => {
  test.beforeEach(async ({ page }) => {
    await signInAsAdmin(page)
  })

  test('keys page renders', async ({ page }) => {
    await page.goto('/keys')
    await expect(page.getByText('geo_abcd…').first()).toBeVisible()
    await expect(page).toHaveScreenshot('keys.png', { fullPage: true })
  })

  test('dashboard redirects to usage, which renders', async ({ page }) => {
    await page.goto('/dashboard')
    await expect(page).toHaveURL(/\/usage$/)
    await expect(page.getByRole('heading', { name: 'Calls per day' })).toBeVisible()
    await expect(page.getByRole('cell', { name: '/api/v1/search' })).toBeVisible()
    await expect(page).toHaveScreenshot('usage.png', { fullPage: true })
  })

  test('playground renders', async ({ page }) => {
    await page.goto('/playground')
    await expect(page.getByPlaceholder('43215', { exact: true })).toBeVisible()
    await expect(page).toHaveScreenshot('playground.png', { fullPage: true })
  })
})

test.describe('admin', () => {
  test.beforeEach(async ({ page }) => {
    await signInAsAdmin(page)
  })

  test('users and API keys tabs render', async ({ page }) => {
    await page.goto('/admin')
    await expect(page.getByRole('cell', { name: 'user@example.com' })).toBeVisible()
    await expect(page).toHaveScreenshot('admin-users.png', { fullPage: true })
    await page.getByRole('tab', { name: 'API Keys' }).click()
    await expect(page.getByRole('tabpanel')).toContainText('geo_abcd')
    await expect(page.getByRole('tablist')).toHaveScreenshot('admin-tablist.png', { mask: [page.getByRole('tablist').locator('svg')] })
    await expect(page.getByRole('tabpanel')).toHaveScreenshot('admin-api-keys.png')
  })

  // lucide 1.x redrew the key icon, so tab icons are masked to keep the rest pixel-exact against main.
  test('a clicked tab shows no focus ring, a keyboard-focused one does', async ({ page }) => {
    await page.goto('/admin')
    const ring = (name: string) =>
      page.getByRole('tab', { name }).evaluate((el) => el.matches(':focus-visible'))
    await page.getByRole('tab', { name: 'Analytics' }).click()
    await expect(page.getByRole('tab', { name: 'Analytics' })).toBeFocused()
    expect(await ring('Analytics')).toBe(false)
    await expect(page.getByRole('tablist')).toHaveScreenshot('admin-tablist-clicked.png', { mask: [page.getByRole('tablist').locator('svg')] })

    await page.keyboard.press('ArrowLeft')
    await expect(page.getByRole('tab', { name: 'API Keys' })).toBeFocused()
    expect(await ring('API Keys')).toBe(true)
  })

  // sonner 2.0.8 keeps toasts raised just before <Toaster> remounts; main's 2.0.7 dropped this one.
  test('deactivating a user shows a success toast', async ({ page }) => {
    test.fail(process.env.E2E_TARGET === 'main', 'sonner 2.0.7 drops toasts raised just before the admin page reloads')
    await page.goto('/admin')
    const row = page.getByRole('row').filter({ hasText: 'admin@example.com' })
    page.once('dialog', (dialog) => dialog.accept())
    const request = page.waitForRequest((r) => r.method() === 'PUT' && r.url().endsWith('/api/v1/admin/users/1/status'))
    await row.getByRole('button', { name: 'Deactivate' }).click()
    expect((await request).postDataJSON()).toEqual({ is_active: false })
    await expect(page.locator('[data-sonner-toast]')).toHaveText('User status updated successfully')
  })

  test('analytics charts render', async ({ page }) => {
    await page.goto('/admin')
    await page.getByRole('tab', { name: 'Analytics' }).click()
    const panel = page.getByRole('tabpanel')
    await expect(panel.locator('.recharts-line')).toHaveCount(2)
    await expect(panel.locator('.recharts-bar-rectangle')).toHaveCount(6)
    await expect(panel.locator('.recharts-pie-sector')).toHaveCount(2)
    // A 95/5 split of an 80px pie centred at (558, 150) puts the boundary 18° below the start.
    const [bx, by] = [558 + 80 * Math.cos(Math.PI / 10), 150 + 80 * Math.sin(Math.PI / 10)].map((n) => n.toFixed(3))
    await expect
      .poll(() =>
        panel.locator('.recharts-pie-sector path').evaluateAll((els) =>
          els.map((e) => (e.getAttribute('d') ?? '').match(/-?\d+(\.\d+)?/g)!.map((n) => Number(n).toFixed(3))),
        ),
      )
      .toEqual([
        ['638.000', '150.000', '80.000', '80.000', '0.000', '1.000', '0.000', bx, by, '558.000', '150.000'],
        [bx, by, '80.000', '80.000', '0.000', '0.000', '0.000', '638.000', '150.000', '558.000', '150.000'],
      ])
    await expect(panel.getByText('Success: 95%')).toBeVisible()
    await expect(panel.getByText('Errors: 5%')).toBeVisible()
    await expect(panel).toHaveScreenshot('analytics.png')

    const charts = panel.locator('.recharts-wrapper')
    const tooltips = panel.locator('.recharts-tooltip-wrapper')
    await charts.nth(0).hover({ position: { x: 300, y: 150 } })
    await expect(tooltips.nth(0)).toContainText('Total Calls')
    await charts.nth(1).locator('.recharts-bar-rectangle').first().hover()
    await expect(tooltips.nth(1)).toContainText('Total Calls : 2400')
    await expect(tooltips.nth(1).locator('.recharts-default-tooltip')).toHaveScreenshot('bar-tooltip.png')
    await charts.nth(2).locator('.recharts-bar-rectangle').nth(1).hover()
    await expect(tooltips.nth(2)).toContainText('Avg Time (ms) : 55')
    await charts.nth(3).locator('.recharts-pie-sector').nth(1).hover()
    await expect(tooltips.nth(3)).toContainText('Errors : 250')
    await expect(tooltips.nth(3).locator('.recharts-default-tooltip')).toHaveScreenshot('pie-tooltip.png')
  })

  test('data manager filters by status', async ({ page }) => {
    await page.goto('/data-manager')
    const rows = page.locator('tbody tr')
    await expect(rows).toHaveCount(4)
    await expect(page).toHaveScreenshot('data-manager.png', { fullPage: true })
    await page.getByRole('combobox').click()
    const listbox = page.getByRole('listbox')
    await expect(listbox).toBeVisible()
    await expect(listbox).toHaveScreenshot('status-select.png')
    await listbox.getByRole('option', { name: 'Completed' }).click()
    await expect(listbox).toBeHidden()
    await expect(page.getByRole('combobox')).toHaveText('Completed')
    await expect(rows).toHaveCount(1)
    await expect(rows.first()).toContainText('Adams County')
  })

  test('reprocessing a failed dataset shows a success toast', async ({ page }) => {
    await page.goto('/data-manager')
    const row = page.locator('tbody tr').filter({ hasText: 'Brown County' })
    const request = page.waitForRequest((r) => r.method() === 'POST' && r.url().endsWith('/api/v1/admin/datasets/2/reprocess'))
    await row.locator('button:has(svg.lucide-refresh-cw)').click()
    await request
    const toast = page.locator('[data-sonner-toast]')
    await expect(toast).toHaveText('Reprocessing started')
    await expect(toast).toHaveScreenshot('success-toast.png')
  })

  test('upload dialogs open, validate and close', async ({ page }) => {
    await page.goto('/data-manager')
    await page.getByRole('button', { name: 'Single Upload' }).click()
    const dialog = page.getByRole('dialog')
    await expect(dialog).toBeVisible()
    await expect(dialog.getByRole('heading', { name: 'Upload Dataset' })).toBeVisible()
    await expect(dialog).toHaveScreenshot('upload-dialog.png')
    for (let i = 0; i < 12; i++) {
      await expect(dialog.locator(':focus')).toHaveCount(1)
      await page.keyboard.press('Tab')
    }

    await dialog.getByRole('button', { name: 'Upload', exact: true }).click()
    const toast = page.locator('[data-sonner-toast]')
    await expect(toast).toHaveText('Please fill in all fields and select a file')
    await expect(toast).toHaveScreenshot('toast.png')

    await page.keyboard.press('Escape')
    await expect(dialog).toBeHidden()

    await page.getByRole('button', { name: 'Bulk Upload' }).click()
    const bulk = page.getByRole('dialog')
    await expect(bulk).toBeVisible()
    await expect(bulk).toHaveScreenshot('bulk-upload-dialog.png')
    await bulk.getByRole('button', { name: 'Close' }).click()
    await expect(bulk).toBeHidden()
  })
})
