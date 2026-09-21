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
    <section className='relative z-10 px-5 py-24 sm:px-6 md:py-32'>
      <div className='mx-auto max-w-7xl'>
        <AnimateInView className='mb-12 md:mb-16'>
          <p className='text-muted-foreground mb-3 text-xs font-medium tracking-widest uppercase'>
            {t('Pricing')}
          </p>
          <h2 className='text-3xl leading-tight font-semibold tracking-[-0.04em] md:text-5xl'>
            {t('Transparent, pay-as-you-go pricing')}
          </h2>
        </AnimateInView>

        <div className='grid gap-4 md:grid-cols-3'>
          {points.map((p, i) => (
            <AnimateInView
              key={p.title}
              delay={i * 100}
              animation='fade-up'
              className='app-panel hover:border-primary/20 flex flex-col p-6 transition-colors duration-300'
            >
              <div className='text-muted-foreground border-border/50 bg-muted/30 mb-4 flex size-11 items-center justify-center rounded-xl border'>
                {p.icon}
              </div>
              <h3 className='mb-1.5 text-base font-semibold'>{p.title}</h3>
              <p className='text-muted-foreground text-sm leading-relaxed'>
                {p.desc}
              </p>
            </AnimateInView>
          ))}
        </div>

        <AnimateInView delay={120} className='mt-10 flex justify-center'>
          <Button
            variant='outline'
            className='border-border/50 hover:border-border hover:bg-muted/50 group rounded-lg'
            render={<Link to='/pricing' />}
          >
            {t('See full pricing')}
            <ArrowRight className='ml-1 size-3.5 transition-transform duration-200 group-hover:translate-x-0.5' />
          </Button>
        </AnimateInView>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版 Pricing 板块组件] -- LLM Hub
