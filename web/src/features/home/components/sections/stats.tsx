import { useRef, useEffect, useCallback } from 'react'
import { useTranslation } from 'react-i18next'

interface CounterProps {
  end: number
  suffix?: string
  prefix?: string
  duration?: number
  decimals?: number
}

function Counter(props: CounterProps) {
  const { end, suffix = '', prefix = '', duration = 1600, decimals = 0 } = props
  const ref = useRef<HTMLSpanElement>(null)
  const startedRef = useRef(false)

  const formatValue = useCallback(
    (v: number) =>
      decimals > 0 ? v.toFixed(decimals) : Math.round(v).toLocaleString(),
    [decimals]
  )

  const animate = useCallback(() => {
    const el = ref.current
    if (!el) return
    const start = performance.now()
    const step = (now: number) => {
      const progress = Math.min((now - start) / duration, 1)
      const eased = 1 - Math.pow(1 - progress, 3)
      el.textContent = `${prefix}${formatValue(eased * end)}${suffix}`
      if (progress < 1) requestAnimationFrame(step)
    }
    requestAnimationFrame(step)
  }, [end, duration, prefix, suffix, formatValue])

  useEffect(() => {
    const el = ref.current
    if (!el) return

    const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
    if (mq.matches) {
      el.textContent = `${prefix}${formatValue(end)}${suffix}`
      return
    }

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (entry.isIntersecting && !startedRef.current) {
          startedRef.current = true
          animate()
          observer.unobserve(el)
        }
      },
      { threshold: 0.5 }
    )

    observer.observe(el)
    return () => observer.disconnect()
  }, [animate, end, prefix, suffix, formatValue])

  return (
    <span ref={ref} className='tabular-nums'>
      {prefix}0{suffix}
    </span>
  )
}

interface StatsProps {
  className?: string
}

interface StatItem {
  end: number
  suffix: string
  label: string
  decimals?: number
}

export function Stats(_props: StatsProps) {
  const { t } = useTranslation()

  // [LLM Hub BEGIN: 官网首页改版 Stats 数据更新] -- LLM Hub
  // 原上游代码:
  // const stats: StatItem[] = [
  //   { end: 50, suffix: '+', label: t('upstream services integrated') },
  //   { end: 100, suffix: '+', label: t('model billing support') },
  //   { end: 50, suffix: '+', label: t('compatible API routes') },
  //   { end: 10, suffix: '+', label: t('scheduling controls') },
  // ]
  const stats: StatItem[] = [
    { end: 100, suffix: '+', label: t('models available') },
    { end: 20, suffix: '+', label: t('model providers') },
    { end: 3, suffix: '', label: t('compatible protocols') },
    { end: 99.9, suffix: '%', label: t('service availability'), decimals: 1 },
  ]
  // [LLM Hub END: 官网首页改版 Stats 数据更新] -- LLM Hub

  return (
    <div className='relative z-10 px-5 sm:px-6'>
      <div className='app-panel mx-auto max-w-7xl px-5 py-8 sm:px-8 md:py-10'>
        <div className='divide-border grid grid-cols-2 gap-y-8 md:grid-cols-4 md:divide-x'>
          {stats.map((s) => (
            <div
              key={s.label}
              className='flex flex-col items-center px-3 text-center'
            >
              <span className='text-3xl font-semibold tracking-[-0.04em] md:text-4xl'>
                <Counter end={s.end} suffix={s.suffix} decimals={s.decimals} />
              </span>
              <span className='text-muted-foreground mt-1.5 text-xs'>
                {s.label}
              </span>
            </div>
          ))}
        </div>
      </div>
    </div>
  )
}
