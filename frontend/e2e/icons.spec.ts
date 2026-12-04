import { readdirSync, readFileSync } from 'node:fs'
import { createRequire } from 'node:module'
import path from 'node:path'
import { expect, test } from '@playwright/test'
import type { LucideIcon } from 'lucide-react'

// Every icon this checkout imports, drawn with APP_DIR's lucide-react, so main's run records the baseline.
const fromApp = createRequire(path.resolve(process.env.APP_DIR ?? '.', 'package.json'))
const { createElement } = fromApp('react')
const { renderToStaticMarkup } = fromApp('react-dom/server')
const lucide: Record<string, LucideIcon> = fromApp('lucide-react')

const icons = new Set<string>()
for (const file of readdirSync('src', { recursive: true, encoding: 'utf8' })) {
  if (!/\.tsx?$/.test(file)) continue
  for (const [, names] of readFileSync(path.join('src', file), 'utf8').matchAll(/import\s*\{([^}]*)\}\s*from\s*['"]lucide-react['"]/g)) {
    for (const name of names.split(',').map((n) => n.trim()).filter(Boolean)) icons.add(name)
  }
}

test('the app imports lucide icons', () => {
  expect(icons.size).toBeGreaterThan(0)
})

for (const name of [...icons].sort()) {
  test(`icon ${name}`, async ({ page }) => {
    expect(lucide[name], `lucide-react has no ${name}`).toBeDefined()
    const svg = renderToStaticMarkup(createElement(lucide[name], { size: 48 }))
    expect(svg).toContain('aria-hidden="true"')
    await page.setContent(`<body style="margin:0;background:#fff;color:#000">${svg}</body>`)
    await expect(page.locator('svg')).toHaveScreenshot(`icon-${name}.png`)
  })
}
