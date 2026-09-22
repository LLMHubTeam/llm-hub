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
    <section className='relative z-10 px-5 py-24 sm:px-8 md:py-36 xl:px-12'>
      <AnimateInView
        className='bg-foreground text-background border-foreground mx-auto grid max-w-[1600px] overflow-hidden border lg:grid-cols-[minmax(0,1.25fr)_minmax(20rem,.75fr)]'
        animation='scale-in'
      >
        <div className='p-8 sm:p-12 lg:p-16'>
          <p className='text-background/45 mb-6 font-mono text-xs font-semibold tracking-[0.16em] uppercase'>
            05 / LLM Hub
          </p>
          <h2 className='max-w-5xl text-4xl leading-[0.94] font-semibold tracking-[-0.055em] md:text-6xl'>
            {t("Ship with the world's leading AI models.")}
          </h2>
        </div>
        <div className='border-background/20 bg-background/[0.04] flex flex-col justify-between border-t p-8 lg:border-t-0 lg:border-l lg:p-12'>
          <p className='text-background/60 max-w-md text-sm leading-7 md:text-base'>
            {t(
              'Create an account, fund one balance, and start calling any supported model in minutes.'
            )}
          </p>
          <div className='mt-10 flex flex-wrap items-center gap-3'>
            <Button
              className='group rounded-none'
              render={<Link to='/sign-up' />}
            >
              {t('Get Started')}
              <ArrowRight className='ml-1 size-3.5 transition-transform duration-200 group-hover:translate-x-0.5' />
            </Button>
            <Button
              variant='outline'
              className='border-background/30 text-background hover:bg-background hover:text-foreground rounded-none bg-transparent'
              render={<Link to='/pricing' />}
            >
              {t('View Pricing')}
            </Button>
          </div>
        </div>
      </AnimateInView>
    </section>
  )
}
