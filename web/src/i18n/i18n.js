import i18n from 'i18next';
import {initReactI18next} from 'react-i18next';
import LanguageDetector from 'i18next-browser-languagedetector';

import enTranslation from './locales/en.json';
import frTranslation from './locales/fr.json';
import zhTranslation from './locales/zh.json';
import ruTranslation from './locales/ru.json';
// 添加日语导入
import jaTranslation from './locales/ja.json';

i18n
    .use(LanguageDetector)
    .use(initReactI18next)
    .init({
        load: 'languageOnly',
        resources: {
            en: {
                translation: enTranslation,
            },
            zh: {
                translation: zhTranslation,
            },
            fr: {
                translation: frTranslation,
            },
            // 添加俄语资源配置
            ru: {
                translation: ruTranslation,
            },
            // 添加日语资源配置
            ja: {
                translation: jaTranslation,
            },
        },
        fallbackLng: 'zh',
        interpolation: {
            escapeValue: false,
        },
    });

export default i18n;
