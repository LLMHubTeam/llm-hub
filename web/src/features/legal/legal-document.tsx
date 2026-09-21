import { useQuery } from '@tanstack/react-query'
import { FileWarning } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { PublicLayout } from '@/components/layout'
import { RichContent } from '@/components/rich-content'
import { Button } from '@/components/ui/button'
import { Card, CardContent, CardHeader, CardTitle } from '@/components/ui/card'
import { Skeleton } from '@/components/ui/skeleton'
import { isHttpUrl, isLikelyHtml } from '@/lib/content-format'

import type { LegalDocumentResponse } from './types'

type LegalDocumentProps = {
  title: string
  queryKey: string
  fetchDocument: () => Promise<LegalDocumentResponse>
  emptyMessage: string
}

export function LegalDocument({
  title,
  queryKey,
  fetchDocument,
  emptyMessage,
}: LegalDocumentProps) {
  const { t } = useTranslation()
  const { data, isLoading } = useQuery({
    queryKey: [queryKey],
    queryFn: fetchDocument,
    staleTime: 10 * 60 * 1000,
  })

  const rawContent = data?.data?.trim() ?? ''
  const hasContent = rawContent.length > 0
  const isUrl = hasContent && isHttpUrl(rawContent)
  const contentIsHtml = hasContent && isLikelyHtml(rawContent)
  const success = data?.success ?? false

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

  if (!success || !hasContent) {
    return (
      <PublicLayout>
        <div className='mx-auto max-w-5xl py-12 sm:py-20'>
          <Card className='grid min-h-80 overflow-hidden border-dashed md:grid-cols-[16rem_minmax(0,1fr)]'>
            <div className='bg-primary/[0.045] flex items-end p-8'>
              <div className='bg-background rounded-2xl border p-4 shadow-sm'>
                <FileWarning className='text-primary size-8' />
              </div>
            </div>
            <CardHeader className='flex justify-center p-8 sm:p-12'>
              <div className='space-y-3'>
                <CardTitle className='text-3xl font-semibold tracking-[-0.04em]'>
                  {title}
                </CardTitle>
                <p className='text-muted-foreground text-sm'>
                  {data?.message || emptyMessage}
                </p>
              </div>
            </CardHeader>
          </Card>
        </div>
      </PublicLayout>
    )
  }

  if (isUrl) {
    return (
      <PublicLayout>
        <div className='mx-auto max-w-5xl py-12 sm:py-20'>
          <Card className='grid min-h-96 overflow-hidden md:grid-cols-[minmax(15rem,.65fr)_minmax(0,1fr)]'>
            <div className='bg-primary/[0.055] flex items-end p-8 sm:p-10'>
              <FileWarning className='text-primary size-16 stroke-[1.25]' />
            </div>
            <div className='flex flex-col justify-center p-8 sm:p-12'>
              <CardHeader className='p-0'>
                <CardTitle className='text-4xl tracking-[-0.045em]'>
                  {title}
                </CardTitle>
              </CardHeader>
              <CardContent className='mt-5 space-y-6 p-0'>
                <p className='text-muted-foreground text-sm'>
                  {t(
                    'The administrator configured an external link for this document.'
                  )}
                </p>
                <Button
                  render={
                    <a
                      href={rawContent}
                      target='_blank'
                      rel='noopener noreferrer'
                    />
                  }
                >
                  {t('View document')}
                </Button>
              </CardContent>
            </div>
          </Card>
        </div>
      </PublicLayout>
    )
  }

  return (
    <PublicLayout showMainContainer={!contentIsHtml}>
      {contentIsHtml ? (
        <RichContent mode='html' htmlVariant='isolated' content={rawContent} />
      ) : (
        <div className='mx-auto grid max-w-7xl gap-8 py-8 lg:grid-cols-[15rem_minmax(0,1fr)] lg:py-16'>
          <aside className='lg:sticky lg:top-28 lg:self-start'>
            <p className='text-primary text-xs font-semibold tracking-[0.18em] uppercase'>
              {title}
            </p>
            <div className='bg-border mt-5 h-px' />
          </aside>
          <article className='app-panel rounded-[2rem] p-6 sm:p-10 lg:p-14'>
            <h1 className='mb-10 text-4xl font-semibold tracking-[-0.05em] sm:text-5xl'>
              {title}
            </h1>
            <RichContent
              mode='markdown'
              content={rawContent}
              className='prose-neutral dark:prose-invert max-w-none'
            />
          </article>
        </div>
      )}
    </PublicLayout>
  )
}
