import { readFileSync } from 'node:fs'
import { resolve } from 'node:path'

import { expect, it } from 'vitest'

const stylesheet = readFileSync(
  resolve(process.cwd(), 'src/styles/theme.css'),
  'utf8'
)
const rootTheme = stylesheet.match(/^:root \{([\s\S]*?)^\}/m)?.[1]

it('uses the approved brand palette for every page in the default theme', () => {
  expect(rootTheme).toBeDefined()
  expect(rootTheme).toContain('--brand-dark: #112f29;')
  expect(rootTheme).toContain('--brand: #315a4d;')
  expect(rootTheme).toContain('--brand-light: #a6edb2;')
  expect(rootTheme).toContain('--page: #f8faf6;')
  expect(rootTheme).toContain('--surface: #ffffff;')
  expect(rootTheme).toContain('--text: #162622;')
  expect(rootTheme).toContain('--text-muted: #5d6b63;')
  expect(rootTheme).toContain('--border: #dee7df;')
  expect(rootTheme).toContain('--focus: #7bbb8c;')
  expect(rootTheme).toContain('--primary: var(--brand);')
  expect(rootTheme).toContain('--sidebar: #edf4ed;')
  expect(rootTheme).toContain('--app-header-height: 4rem;')
})
