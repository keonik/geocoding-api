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
let lucideImports = 0
let namedImports = 0
for (const file of readdirSync('src', { recursive: true, encoding: 'utf8' })) {
  if (!/\.tsx?$/.test(file)) continue
  const source = readFileSync(path.join('src', file), 'utf8')
  lucideImports += source.match(/from\s*['"]lucide-react[^'"]*['"]/g)?.length ?? 0
  for (const [, specifiers] of source.matchAll(/import\s*\{([^}]*)\}\s*from\s*['"]lucide-react['"]/g)) {
    namedImports++
    for (const name of specifiers.split(',').map((n) => n.trim()).filter(Boolean)) icons.add(name)
  }
}

test('every lucide import is a named import this spec can read', () => {
  expect(icons.size).toBeGreaterThan(0)
  expect(namedImports).toBe(lucideImports)
})

for (const name of [...icons].sort()) {
  test(`icon ${name}`, async ({ page }) => {
    expect(lucide[name], `lucide-react has no ${name}`).toBeDefined()
    const svgs = [16, 48].map((size) => renderToStaticMarkup(createElement(lucide[name], { size })))
    for (const svg of svgs) expect(svg).toContain('aria-hidden="true"')
    await page.setContent(`<body style="margin:0;background:#fff;color:#000"><span id="icons" style="display:inline-flex;gap:8px;align-items:center">${svgs.join('')}</span></body>`)
    await expect(page.locator('#icons')).toHaveScreenshot(`icon-${name}.png`)
  })
}
