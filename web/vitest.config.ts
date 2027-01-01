import path from 'node:path'
import { fileURLToPath } from 'node:url'

import { defineConfig } from 'vitest/config'

const __dirname = path.dirname(fileURLToPath(import.meta.url))

// These tests need globals provided by the Node process. In jsdom's VM,
// window cannot be replaced and crypto.subtle is unavailable.
const forkTests = [
  // The skipped-midnight regression changes TZ, which Node ignores in workers.
  'src/features/dashboard/lib/__tests__/charts.test.ts',
  'src/features/errors/__tests__/general-error.test.tsx',
  'src/features/task-plugins/__tests__/plugin-icon-file.test.ts',
  // [LLM Hub BEGIN: 替换 window、location 的本地测试] -- LLM Hub
  'src/i18n/__tests__/site-language.test.ts',
  'src/lib/__tests__/seo.test.ts',
  // [LLM Hub END: 替换 window、location 的本地测试] -- LLM Hub
]

export default defineConfig({
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  test: {
    environment: 'jsdom',
    server: {
      deps: { inline: [/@lobehub\//, /antd-style/] },
    },
    setupFiles: ['./src/test-setup.ts'],
    // Several heavy jsdom suites (channel-configuration, visual-billing-editor)
    // legitimately take >5s per test on contended CI runners; the vitest
    // default of 5000ms fails whichever of them crosses the line first. The
    // heaviest test measures ~3.2s uncontended, so 20s keeps headroom for the
    // ~4x slowdown observed on shared runners.
    testTimeout: 20000,
    clearMocks: true,
    restoreMocks: true,
    projects: [
      {
        extends: true,
        test: {
          name: 'dom',
          // Reuse jsdom across files, with a fresh window and VM per file.
          pool: 'vmThreads',
          include: [
            'src/**/*.{test,spec}.{ts,tsx}',
            'scripts/oxlint/__tests__/*.test.ts',
          ],
          exclude: forkTests,
        },
      },
      {
        extends: true,
        test: { name: 'forks', pool: 'forks', include: forkTests },
      },
    ],
  },
})
