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
    <section className='relative z-10 border-b px-5 py-24 sm:px-8 md:py-36 xl:px-12'>
      <div className='mx-auto grid max-w-[1600px] gap-14 lg:grid-cols-[minmax(18rem,.7fr)_minmax(0,1.3fr)] lg:gap-24'>
        <AnimateInView className='lg:sticky lg:top-28 lg:self-start'>
          <p className='text-primary mb-5 font-mono text-xs font-semibold tracking-[0.16em] uppercase'>
            03 / {t('How It Works')}
          </p>
          <h2 className='text-5xl leading-[0.92] font-semibold tracking-[-0.06em] md:text-7xl'>
            {t('From account to first request in minutes.')}
          </h2>
        </AnimateInView>

        <div className='border-t'>
          {steps.map((step, i) => (
            <AnimateInView
              key={step.num}
              delay={i * 150}
              animation='fade-up'
              className='grid min-h-48 grid-cols-[4rem_minmax(0,1fr)] items-center gap-5 border-b py-8 sm:grid-cols-[6rem_minmax(12rem,.8fr)_minmax(0,1fr)] sm:px-5'
            >
              <span className='text-muted-foreground/35 font-mono text-4xl'>
                0{step.num}
              </span>
              <div>
                <div className='text-primary mb-5 flex size-11 items-center justify-center border'>
                  {step.icon}
                </div>
                <h3 className='text-xl font-semibold'>{step.title}</h3>
              </div>
              <p className='text-muted-foreground col-span-2 max-w-md text-sm leading-7 sm:col-span-1'>
                {step.desc}
              </p>
            </AnimateInView>
          ))}
        </div>
      </div>
    </section>
  )
}
