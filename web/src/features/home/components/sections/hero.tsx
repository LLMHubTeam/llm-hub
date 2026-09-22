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
import {
  ArrowRight,
  ArrowUpRight,
  BookOpen,
  Check,
  Circle,
  Route,
  Terminal,
} from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { useStatus } from '@/hooks/use-status'
import { cn } from '@/lib/utils'

interface HeroProps {
  className?: string
  isAuthenticated?: boolean
}

const ROUTES = [
  { name: 'GPT-5.6', provider: 'OpenAI', Icon: OpenAI, latency: '428 ms' },
  {
    name: 'Claude Fable 5',
    provider: 'Anthropic',
    Icon: Claude.Color,
    latency: '391 ms',
  },
  {
    name: 'Gemini 3.1 Pro',
    provider: 'Google',
    Icon: Gemini.Color,
    latency: '462 ms',
  },
  {
    name: 'DeepSeek V4',
    provider: 'DeepSeek',
    Icon: DeepSeek.Color,
    latency: '307 ms',
  },
  {
    name: 'Qwen3.8 Max',
    provider: 'Alibaba',
    Icon: Qwen.Color,
    latency: '344 ms',
  },
  { name: 'Grok 4', provider: 'xAI', Icon: Grok, latency: '419 ms' },
  {
    name: 'Doubao Seed 2.1',
    provider: 'Volcengine',
    Icon: Doubao.Color,
    latency: '336 ms',
  },
]

function DocsLink(props: { href: string }) {
  const { t } = useTranslation()
  const className =
    'inline-flex h-11 items-center gap-2 border-b border-foreground/35 text-sm font-semibold text-foreground/70 transition-colors hover:border-foreground hover:text-foreground'
  const content = (
    <>
      <BookOpen className='size-4' aria-hidden='true' />
      {t('Docs')}
      <ArrowUpRight className='size-3.5' aria-hidden='true' />
    </>
  )

  if (props.href.startsWith('http')) {
    return (
      <a
        href={props.href}
        target='_blank'
        rel='noopener noreferrer'
        className={className}
      >
        {content}
      </a>
    )
  }

  return (
    <Link to={props.href} className={className}>
      {content}
    </Link>
  )
}

export function Hero(props: HeroProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const docsUrl =
    (status?.docs_link as string | undefined) ||
    'https://github.com/LLMHubTeam/llm-hub'
  const stats = [
    ['100+', t('models available')],
    ['20+', t('model providers')],
    ['3', t('compatible protocols')],
    ['99.9%', t('service availability')],
  ]

  return (
    <section
      className={cn(
        'bg-background text-foreground relative isolate min-h-svh overflow-hidden pt-20',
        props.className
      )}
    >
      <div
        aria-hidden='true'
        className='pointer-events-none absolute inset-0 opacity-[0.13]'
        style={{
          backgroundImage:
            'linear-gradient(to right, currentColor 1px, transparent 1px), linear-gradient(to bottom, currentColor 1px, transparent 1px)',
          backgroundSize: '72px 72px',
        }}
      />
      <div
        aria-hidden='true'
        className='bg-primary/24 pointer-events-none absolute -top-52 right-[-10rem] size-[46rem] rounded-full blur-[140px]'
      />

      <div className='relative mx-auto flex min-h-[calc(100svh-6rem)] max-w-[1600px] flex-col px-5 sm:px-8 xl:px-12'>
        <div className='grid flex-1 items-stretch gap-12 py-12 lg:grid-cols-[minmax(0,1.15fr)_minmax(28rem,.85fr)] lg:gap-16 lg:py-16'>
          <div className='flex min-w-0 flex-col justify-between gap-14'>
            <div className='text-muted-foreground flex items-center gap-3 text-[11px] font-semibold tracking-[0.18em] uppercase'>
              <span className='flex items-center gap-2 text-emerald-600 dark:text-emerald-400'>
                <span className='relative flex size-2'>
                  <span className='absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-50' />
                  <span className='relative inline-flex size-2 rounded-full bg-emerald-400' />
                </span>
                {t('Account active')}
              </span>
              <span className='bg-foreground/20 h-px w-10' />
              {t('AI infrastructure for builders')}
            </div>

            <div>
              <p className='text-muted-foreground mb-5 font-mono text-xs tracking-[0.18em] uppercase'>
                {t('One API Key for Every Model')}
              </p>
              <h1 className='max-w-5xl text-[clamp(4rem,10vw,9.5rem)] leading-[0.78] font-semibold tracking-[-0.085em]'>
                {t('Every model.')}
                <span className='text-primary block'>
                  {t('One reliable API.')}
                </span>
              </h1>
              <div className='border-foreground/20 mt-10 grid gap-8 border-t pt-8 sm:grid-cols-[minmax(0,34rem)_auto] sm:items-end'>
                <p className='text-muted-foreground text-base leading-7'>
                  {t(
                    'Connect to Claude, GPT, Gemini, Grok, DeepSeek, Qwen, and Doubao through one OpenAI-compatible gateway—with unified billing and automatic routing.'
                  )}
                </p>
                <div className='flex items-center gap-5 sm:justify-end'>
                  <Button
                    size='lg'
                    className='bg-primary text-primary-foreground hover:bg-primary/90 rounded-none px-6'
                    render={
                      <Link
                        to={props.isAuthenticated ? '/dashboard' : '/sign-up'}
                      />
                    }
                  >
                    {props.isAuthenticated
                      ? t('Go to Dashboard')
                      : t('Get Started')}
                    <ArrowRight data-icon='inline-end' />
                  </Button>
                  <DocsLink href={docsUrl} />
                </div>
              </div>
            </div>
          </div>

          <div className='flex min-h-[34rem] flex-col border border-black/70 bg-[#161616] text-[#f7f3eb] shadow-[16px_16px_0_0_var(--primary)]'>
            <div className='flex items-center justify-between border-b border-white/15 px-5 py-4'>
              <div className='flex items-center gap-2 font-mono text-xs text-white/65'>
                <Route className='text-primary size-4' aria-hidden='true' />
                gateway.live / routes
              </div>
              <span className='flex items-center gap-2 font-mono text-[10px] text-emerald-400'>
                <Check className='size-3' aria-hidden='true' />
                {t('Available now')}
              </span>
            </div>

            <div className='border-b border-white/15 p-5'>
              <div className='flex items-center gap-2 text-[10px] tracking-[0.14em] text-white/40 uppercase'>
                <Terminal className='size-3.5' aria-hidden='true' />
                POST /v1/chat/completions
              </div>
              <code className='mt-4 block font-mono text-xs leading-6 text-white/65'>
                <span className='text-primary'>const</span> response ={' '}
                <span className='text-amber-300'>await</span> client.chat
                <br />
                {'  '}.completions.create(&#123;
                <br />
                {'    '}model:{' '}
                <span className='text-emerald-300'>&quot;auto&quot;</span>,
                <br />
                {'    '}messages
                <br />
                {'  '}&#125;)
              </code>
            </div>

            <div className='flex-1 divide-y divide-white/10'>
              {ROUTES.map(({ name, provider, Icon, latency }, index) => (
                <div
                  key={name}
                  className='group grid grid-cols-[2.25rem_minmax(0,1fr)_auto] items-center gap-3 px-5 py-3.5 transition-colors hover:bg-white/[0.06]'
                >
                  <div className='flex size-8 items-center justify-center border border-white/15 bg-white/[0.06]'>
                    <Icon size={17} />
                  </div>
                  <div className='min-w-0'>
                    <div className='truncate text-sm font-medium'>{name}</div>
                    <div className='font-mono text-[10px] text-white/38'>
                      0{index + 1} / {provider}
                    </div>
                  </div>
                  <div className='flex items-center gap-2 font-mono text-[10px] text-white/45'>
                    <Circle className='size-1.5 fill-emerald-400 text-emerald-400' />
                    {latency}
                  </div>
                </div>
              ))}
            </div>

            <div className='grid grid-cols-3 border-t border-white/15'>
              {[
                ['24.8M', t('tokens')],
                ['842', 'RPM'],
                ['0.03%', t('Error')],
              ].map(([value, label]) => (
                <div
                  key={label}
                  className='border-r border-white/15 p-4 last:border-r-0'
                >
                  <div className='font-mono text-lg font-medium'>{value}</div>
                  <div className='mt-1 font-mono text-[9px] tracking-[0.12em] text-white/35'>
                    {label}
                  </div>
                </div>
              ))}
            </div>
          </div>
        </div>

        <div className='border-foreground/20 grid border-t sm:grid-cols-2 lg:grid-cols-4'>
          {stats.map(([value, label], index) => (
            <div
              key={label}
              className='border-foreground/20 flex items-end justify-between gap-4 border-b px-1 py-6 first:pl-0 last:border-r-0 last:pr-0 sm:border-r sm:px-5 lg:border-b-0'
            >
              <span className='text-3xl font-semibold tracking-[-0.05em] tabular-nums'>
                {value}
              </span>
              <span className='text-muted-foreground max-w-24 text-right text-[10px] tracking-[0.1em] uppercase'>
                0{index + 1} / {label}
              </span>
            </div>
          ))}
        </div>
      </div>
    </section>
  )
}
