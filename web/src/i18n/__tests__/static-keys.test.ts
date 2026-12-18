import { describe, expect, it } from 'vitest'

import en from '../locales/en.json'
import fr from '../locales/fr.json'
import ja from '../locales/ja.json'
import ru from '../locales/ru.json'
import vi from '../locales/vi.json'
import zhTW from '../locales/zh-TW.json'
import zhCN from '../locales/zh.json'
import { STATIC_I18N_KEYS } from '../static-keys'

const LOCALES = { en, fr, ja, ru, vi, 'zh-TW': zhTW, zh: zhCN }

// Static keys are passed to t() at runtime, often as server messages, so the
// extractor cannot catch a missing translation; each locale must carry them.
describe('static i18n keys', () => {
  it.each(Object.entries(LOCALES))(
    'are all translated in %s',
    (_language, locale) => {
      const translations: Record<string, string> = locale.translation
      const missing = STATIC_I18N_KEYS.filter((key) => !translations[key])
      expect(missing).toEqual([])
    }
  )
})
