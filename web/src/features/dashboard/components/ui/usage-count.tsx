import { useTranslation } from 'react-i18next'

import { formatUsageCount } from '@/features/dashboard/lib/stats'
import { toIntlLocale } from '@/i18n/languages'
import { formatNumber } from '@/lib/format'

export function UsageCount(props: { value: number }) {
  const { i18n } = useTranslation()
  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const display = formatUsageCount(props.value, locale)
  const full = formatNumber(props.value, locale)
  if (display === full) return display
  return <span title={full}>{display}</span>
}
