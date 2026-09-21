import { Link } from '@tanstack/react-router'
import { ArrowLeft, Layers3, ShieldCheck, Sparkles } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'

type AuthLayoutProps = {
  children: React.ReactNode
}

export function AuthLayout(props: AuthLayoutProps) {
  const { t } = useTranslation()
  const { systemName, logo, loading } = useSystemConfig()

  return (
    <div className='bg-background relative grid min-h-svh overflow-hidden lg:grid-cols-[minmax(25rem,0.9fr)_minmax(32rem,1.1fr)]'>
      <div
        aria-hidden='true'
        className='app-grid-backdrop pointer-events-none absolute inset-0 opacity-50'
      />
      <Link
        to='/'
        className='bg-background/70 border-border/70 hover:border-primary/30 absolute top-4 left-4 z-20 flex items-center gap-2 rounded-xl border px-3 py-2 shadow-sm backdrop-blur-xl transition-[border-color,transform] hover:-translate-y-0.5 sm:top-7 sm:left-7'
      >
        <ArrowLeft
          className='text-muted-foreground size-4'
          aria-hidden='true'
        />
        <div className='relative size-7'>
          {loading ? (
            <Skeleton className='absolute inset-0 rounded-lg' />
          ) : (
            <img
              src={logo}
              alt={t('Logo')}
              className='size-7 rounded-lg object-cover'
            />
          )}
        </div>
        {loading ? (
          <Skeleton className='h-5 w-24' />
        ) : (
          <span className='text-sm font-semibold'>{systemName}</span>
        )}
      </Link>

      <aside className='bg-sidebar/78 border-border/70 relative hidden overflow-hidden border-r p-12 lg:flex lg:flex-col lg:justify-end'>
        <div
          aria-hidden='true'
          className='bg-primary/15 absolute -top-24 -left-24 size-[30rem] rounded-full blur-[120px]'
        />
        <div
          aria-hidden='true'
          className='bg-chart-2/12 absolute right-0 bottom-0 size-[24rem] rounded-full blur-[110px]'
        />

        <div className='relative max-w-lg'>
          <div className='text-primary mb-5 flex items-center gap-2 text-xs font-semibold tracking-[0.16em] uppercase'>
            <Sparkles className='size-4' aria-hidden='true' />
            {t('AI Application Infrastructure Foundation')}
          </div>
          <h1 className='text-5xl leading-[1.02] font-semibold tracking-[-0.055em]'>
            {t('One Key,')}
            <br />
            <span className='from-primary via-chart-3 to-chart-2 bg-linear-to-r bg-clip-text text-transparent'>
              {t('Access Every AI Model')}
            </span>
          </h1>
          <p className='text-muted-foreground mt-6 max-w-md text-base leading-7'>
            {t('Powerful API Management Platform')}
          </p>

          <div className='mt-10 grid grid-cols-2 gap-3'>
            <div className='bg-background/55 rounded-2xl border p-4 backdrop-blur'>
              <Layers3 className='text-primary size-5' aria-hidden='true' />
              <p className='mt-3 text-sm font-medium'>{t('Unified Billing')}</p>
            </div>
            <div className='bg-background/55 rounded-2xl border p-4 backdrop-blur'>
              <ShieldCheck className='text-success size-5' aria-hidden='true' />
              <p className='mt-3 text-sm font-medium'>
                {t('Secure & Reliable')}
              </p>
            </div>
          </div>
        </div>
      </aside>

      <main className='relative flex min-h-svh items-center justify-center px-5 py-24 sm:px-8 lg:py-16'>
        <div className='app-panel w-full max-w-lg p-6 sm:p-9'>
          {props.children}
        </div>
      </main>
    </div>
  )
}
