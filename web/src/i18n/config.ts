import i18n from 'i18next'
import LanguageDetector from 'i18next-browser-languagedetector'
import { initReactI18next } from 'react-i18next'

import { getSEOSite } from '@/lib/seo' // -- LLM Hub

// 原上游代码: import { convertDetectedLanguage } from './languages' -- LLM Hub
import { convertDetectedLanguage, toIntlLocale } from './languages' // -- LLM Hub
import en from './locales/en.json'
import fr from './locales/fr.json'
import ja from './locales/ja.json'
import ru from './locales/ru.json'
import vi from './locales/vi.json'
import zhTW from './locales/zh-TW.json'
import zhCN from './locales/zh.json'

export const resources = {
  en,
  zhCN,
  fr,
  ru,
  ja,
  vi,
  zhTW,
} as const

// [LLM Hub BEGIN: 按站点域名选择界面语言并同步 html lang] -- LLM Hub
const languageDetector = new LanguageDetector()
languageDetector.addDetector({
  name: 'site',
  lookup() {
    const site = getSEOSite(window.location.hostname)
    return site.recognised ? site.interfaceLanguage : undefined
  },
})

i18n.on('languageChanged', (language) => {
  document.documentElement.lang =
    toIntlLocale(language) ?? getSEOSite(window.location.hostname).language
})
// [LLM Hub END: 按站点域名选择界面语言并同步 html lang] -- LLM Hub

i18n
  // 原上游代码: .use(LanguageDetector) -- LLM Hub
  .use(languageDetector) // -- LLM Hub
  .use(initReactI18next)
  .init({
    resources,
    fallbackLng: 'en',
    supportedLngs: ['en', 'zhCN', 'fr', 'ru', 'ja', 'vi', 'zhTW'],
    load: 'currentOnly',
    nsSeparator: false, // Allow literal colons in keys (e.g., URLs, labels)
    debug: import.meta.env.DEV,
    interpolation: {
      escapeValue: false, // not needed for react as it escapes by default
    },
    detection: {
      // 原上游代码: order: ['localStorage', 'navigator'], -- LLM Hub
      order: ['localStorage', 'site', 'navigator'], // -- LLM Hub
      caches: ['localStorage'],
      // Browsers report `zh-CN`/`zh-TW`/`zh`; map them onto our `zhCN`/`zhTW`
      // codes (non-Chinese codes pass through for normal supportedLngs matching).
      convertDetectedLanguage,
    },
  })

export default i18n
