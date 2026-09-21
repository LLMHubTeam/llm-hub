import { Link } from '@tanstack/react-router'
import { ArrowRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { AnimateInView } from '@/components/animate-in-view'
import { Button } from '@/components/ui/button'

interface CTAProps {
  className?: string
  isAuthenticated?: boolean
}

export function CTA(props: CTAProps) {
  const { t } = useTranslation()

  if (props.isAuthenticated) {
    return null
  }

  return (
    <section className='relative z-10 overflow-hidden px-5 py-24 sm:px-6 md:py-32'>
      {/* Gradient mesh background */}
      <div
        aria-hidden
        className='absolute inset-0 -z-10 opacity-20 dark:opacity-[0.08]'
        style={{
          background: [
            'radial-gradient(ellipse 50% 50% at 30% 50%, oklch(0.7 0.15 250 / 70%) 0%, transparent 70%)',
            'radial-gradient(ellipse 40% 40% at 70% 40%, oklch(0.65 0.12 200 / 50%) 0%, transparent 70%)',
          ].join(', '),
        }}
      />

      <AnimateInView
        className='app-panel mx-auto max-w-5xl px-6 py-14 text-center sm:px-12 sm:py-20'
        animation='scale-in'
      >
        {/* [LLM Hub BEGIN: 官网首页改版 CTA 文案更新] -- LLM Hub */}
        {/* 原上游代码: */}
        {/* <h2 className='text-2xl leading-tight font-bold tracking-tight md:text-4xl'> */}
        {/*   {t('Ready to simplify')} */}
        {/*   <br /> */}
        {/*   <span className='bg-gradient-to-r from-blue-400 via-violet-400 to-purple-500 bg-clip-text text-transparent'> */}
        {/*     {t('your AI integration?')} */}
        {/*   </span> */}
        {/* </h2> */}
        {/* <p className='text-muted-foreground/80 mx-auto mt-5 max-w-md text-sm leading-relaxed md:text-base'> */}
        {/*   {t( */}
        {/*     'Deploy your own gateway and start routing requests through your configured upstream services.' */}
        {/*   )} */}
        {/* </p> */}
        <h2 className='text-3xl leading-tight font-semibold tracking-[-0.04em] md:text-5xl'>
          {t('Start building with')}
          <br />
          <span className='bg-gradient-to-r from-blue-400 via-violet-400 to-purple-500 bg-clip-text text-transparent'>
            {t('every AI model today')}
          </span>
        </h2>
        <p className='text-muted-foreground/80 mx-auto mt-5 max-w-md text-sm leading-relaxed md:text-base'>
          {t(
            'Sign up, top up, and get one API key that calls every model instantly.'
          )}
        </p>
        {/* [LLM Hub END: 官网首页改版 CTA 文案更新] -- LLM Hub */}
        <div className='mt-8 flex items-center justify-center gap-3'>
          <Button className='group rounded-lg' render={<Link to='/sign-up' />}>
            {t('Get Started')}
            <ArrowRight className='ml-1 size-3.5 transition-transform duration-200 group-hover:translate-x-0.5' />
          </Button>
          <Button
            variant='outline'
            className='border-border/50 hover:border-border hover:bg-muted/50 rounded-lg'
            render={<Link to='/pricing' />}
          >
            {t('View Pricing')}
          </Button>
        </div>
      </AnimateInView>
    </section>
  )
}
