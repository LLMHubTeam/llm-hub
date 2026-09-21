import { Claude, OpenAI } from '@lobehub/icons'
import { Link } from '@tanstack/react-router'
import { ArrowRight, BookOpen, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { useStatus } from '@/hooks/use-status'
import { cn } from '@/lib/utils'

import { ApiKeyCard } from '../api-key-card'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

function DocsButton(props: { href: string }) {
  const { t } = useTranslation()
  const content = (
    <>
      <BookOpen data-icon='inline-start' />
      {t('Docs')}
    </>
  )

  if (props.href.startsWith('http')) {
    return (
      <Button
        variant='outline'
        size='lg'
        render={
          <a href={props.href} target='_blank' rel='noopener noreferrer' />
        }
      >
        {content}
      </Button>
    )
  }

  return (
    <Button variant='outline' size='lg' render={<Link to={props.href} />}>
      {content}
    </Button>
  )
}

function AppPill(props: {
  href?: string
  icon: React.ReactNode
  label: string
}) {
  const content = (
    <>
      {props.icon}
      <span>{props.label}</span>
    </>
  )

  if (!props.href) {
    return (
      <div className='bg-background/70 text-muted-foreground flex items-center gap-2 rounded-full border px-4 py-2 text-sm shadow-xs backdrop-blur'>
        {content}
      </div>
    )
  }

  return (
    <a
      href={props.href}
      target='_blank'
      rel='noopener noreferrer'
      className='bg-background/70 text-muted-foreground hover:text-foreground hover:border-primary/30 flex items-center gap-2 rounded-full border px-4 py-2 text-sm shadow-xs backdrop-blur transition-[color,border-color,transform] hover:-translate-y-0.5'
    >
      {content}
    </a>
  )
}

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const docsUrl =
    (status?.docs_link as string | undefined) ||
    'https://github.com/LLMHubTeam/llm-hub'

  return (
    <section
      className={cn(
        'relative isolate overflow-hidden px-5 pt-28 pb-20 sm:px-6 md:pt-36 md:pb-28',
        props.className
      )}
    >
      <div
        aria-hidden='true'
        className='app-grid-backdrop pointer-events-none absolute inset-x-0 top-0 -z-20 h-[44rem] opacity-70'
      />
      <div
        aria-hidden='true'
        className='bg-primary/12 pointer-events-none absolute top-0 left-[8%] -z-10 size-[32rem] rounded-full blur-[120px]'
      />
      <div
        aria-hidden='true'
        className='bg-chart-2/10 pointer-events-none absolute top-24 right-[4%] -z-10 size-[28rem] rounded-full blur-[120px]'
      />

      <div className='mx-auto grid max-w-7xl items-center gap-14 lg:grid-cols-[minmax(0,1.05fr)_minmax(24rem,0.95fr)] lg:gap-16'>
        <div className='flex min-w-0 flex-col items-start'>
          <div className='landing-animate-fade-up border-primary/20 bg-primary/8 text-primary mb-6 inline-flex items-center gap-2 rounded-full border px-3 py-1.5 text-xs font-semibold opacity-0 shadow-xs'>
            <Sparkles className='size-3.5' aria-hidden='true' />
            <span>{t('One API Key for Every Model')}</span>
          </div>

          <h1 className='landing-animate-fade-up max-w-3xl text-[clamp(2.85rem,7vw,5.6rem)] leading-[0.98] font-semibold tracking-[-0.065em] opacity-0 [animation-delay:60ms]'>
            {t('One Key,')}
            <br />
            <span className='from-primary via-chart-3 to-chart-2 bg-linear-to-r bg-clip-text text-transparent'>
              {t('Access Every AI Model')}
            </span>
          </h1>

          <p className='landing-animate-fade-up text-muted-foreground mt-7 max-w-2xl text-base leading-7 opacity-0 [animation-delay:120ms] sm:text-lg'>
            {t(
              'Call GPT, Claude, Gemini, DeepSeek and 100+ models through a single API key. Pay as you go, top up and start instantly, with low-latency access optimized for China.'
            )}
          </p>

          <div className='landing-animate-fade-up mt-8 flex flex-wrap items-center gap-3 opacity-0 [animation-delay:180ms]'>
            <Button
              size='lg'
              render={
                <Link to={props.isAuthenticated ? '/dashboard' : '/sign-up'} />
              }
            >
              {props.isAuthenticated ? t('Go to Dashboard') : t('Get Started')}
              <ArrowRight data-icon='inline-end' />
            </Button>
            {!props.isAuthenticated && (
              <Button
                variant='outline'
                size='lg'
                render={<Link to='/pricing' />}
              >
                {t('View Pricing')}
              </Button>
            )}
            <DocsButton href={docsUrl} />
          </div>

          <div className='landing-animate-fade-up mt-10 opacity-0 [animation-delay:240ms]'>
            <p className='text-muted-foreground mb-3 text-xs font-medium tracking-[0.16em] uppercase'>
              {t('Supported Applications')}
            </p>
            <div className='flex flex-wrap gap-2.5'>
              <AppPill
                href='https://claude.ai/download'
                icon={<Claude.Color size={20} />}
                label='Claude'
              />
              <AppPill
                href='https://openai.com/chatgpt/download/'
                icon={<OpenAI size={18} />}
                label='ChatGPT'
              />
              <AppPill
                icon={<span className='font-mono text-xs'>+∞</span>}
                label={t('More Apps')}
              />
            </div>
          </div>
        </div>

        <div className='landing-animate-fade-up relative flex justify-center opacity-0 [animation-delay:300ms] lg:justify-end'>
          <div
            aria-hidden='true'
            className='border-primary/15 bg-primary/5 absolute inset-x-8 top-12 bottom-12 -z-10 rotate-3 rounded-[2rem] border'
          />
          <ApiKeyCard />
        </div>
      </div>
    </section>
  )
}
