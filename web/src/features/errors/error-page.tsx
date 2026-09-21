import { ArrowLeft, Home, TriangleAlert } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { cn } from '@/lib/utils'

interface ErrorPageProps {
  status?: number
  title: ReactNode
  description: ReactNode
  details?: ReactNode
  minimal?: boolean
  className?: string
  onBack?: () => void
  onHome?: () => void
}

export function ErrorPage(props: ErrorPageProps) {
  const { t } = useTranslation()

  return (
    <main
      className={cn(
        'relative isolate flex min-h-svh w-full items-center justify-center overflow-hidden px-5 py-16',
        props.className
      )}
    >
      <div
        aria-hidden='true'
        className='app-grid-backdrop pointer-events-none absolute inset-0 -z-20 opacity-60'
      />
      <div
        aria-hidden='true'
        className='bg-primary/14 pointer-events-none absolute -top-32 left-1/2 -z-10 size-[34rem] -translate-x-1/2 rounded-full blur-[120px]'
      />

      <section
        className={cn(
          'w-full max-w-2xl text-center',
          !props.minimal && 'app-panel px-6 py-12 sm:px-12 sm:py-16'
        )}
      >
        <div className='bg-primary/10 text-primary border-primary/15 mx-auto flex size-12 items-center justify-center rounded-2xl border'>
          <TriangleAlert className='size-5' aria-hidden='true' />
        </div>
        {!props.minimal && (
          <div className='text-primary/15 mt-5 font-mono text-7xl font-semibold tracking-[-0.08em] sm:text-8xl'>
            {props.status ?? 500}
          </div>
        )}
        <h1 className='mt-4 text-2xl font-semibold tracking-tight'>
          {props.title}
        </h1>
        <div className='text-muted-foreground mx-auto mt-3 max-w-lg text-sm leading-6'>
          {props.description}
        </div>
        {!props.minimal && props.details ? (
          <div className='text-muted-foreground mt-2 text-xs'>
            {props.details}
          </div>
        ) : null}
        {!props.minimal && (props.onBack || props.onHome) ? (
          <div className='mt-8 flex flex-wrap justify-center gap-3'>
            {props.onBack ? (
              <Button variant='outline' size='lg' onClick={props.onBack}>
                <ArrowLeft data-icon='inline-start' />
                {t('Go Back')}
              </Button>
            ) : null}
            {props.onHome ? (
              <Button size='lg' onClick={props.onHome}>
                <Home data-icon='inline-start' />
                {t('Back to Home')}
              </Button>
            ) : null}
          </div>
        ) : null}
      </section>
    </main>
  )
}
