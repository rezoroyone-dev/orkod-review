import { createI18n } from 'vue-i18n'

// Dynamically load locales
const messages = Object.fromEntries(
  Object.entries(
    import.meta.glob<{ default: any }>('../locales/*.json', { eager: true })
  ).map(([key, value]) => {
    const locale = key.match(/([A-Za-z0-9-_]+)\.json$/i)?.[1] ?? 'en'
    return [locale, value.default]
  })
)

export default createI18n({
  legacy: false, // use composition api
  locale: import.meta.env.VUE_APP_I18N_LOCALE || 'en',
  fallbackLocale: import.meta.env.VUE_APP_I18N_FALLBACK_LOCALE || 'en',
  messages,
  silentTranslationWarn: import.meta.env.PROD,
})