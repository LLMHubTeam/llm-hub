// [LLM Hub BEGIN: 官网首页改版 Pricing 板块组件] -- LLM Hub
import { Link } from '@tanstack/react-router'
import { ArrowRight, Coins, Repeat, ShieldCheck } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

export function Pricing() {
  const { t } = useTranslation()

  const points = [
    {
      icon: <Coins className='size-5' strokeWidth={1.5} />,
      title: t('Only pay for what you use'),
      desc: t('Token-based billing with no hidden fees'),
    },
    {
      icon: <Repeat className='size-5' strokeWidth={1.5} />,
      title: t('No subscription, no minimums'),
      desc: t('Top up any amount and it never expires'),
    },
    {
      icon: <ShieldCheck className='size-5' strokeWidth={1.5} />,
      title: t('Same price across protocols'),
      desc: t('OpenAI, Claude and Gemini formats cost the same'),
    },
  ]

  return (
    <section className='relative z-10 bg-[var(--brand-dark)] px-5 py-24 text-[var(--surface)] sm:px-8 md:py-36 xl:px-12'>
      <div className='mx-auto grid max-w-[1600px] gap-16 lg:grid-cols-[minmax(0,1.2fr)_minmax(24rem,.8fr)] lg:items-start'>
        <AnimateInView>
          <p className='text-primary-foreground/55 mb-5 font-mono text-xs font-semibold tracking-[0.16em] uppercase'>
            04 / {t('Pricing')}
          </p>
          <h2 className='max-w-4xl text-3xl leading-[0.98] font-semibold tracking-[-0.045em] md:text-5xl'>
            {t('One balance. Clear usage-based pricing.')}
          </h2>
          <Button
            variant='secondary'
            size='lg'
            className='mt-10 rounded-none'
            render={<Link to='/pricing' />}
          >
            {t('See full pricing')}
            <ArrowRight className='ml-1 size-3.5' />
          </Button>
        </AnimateInView>

        <div className='border-primary-foreground/25 border-t'>
          {points.map((p, i) => (
            <AnimateInView
              key={p.title}
              delay={i * 100}
              animation='fade-up'
              className='border-primary-foreground/25 grid grid-cols-[3rem_minmax(0,1fr)] gap-5 border-b py-8'
            >
              <div className='border-primary-foreground/25 flex size-10 items-center justify-center border'>
                {p.icon}
              </div>
              <div>
                <h3 className='mb-2 text-lg font-semibold'>{p.title}</h3>
                <p className='text-primary-foreground/65 text-sm leading-relaxed'>
                  {p.desc}
                </p>
              </div>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版 Pricing 板块组件] -- LLM Hub
