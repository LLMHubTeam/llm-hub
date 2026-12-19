import { afterEach, beforeEach, expect, it, vi } from 'vitest'

const browserWindow = window

beforeEach(() => {
  vi.resetModules()
  vi.doMock('i18next', async (importOriginal) => {
    const actual = await importOriginal<typeof import('i18next')>()
    return { ...actual, default: actual.createInstance() }
  })
  localStorage.clear()
})

afterEach(() => {
  vi.doUnmock('i18next')
  vi.unstubAllGlobals()
  localStorage.clear()
})

it.each([
  ['www.llmhub.com.cn', undefined, 'zhCN', 'zh-CN'],
  ['api.omninodetech.com', undefined, 'en', 'en'],
  ['api.omninodetech.com', 'ja', 'ja', 'ja'],
])(
  'uses the domain default while preserving user language on %s',
  async (hostname, saved, expected, htmlLanguage) => {
    if (saved) localStorage.setItem('i18nextLng', saved)
    // The browser location is an external boundary; use the real detector and
    // i18next initialization to verify preference ordering and document language.
    vi.stubGlobal('window', {
      location: { hostname },
      localStorage: browserWindow.localStorage,
      navigator: browserWindow.navigator,
      document,
    })
    const { default: i18n } = await import('../config')
    expect(i18n.language).toBe(expected)
    expect(document.documentElement.lang).toBe(htmlLanguage)
    await i18n.changeLanguage('zhTW')
    expect(document.documentElement.lang).toBe('zh-TW')
  }
)
