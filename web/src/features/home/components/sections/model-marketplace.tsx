// [LLM Hub BEGIN: 官网首页改版 ModelMarketplace 组件] -- LLM Hub
import {
  Claude,
  DeepSeek,
  Doubao,
  Gemini,
  Grok,
  OpenAI,
  Qwen,
} from '@lobehub/icons'
import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import type { ComponentType, ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

interface CuratedModel {
  id: string
  name: string
  provider: string
  icon: ReactNode
  /** Short capability tag, translated via t() at render time */
  tagKey: string
}

const brand = (Icon: ComponentType<{ size?: number }>): ReactNode => (
  <Icon size={26} />
)

// Curated flagship models — static showcase, not fetched from the backend.
const CURATED_MODELS: CuratedModel[] = [
  {
    id: 'claude-fable-5',
    name: 'Claude Fable 5',
    provider: 'Anthropic',
    icon: brand(Claude.Color),
    tagKey: 'Long context & coding',
  },
  {
    id: 'gpt-5-6-sol',
    name: 'GPT-5.6 Sol',
    provider: 'OpenAI',
    icon: brand(OpenAI),
    tagKey: 'Flagship multimodal',
  },
  {
    id: 'gemini-3-1-pro',
    name: 'Gemini 3.1 Pro',
    provider: 'Google',
    icon: brand(Gemini.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'qwen3.8-max',
    name: 'Qwen3.8 Max',
    provider: 'Alibaba Cloud',
    icon: brand(Qwen.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'doubao-seed-2.1-pro',
    name: 'Doubao-Seed-2.1 Pro',
    provider: 'Volcengine',
    icon: brand(Doubao.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'deepseek-v4-pro',
    name: 'DeepSeek V4 Pro',
    provider: 'DeepSeek',
    icon: brand(DeepSeek.Color),
    tagKey: 'Massive context window',
  },
  {
    id: 'grok-4',
    name: 'Grok 4',
    provider: 'xAI',
    icon: brand(Grok),
    tagKey: 'Flagship multimodal',
  },
]

export function ModelMarketplace() {
  const { t } = useTranslation()

  return (
    <section className='relative z-10 border-b px-5 py-24 sm:px-8 md:py-36 xl:px-12'>
      <div className='mx-auto grid max-w-[1600px] gap-14 lg:grid-cols-[minmax(18rem,.65fr)_minmax(0,1.35fr)] lg:gap-24'>
        <AnimateInView className='lg:sticky lg:top-28 lg:self-start'>
          <p className='text-primary mb-5 font-mono text-xs font-semibold tracking-[0.16em] uppercase'>
            01 / {t('Model Marketplace')}
          </p>
          <h2 className='max-w-xl text-5xl leading-[0.92] font-semibold tracking-[-0.06em] md:text-7xl'>
            {t('Choose the model.')}{' '}
            <span className='text-muted-foreground'>
              {t('Keep the interface.')}
            </span>
          </h2>
          <p className='text-muted-foreground mt-8 max-w-md text-sm leading-7'>
            {t(
              'Compare leading models and switch providers without rewriting your application.'
            )}
          </p>
          <Button
            variant='outline'
            className='mt-8 rounded-none'
            render={<Link to='/pricing' />}
          >
            {t('Browse all models')}
            <ArrowRight className='ml-1 size-3.5' />
          </Button>
        </AnimateInView>

        <div className='border-t'>
          {CURATED_MODELS.map((m, i) => (
            <AnimateInView key={m.id} delay={i * 100} animation='fade-up'>
              <Link
                to='/pricing'
                className='group hover:bg-primary/[0.035] grid min-h-28 grid-cols-[2rem_minmax(0,1fr)_auto] items-center gap-4 border-b py-5 transition-colors sm:grid-cols-[3rem_minmax(12rem,1fr)_minmax(10rem,.7fr)_auto] sm:px-5'
              >
                <span className='text-muted-foreground font-mono text-xs'>
                  0{i + 1}
                </span>
                <div className='flex min-w-0 items-center gap-4'>
                  <div className='bg-background flex size-11 shrink-0 items-center justify-center border'>
                    {m.icon}
                  </div>
                  <div className='min-w-0'>
                    <h3 className='truncate text-base font-semibold'>
                      {m.name}
                    </h3>
                    <p className='text-muted-foreground truncate text-xs'>
                      {m.provider}
                    </p>
                  </div>
                </div>
                <p className='text-muted-foreground hidden text-sm sm:block'>
                  {t(m.tagKey)}
                </p>
                <ArrowRight className='text-muted-foreground group-hover:text-foreground size-4 transition-transform group-hover:translate-x-1' />
              </Link>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版 ModelMarketplace 组件] -- LLM Hub
