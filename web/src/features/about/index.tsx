import { useQuery } from '@tanstack/react-query'
import { Construction } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { RichContent } from '@/components/rich-content'
import { Skeleton } from '@/components/ui/skeleton'
import { isHttpUrl, isLikelyHtml } from '@/lib/content-format'
import { requireServerSuccess } from '@/lib/server-error-message'

import { getAboutContent } from './api'

function EmptyAboutState() {
  const { t } = useTranslation()
  const currentYear = new Date().getFullYear()

  return (
    <div className='bg-card/70 grid min-h-[68vh] overflow-hidden rounded-[2rem] border shadow-sm backdrop-blur-xl lg:grid-cols-[minmax(17rem,.55fr)_minmax(0,1fr)]'>
      <div className='bg-primary/[0.055] flex min-h-60 items-end p-8 sm:p-12'>
        <Construction className='text-primary size-24 stroke-[1.25]' />
      </div>
      <div className='flex flex-col justify-center p-8 sm:p-12 lg:p-16'>
        <div className='max-w-2xl space-y-8'>
          <div className='space-y-3'>
            <p className='text-primary text-xs font-semibold tracking-[0.18em] uppercase'>
              {t('About')}
            </p>
            <h2 className='text-4xl font-semibold tracking-[-0.045em]'>
              {t('No About Content Set')}
            </h2>
            <p className='text-muted-foreground'>
              {t(
                'The administrator has not configured any about content yet. You can set it in the settings page, supporting HTML or URL.'
              )}
            </p>
          </div>
          <div className='space-y-4 border-t pt-6 text-sm'>
            <p>
              {t('LLM Hub Project Repository:')}{' '}
              <a
                href='https://github.com/QuantumNous/new-api'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('https://github.com/QuantumNous/new-api')}
              </a>
            </p>
            <p className='text-muted-foreground'>
              <a
                href='https://github.com/QuantumNous/new-api'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('LLM Hub')}
              </a>{' '}
              © {currentYear}{' '}
              <a
                href='https://github.com/QuantumNous'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('QuantumNous')}
              </a>{' '}
              {t('| Based on')}{' '}
              <a
                href='https://github.com/songquanpeng/one-api'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('One API')}
              </a>{' '}
              © 2023{' '}
              <a
                href='https://github.com/songquanpeng'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('JustSong')}
              </a>
            </p>
            <p className='text-muted-foreground'>
              {t('This project must be used in compliance with the')}{' '}
              <a
                href='https://github.com/QuantumNous/new-api/blob/main/LICENSE'
                target='_blank'
                rel='noopener noreferrer'
                className='text-primary hover:underline'
              >
                {t('AGPL v3.0 License')}
              </a>
              .
            </p>
          </div>
        </div>
      </div>
    </div>
  )
}

export function About() {
  const { t } = useTranslation()
  const { data, isLoading } = useQuery({
    queryKey: ['about-content'],
    queryFn: async () => requireServerSuccess(await getAboutContent()),
  })

  const rawContent = data?.data?.trim() ?? ''
  const hasContent = rawContent.length > 0
  const isUrl = hasContent && isHttpUrl(rawContent)
  const contentIsHtml = hasContent && isLikelyHtml(rawContent)

  if (isLoading) {
    return (
      <PublicLayout>
        <div className='mx-auto flex max-w-4xl flex-col gap-4 py-12'>
          <Skeleton className='h-8 w-[45%]' />
          <Skeleton className='h-4 w-full' />
          <Skeleton className='h-4 w-[90%]' />
          <Skeleton className='h-4 w-[80%]' />
        </div>
      </PublicLayout>
    )
  }

  if (!hasContent) {
    return (
      <PublicLayout>
        <EmptyAboutState />
      </PublicLayout>
    )
  }

  if (isUrl) {
    return (
      <PublicLayout showMainContainer={false}>
        <iframe
          src={rawContent}
          className='h-[calc(100vh-3.5rem)] w-full border-0'
          title={t('About')}
          sandbox='allow-forms allow-popups allow-popups-to-escape-sandbox allow-scripts'
        />
      </PublicLayout>
    )
  }

  if (contentIsHtml) {
    return (
      <PublicLayout showMainContainer={false}>
        <RichContent
          mode='html'
          htmlVariant='isolated'
          content={rawContent}
          className='prose-neutral dark:prose-invert max-w-none'
        />
      </PublicLayout>
    )
  }

  return (
    <PublicLayout>
      <div className='mx-auto grid max-w-7xl gap-8 py-8 lg:grid-cols-[15rem_minmax(0,1fr)] lg:py-16'>
        <aside className='lg:sticky lg:top-28 lg:self-start'>
          <p className='text-primary text-xs font-semibold tracking-[0.18em] uppercase'>
            {t('About')}
          </p>
          <div className='bg-border mt-5 h-px' />
        </aside>
        <article className='app-panel rounded-[2rem] p-6 sm:p-10 lg:p-14'>
          <RichContent
            mode='markdown'
            content={rawContent}
            className='prose-neutral dark:prose-invert max-w-none'
          />
        </article>
      </div>
    </PublicLayout>
  )
}
