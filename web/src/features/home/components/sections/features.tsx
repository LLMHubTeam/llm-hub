import {
  Wallet,
  Route,
  Globe,
  Code,
  Gauge,
  Activity,
  Unlock,
  Layers,
} from 'lucide-react'
// [LLM Hub BEGIN: 官网首页改版 Features 图标更新] -- LLM Hub
// 原上游代码:
// import {
//   Zap,
//   Shield,
//   Globe,
//   Code,
//   Gauge,
//   DollarSign,
//   Users,
//   HeartHandshake,
// } from 'lucide-react'
// [LLM Hub END: 官网首页改版 Features 图标更新] -- LLM Hub
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

interface FeaturesProps {
  className?: string
}

export function Features(_props: FeaturesProps) {
  const { t } = useTranslation()

  // [LLM Hub BEGIN: 官网首页改版核心特性列表] -- LLM Hub
  // 原上游代码:
  // const features = [
  //   { id: 'fast', num: '01', title: t('Lightning Fast'), desc: t('Optimized network architecture ensures millisecond response times'), span: 'md:col-span-2', icon: <Zap className='size-4 text-blue-400' />, visual: (...) },
  //   { id: 'secure', num: '02', title: t('Secure & Reliable'), desc: t('Enterprise-grade security with comprehensive permission management'), span: 'md:col-span-1', icon: <Shield className='size-4 text-emerald-400' />, visual: (...) },
  //   { id: 'global', num: '03', title: t('Global Coverage'), desc: t('Multi-region deployment for stable global access'), span: 'md:col-span-1', icon: <Globe className='size-4 text-violet-400' />, visual: (...) },
  //   { id: 'developer', num: '04', title: t('Developer Friendly'), desc: t('Compatible API routes for common AI application workflows'), span: 'md:col-span-2', icon: <Code className='size-4 text-amber-400' />, visual: (...) },
  // ]
  // const additionalFeatures = [
  //   { icon: <Gauge className='size-5' strokeWidth={1.5} />, title: t('High Performance'), desc: t('Support for high concurrency with automatic load balancing') },
  //   { icon: <DollarSign className='size-5' strokeWidth={1.5} />, title: t('Transparent Billing'), desc: t('Pay-as-you-go with real-time usage monitoring') },
  //   { icon: <Users className='size-5' strokeWidth={1.5} />, title: t('Team Collaboration'), desc: t('Multi-user management with flexible permission allocation') },
  //   { icon: <HeartHandshake className='size-5' strokeWidth={1.5} />, title: t('Open Source'), desc: t('Community driven, self-hosted, and extensible') },
  // ]
  const features = [
    {
      id: 'billing',
      num: '01',
      title: t('Unified Billing'),
      desc: t('One balance for every model — no separate provider accounts'),
      span: 'md:col-span-2',
      icon: <Wallet className='text-primary size-4' />,
      visual: (
        <div className='mt-4 grid grid-cols-3 gap-2'>
          {['OpenAI', 'Claude', 'Gemini', 'DeepSeek', 'Qwen', 'Kimi'].map(
            (name) => (
              <div
                key={name}
                className='border-border/40 bg-background text-muted-foreground hover:border-primary/50 hover:bg-primary/5 flex items-center justify-center border px-3 py-2 text-xs transition-colors duration-300'
              >
                {name}
              </div>
            )
          )}
        </div>
      ),
    },
    {
      id: 'routing',
      num: '02',
      title: t('Smart Routing'),
      desc: t('Automatic failover keeps your requests flowing'),
      span: 'md:col-span-1',
      icon: <Route className='text-primary size-4' />,
      visual: (
        <div className='mt-4 flex items-center justify-center'>
          <div className='relative'>
            <div className='border-primary/25 bg-primary/5 flex size-16 items-center justify-center border'>
              <Route className='text-primary size-7' strokeWidth={1.5} />
            </div>
            <div className='absolute -top-1 -right-1 flex size-4 items-center justify-center rounded-full bg-emerald-500'>
              <svg
                className='size-2.5 text-white'
                fill='none'
                viewBox='0 0 24 24'
                stroke='currentColor'
                strokeWidth={3}
              >
                <path
                  strokeLinecap='round'
                  strokeLinejoin='round'
                  d='m4.5 12.75 6 6 9-13.5'
                />
              </svg>
            </div>
          </div>
        </div>
      ),
    },
    {
      id: 'topup',
      num: '03',
      title: t('Instant Top-up'),
      desc: t('Recharge and start calling in seconds'),
      span: 'md:col-span-1',
      icon: <Globe className='text-primary size-4' />,
      visual: (
        <div className='mt-4 space-y-2'>
          {[t('Top up'), t('Get API key'), t('Start calling')].map(
            (step, i) => (
              <div key={step} className='flex items-center gap-2'>
                <div
                  className={`flex size-6 items-center justify-center rounded-full text-[10px] font-bold ${
                    i === 1
                      ? 'border-primary/30 bg-primary/15 text-primary border'
                      : 'border-border/40 bg-muted text-muted-foreground border'
                  }`}
                >
                  {i + 1}
                </div>
                <div className='bg-border/40 h-px flex-1' />
                <span className='text-muted-foreground text-xs'>{step}</span>
              </div>
            )
          )}
        </div>
      ),
    },
    {
      id: 'protocol',
      num: '04',
      title: t('Protocol Compatible'),
      desc: t('One key works with OpenAI, Claude and Gemini API formats'),
      span: 'md:col-span-2',
      icon: <Code className='text-primary size-4' />,
      visual: (
        <div className='mt-4 flex items-center gap-3'>
          <div className='flex -space-x-2'>
            {['API', 'SDK', 'CLI', 'Docs'].map((n) => (
              <div
                key={n}
                className='border-background from-muted to-muted/60 text-muted-foreground flex size-8 items-center justify-center rounded-full border-2 bg-gradient-to-br text-[9px] font-bold'
              >
                {n}
              </div>
            ))}
          </div>
          <div className='text-muted-foreground flex items-center gap-1.5 text-xs'>
            <Code className='text-primary size-3.5' />
            {t('Drop-in replacement')}
          </div>
        </div>
      ),
    },
  ]

  const additionalFeatures = [
    {
      icon: <Gauge className='size-5' strokeWidth={1.5} />,
      title: t('Pay As You Go'),
      desc: t('No subscription — only pay for the tokens you use'),
    },
    {
      icon: <Activity className='size-5' strokeWidth={1.5} />,
      title: t('Real-time Usage'),
      desc: t('Track spend and requests per key in real time'),
    },
    {
      icon: <Layers className='size-5' strokeWidth={1.5} />,
      title: t('Low Latency in China'),
      desc: t('Optimized routes for fast, stable domestic access'),
    },
    {
      icon: <Unlock className='size-5' strokeWidth={1.5} />,
      title: t('No Vendor Lock-in'),
      desc: t('Standard APIs, switch models by changing one line'),
    },
  ]
  // [LLM Hub END: 官网首页改版核心特性列表] -- LLM Hub

  return (
    <section className='bg-muted/30 relative z-10 border-b px-5 py-24 sm:px-8 md:py-36 xl:px-12'>
      <div className='mx-auto max-w-[1600px]'>
        <AnimateInView className='mb-20 grid gap-8 lg:grid-cols-[1fr_1.35fr] lg:items-end'>
          <p className='text-primary font-mono text-xs font-semibold tracking-[0.16em] uppercase'>
            02 / {t('Core Features')}
          </p>
          <h2 className='text-5xl leading-[0.92] font-semibold tracking-[-0.06em] md:text-7xl'>
            {t('Infrastructure for every model.')}{' '}
            <span className='text-muted-foreground'>
              {t('Control it from one place.')}
            </span>
          </h2>
        </AnimateInView>

        <div className='border-t'>
          {features.map((f, i) => (
            <AnimateInView
              key={f.id}
              delay={i * 100}
              animation='fade-up'
              className='group hover:bg-background/70 grid gap-6 border-b py-8 transition-colors sm:px-5 lg:grid-cols-[5rem_minmax(14rem,.7fr)_minmax(0,1fr)] lg:items-center lg:py-10'
            >
              <span className='text-muted-foreground font-mono text-xs'>
                / {f.num}
              </span>
              <div>
                <div className='bg-background mb-4 flex size-10 items-center justify-center border'>
                  {f.icon}
                </div>
                <h3 className='text-xl font-semibold tracking-tight'>
                  {f.title}
                </h3>
                <p className='text-muted-foreground mt-2 max-w-sm text-sm leading-relaxed'>
                  {f.desc}
                </p>
              </div>
              <div className='lg:border-l lg:pl-10'>{f.visual}</div>
            </AnimateInView>
          ))}
        </div>

        <div className='mt-16 grid grid-cols-2 border-t md:grid-cols-4'>
          {additionalFeatures.map((f, i) => (
            <AnimateInView
              key={f.title}
              delay={i * 100}
              animation='fade-up'
              className='border-r px-4 py-8 last:border-r-0 md:px-7'
            >
              <div className='text-primary mb-8'>{f.icon}</div>
              <h3 className='mb-2 text-sm font-semibold'>{f.title}</h3>
              <p className='text-muted-foreground max-w-[220px] text-xs leading-relaxed'>
                {f.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
