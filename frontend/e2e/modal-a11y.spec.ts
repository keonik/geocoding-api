import { expect, test, type Locator } from '@playwright/test'
import { mockAPI, signInAsAdmin } from './mock-api'

// Radix 1.3.2 / 2.2.2 / 2.4.2 replaced the aria-hidden package that hides the page behind a modal overlay.
test.beforeEach(async ({ page }) => {
  await mockAPI(page)
})

// Role locators skip aria-hidden subtrees, so the trigger drops out of the accessibility tree while the overlay is open.
async function expectHidesPage(trigger: Locator, overlay: Locator) {
  await expect(overlay).toBeVisible()
  await expect(trigger).toHaveCount(0)
}

async function expectRestoresPage(trigger: Locator, overlay: Locator) {
  await expect(overlay).toBeHidden()
  await expect(trigger).toBeVisible()
}

test('theme menu hides the page while open', async ({ page }) => {
  await page.goto('/')
  const trigger = page.getByRole('button', { name: 'Toggle theme' })
  await trigger.click()
  const menu = page.getByRole('menu')
  await expectHidesPage(trigger, menu)
  await page.keyboard.press('Escape')
  await expectRestoresPage(trigger, menu)
})

test.describe('data manager', () => {
  test.beforeEach(async ({ page }) => {
    await signInAsAdmin(page)
    await page.goto('/data-manager')
  })

  test('status select hides the page while open', async ({ page }) => {
    const trigger = page.getByRole('combobox')
    await trigger.click()
    const listbox = page.getByRole('listbox')
    await expectHidesPage(trigger, listbox)
    await page.keyboard.press('Escape')
    await expectRestoresPage(trigger, listbox)
  })

  test('upload dialog is labelled, hides the page and closes on an overlay click', async ({ page }) => {
    const trigger = page.getByRole('button', { name: 'Single Upload' })
    await trigger.click()
    const dialog = page.getByRole('dialog', { name: 'Upload Dataset' })
    await expectHidesPage(trigger, dialog)
    const described = await dialog.getAttribute('aria-describedby')
    expect(await page.locator(`[id="${described}"]`).textContent()).toBeTruthy()

    // Before dismissable-layer 1.2.2 a modal layer could ignore clicks on its first frame.
    await expect(async () => {
      await page.mouse.click(10, 10)
      await expect(dialog).toBeHidden({ timeout: 1000 })
    }).toPass()
    await expectRestoresPage(trigger, dialog)
  })
})
