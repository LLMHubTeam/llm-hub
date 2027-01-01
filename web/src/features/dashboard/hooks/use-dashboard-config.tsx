import { useQuery } from '@tanstack/react-query'
import {
  Coins,
  Download,
  Hash,
  Layers,
  Percent,
  Upload,
  type LucideIcon,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import type { IconBadgeTone } from '@/components/ui/icon-badge'
import { getDashboardPerfMetricsSummary } from '@/features/performance-metrics/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { AnalyticsMetric } from '../types'

export function useUsageMetrics(): Record<
  AnalyticsMetric,
  {
    title: string
    icon: LucideIcon
    tone: IconBadgeTone
  }
> {
  const { t } = useTranslation()
  return {
    quota: { title: t('Total consumed'), icon: Coins, tone: 'success' },
    requests: { title: t('Requests'), icon: Hash, tone: 'info' },
    tokens: { title: t('Tokens'), icon: Layers, tone: 'chart-4' },
    cacheRead: { title: t('Cache Read'), icon: Download, tone: 'chart-3' },
    cacheWrite: { title: t('Cache Write'), icon: Upload, tone: 'chart-5' },
    cacheRate: { title: t('Cache rate'), icon: Percent, tone: 'info' },
  }
}

const PERFORMANCE_WINDOW_HOURS = 24
const TOP_MODEL_LIMIT = 6

export function useDashboardPerformance() {
  const query = useQuery({
    queryKey: ['dashboard-perf-metrics-summary', PERFORMANCE_WINDOW_HOURS],
    queryFn: async () =>
      requireServerSuccess(
        await getDashboardPerfMetricsSummary(PERFORMANCE_WINDOW_HOURS)
      ),
    staleTime: 60_000,
    retry: false,
  })
  return {
    query,
    summary: query.data?.data.summary,
    topModels: query.data?.data.models?.slice(0, TOP_MODEL_LIMIT) ?? [],
  }
}
