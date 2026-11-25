import { useI18n } from 'vue-i18n'

/**
 * Locale-aware date/time/number/currency formatting.
 *
 * Every helper reads the active i18n locale, so a visitor who switches to
 * Arabic or Indonesian sees dates, numbers and currency in the conventions of
 * that language (RTL layout is handled separately by CSS). The helpers are
 * safe to call outside a component setup context: they fall back to 'en' when
 * no i18n instance is available (e.g. unit tests).
 */

function activeLocale(): string {
  try {
    const { locale } = useI18n()
    const value = typeof locale === 'string' ? locale : locale.value
    return value || 'en'
  } catch {
    return 'en'
  }
}

/**
 * Format a Date or ISO string as a human-readable date string.
 *
 * @param value   Date instance, ISO string, or epoch number
 * @param options Intl.DateTimeFormatOptions; defaults to a short date +
 *                short time suitable for audit logs and message lists
 */
export function formatDate(
  value: Date | string | number | null | undefined,
  options?: Intl.DateTimeFormatOptions,
): string {
  if (value === null || value === undefined) return ''
  const date = value instanceof Date ? value : new Date(value)
  if (Number.isNaN(date.getTime())) return ''
  const locale = activeLocale()
  const defaultOptions: Intl.DateTimeFormatOptions = {
    year: 'numeric',
    month: 'short',
    day: 'numeric',
    hour: '2-digit',
    minute: '2-digit',
  }
  return new Intl.DateTimeFormat(locale, options ?? defaultOptions).format(date)
}

/**
 * Format a date as a calendar-style string (day + month name + year), used by
 * scheduler views and event cards.
 */
export function formatDateLong(value: Date | string | number): string {
  return formatDate(value, {
    year: 'numeric',
    month: 'long',
    day: 'numeric',
  })
}

/**
 * Format a number with locale-aware grouping and decimal separators.
 */
export function formatNumber(value: number, options?: Intl.NumberFormatOptions): string {
  if (typeof value !== 'number' || Number.isNaN(value)) return ''
  return new Intl.NumberFormat(activeLocale(), options).format(value)
}

/**
 * Format a currency value. The default currency is MAD (Moroccan Dirham),
 * which is what the billing and dashboard components already display.
 */
export function formatCurrency(value: number, currencyCode = 'MAD'): string {
  if (typeof value !== 'number' || Number.isNaN(value)) return ''
  return new Intl.NumberFormat(activeLocale(), {
    style: 'currency',
    currency: currencyCode,
  }).format(value)
}