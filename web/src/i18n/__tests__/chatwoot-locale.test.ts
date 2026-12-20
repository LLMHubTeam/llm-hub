import { expect, it } from 'vitest'

import { toChatwootLocale } from '../languages'

it.each([
  ['zhCN', 'zh_CN'],
  ['zhTW', 'zh_TW'],
  ['en', 'en'],
  ['fr', 'fr'],
  ['ru', 'ru'],
  ['ja', 'ja'],
  ['vi', 'vi'],
])('maps interface language %s to Chatwoot locale %s', (language, locale) => {
  expect(toChatwootLocale(language)).toBe(locale)
})

it.each([undefined, null, '', 'xx', 'not a language'])(
  'falls back to English for unsupported language %s',
  (language) => {
    expect(toChatwootLocale(language)).toBe('en')
  }
)
