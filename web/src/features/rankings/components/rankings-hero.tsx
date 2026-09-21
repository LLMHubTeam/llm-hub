import { useTranslation } from 'react-i18next'

import { cn } from '@/lib/utils'

import type { RankingPeriod } from '../types'

const PERIODS: { id: RankingPeriod; labelKey: string }[] = [
  { id: 'today', labelKey: 'Today' },
  { id: 'week', labelKey: 'Week' },
  { id: 'month', labelKey: 'Month' },
  { id: 'year', labelKey: 'Year' },
]

type RankingsHeroProps = {
  period: RankingPeriod
  onPeriodChange: (period: RankingPeriod) => void
}

/**
 * Hero strip for the rankings page. Intentionally minimal — title +
 * subtitle + period tabs only.
 */
export function RankingsHero(props: RankingsHeroProps) {
  const { t } = useTranslation()

  return (
    <section className='bg-card/72 grid overflow-hidden rounded-[2rem] border shadow-sm backdrop-blur-xl lg:grid-cols-[minmax(0,1fr)_21rem]'>
      <div className='flex min-h-72 flex-col justify-end p-7 sm:p-10 lg:p-12'>
        <p className='text-primary mb-4 text-xs font-semibold tracking-[0.18em] uppercase'>
          {t('LLM Leaderboard')}
        </p>
        <h1 className='text-[clamp(3rem,7vw,6rem)] leading-[0.9] font-semibold tracking-[-0.065em]'>
          {t('Rankings')}
        </h1>
        <p className='text-muted-foreground mt-5 max-w-2xl text-sm leading-relaxed'>
          {t(
            'Discover the most-used models and rising vendors on the platform, updated from live usage data.'
          )}
        </p>
      </div>
      <div
        role='tablist'
        aria-label={t('Period')}
        className='bg-primary/[0.045] flex flex-col justify-end gap-1 border-t p-6 lg:border-t-0 lg:border-l lg:p-8'
      >
        {PERIODS.map((p) => {
          const isActive = props.period === p.id
          return (
            <button
              key={p.id}
              role='tab'
              type='button'
              aria-selected={isActive}
              onClick={() => props.onPeriodChange(p.id)}
              className={cn(
                'focus-visible:ring-ring/40 flex w-full items-center justify-between rounded-xl px-4 py-3 text-left text-sm font-medium transition-colors focus-visible:ring-2 focus-visible:outline-none',
                isActive
                  ? 'bg-background text-foreground shadow-sm'
                  : 'text-muted-foreground hover:bg-background/60 hover:text-foreground'
              )}
            >
              {t(p.labelKey)}
              <span className='font-mono text-xs tabular-nums'>
                {String(PERIODS.indexOf(p) + 1).padStart(2, '0')}
              </span>
            </button>
          )
        })}
      </div>
    </section>
  )
}
