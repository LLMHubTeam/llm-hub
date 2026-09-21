import { Wallet, KeyRound, Zap } from 'lucide-react'
// [LLM Hub BEGIN: 官网首页改版 HowItWorks 图标更新] -- LLM Hub
// 原上游代码:
// import { Settings, Zap, BarChart3 } from 'lucide-react'
// [LLM Hub END: 官网首页改版 HowItWorks 图标更新] -- LLM Hub
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'

export function HowItWorks() {
  const { t } = useTranslation()

  // [LLM Hub BEGIN: 官网首页改版使用步骤更新] -- LLM Hub
  // 原上游代码:
  // const steps = [
  //   { num: '1', title: t('Configure'), desc: t('Add your API keys, set up channels and configure access permissions'), icon: <Settings className='size-6' strokeWidth={1.5} /> },
  //   { num: '2', title: t('Connect'), desc: t('Connect through OpenAI, Claude, Gemini, and other compatible API routes'), icon: <Zap className='size-6' strokeWidth={1.5} /> },
  //   { num: '3', title: t('Monitor'), desc: t('Track usage, costs and performance with real-time analytics'), icon: <BarChart3 className='size-6' strokeWidth={1.5} /> },
  // ]
  const steps = [
    {
      num: '1',
      title: t('Sign Up & Top Up'),
      desc: t('Create an account and recharge your balance in minutes'),
      icon: <Wallet className='size-6' strokeWidth={1.5} />,
    },
    {
      num: '2',
      title: t('Get Your API Key'),
      desc: t('Generate a key that works with every supported model'),
      icon: <KeyRound className='size-6' strokeWidth={1.5} />,
    },
    {
      num: '3',
      title: t('Call Any Model'),
      desc: t('Point your OpenAI, Claude or Gemini client at our endpoint'),
      icon: <Zap className='size-6' strokeWidth={1.5} />,
    },
  ]
  // [LLM Hub END: 官网首页改版使用步骤更新] -- LLM Hub

  return (
    <section className='border-border/60 bg-card/35 relative z-10 border-y px-5 py-24 sm:px-6 md:py-32'>
      <div className='mx-auto max-w-7xl'>
        <AnimateInView className='mb-16 text-center md:mb-20'>
          <p className='text-muted-foreground mb-3 text-xs font-medium tracking-widest uppercase'>
            {t('How It Works')}
          </p>
          <h2 className='text-3xl font-semibold tracking-[-0.04em] md:text-5xl'>
            {t('Three steps to get started')}
          </h2>
        </AnimateInView>

        <div className='grid gap-4 md:grid-cols-3'>
          {steps.map((step, i) => (
            <AnimateInView
              key={step.num}
              delay={i * 150}
              animation='fade-up'
              className='app-panel relative flex flex-col items-center p-7 text-center'
            >
              <div className='relative mb-6'>
                <div className='text-muted-foreground border-border/50 bg-muted/30 flex size-16 items-center justify-center rounded-2xl border transition-colors'>
                  {step.icon}
                </div>
                <div className='bg-foreground text-background absolute -top-2 -right-2 flex size-6 items-center justify-center rounded-full text-xs font-bold'>
                  {step.num}
                </div>
              </div>
              <h3 className='mb-2 text-base font-semibold'>{step.title}</h3>
              <p className='text-muted-foreground max-w-[240px] text-sm leading-relaxed'>
                {step.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
