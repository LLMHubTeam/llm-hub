// [LLM Hub BEGIN: 官网首页改版 ApiKeyCard 组件] -- LLM Hub
import {
  Anthropic,
  DeepSeek,
  Gemini,
  Grok,
  Moonshot,
  OpenAI,
  Qwen,
} from '@lobehub/icons'
import { Activity, ArrowUpRight } from 'lucide-react'
import { useEffect, useRef, useState, type ComponentType } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import { Badge } from '@/components/ui/badge'
import { cn } from '@/lib/utils'

interface ApiKeyCardProps {
  className?: string
}

interface BrandLogo {
  name: string
  // Color subcomponent renders the brand-colored mark
  Logo: ComponentType<{ size?: number }>
}

// Brand marks shown in the "works with everything" row.
const LOGOS: BrandLogo[] = [
  { name: 'OpenAI', Logo: OpenAI },
  { name: 'Claude', Logo: Anthropic },
  { name: 'Gemini', Logo: Gemini.Color },
  { name: 'DeepSeek', Logo: DeepSeek.Color },
  { name: 'Qwen', Logo: Qwen.Color },
  { name: 'Kimi', Logo: Moonshot },
  { name: 'Grok', Logo: Grok },
]

const DISPLAY_KEY = 'sk-••••••••••••••••••••••••'

// Balance counts up once when the card scrolls into view.
function useCountUp(target: number, decimals = 2) {
  const [value, setValue] = useState(0)
  const ref = useRef<HTMLSpanElement>(null)
  const started = useRef(false)

  useEffect(() => {
    const el = ref.current
    if (!el) return

    const mq = window.matchMedia('(prefers-reduced-motion: reduce)')
    if (mq.matches) {
      setValue(target)
      return
    }

    const observer = new IntersectionObserver(
      ([entry]) => {
        if (!entry.isIntersecting || started.current) return
        started.current = true
        const start = performance.now()
        const duration = 1200
        const tick = (now: number) => {
          const p = Math.min((now - start) / duration, 1)
          const eased = 1 - Math.pow(1 - p, 3)
          setValue(eased * target)
          if (p < 1) requestAnimationFrame(tick)
        }
        requestAnimationFrame(tick)
        observer.disconnect()
      },
      { threshold: 0.5 }
    )
    observer.observe(el)
    return () => observer.disconnect()
  }, [target])

  return {
    ref,
    text: value.toLocaleString('en-US', {
      minimumFractionDigits: decimals,
      maximumFractionDigits: decimals,
    }),
  }
}

export function ApiKeyCard(props: ApiKeyCardProps) {
  const { t } = useTranslation()
  const balance = useCountUp(128.5)

  return (
    <div className={cn('w-full max-w-md lg:max-w-lg', props.className)}>
      <div className={cn('app-panel relative overflow-hidden p-5 sm:p-7')}>
        {/* Ambient gradient glow */}
        <div
          aria-hidden
          className='bg-primary/16 pointer-events-none absolute -top-20 -right-16 size-56 rounded-full blur-3xl'
        />

        {/* Header: account + status */}
        <div className='relative flex items-center justify-between'>
          <Badge variant='secondary' className='gap-1.5'>
            <Activity className='text-success size-3' aria-hidden='true' />
            {t('Account active')}
          </Badge>
          <span className='text-muted-foreground text-xs font-medium'>
            {t('Pay as you go')}
          </span>
        </div>

        {/* Balance */}
        <div className='relative mt-5'>
          <p className='text-muted-foreground/60 text-[11px] tracking-wider uppercase'>
            {t('Balance')}
          </p>
          <div className='mt-1 flex items-baseline gap-1'>
            <span className='text-foreground/70 text-lg font-medium'>$</span>
            <span
              ref={balance.ref}
              className='text-5xl font-semibold tracking-[-0.05em] tabular-nums'
            >
              {balance.text}
            </span>
          </div>
        </div>

        {/* API key */}
        <div className='relative mt-5'>
          <p className='text-muted-foreground/60 mb-1.5 text-[11px] tracking-wider uppercase'>
            {t('Your API key')}
          </p>
          <div className='border-border/50 bg-muted/40 flex items-center gap-2 rounded-lg border px-3 py-2.5 dark:bg-white/[0.03]'>
            <code className='text-foreground/75 flex-1 truncate font-mono text-xs'>
              {DISPLAY_KEY}
            </code>
            <CopyButton
              value={DISPLAY_KEY}
              aria-label={t('Copy API key')}
              className='size-7'
              iconClassName='size-3.5'
            />
          </div>
        </div>

        {/* Works with everything */}
        <div className='border-border/40 relative mt-5 border-t pt-4'>
          <p className='text-muted-foreground/60 mb-3 text-[11px] tracking-wider uppercase'>
            {t('Works with every model')}
          </p>
          <div className='flex flex-wrap items-center gap-2'>
            {LOGOS.map(({ name, Logo }) => (
              <div
                key={name}
                title={name}
                className='bg-background/75 flex size-9 items-center justify-center rounded-lg border shadow-xs'
              >
                <Logo size={18} />
              </div>
            ))}
            <div className='bg-primary/8 text-primary border-primary/15 flex h-9 items-center gap-1 rounded-lg border px-3 text-[10px] font-semibold'>
              +96 <ArrowUpRight className='size-3' aria-hidden='true' />
            </div>
          </div>
        </div>
      </div>
    </div>
  )
}
// [LLM Hub END: 官网首页改版 ApiKeyCard 组件] -- LLM Hub
