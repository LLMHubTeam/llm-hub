import { Link } from '@tanstack/react-router'
import { ArrowRight, ArrowUpRight, ChevronRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { PublicLayout } from '@/components/layout'
import { Footer } from '@/components/layout/components/footer'
import { LoadingState } from '@/components/loading-state'
import { buttonVariants } from '@/components/ui/button'
import { SHOWCASE_MODELS } from '@/features/home/lib/showcase-models'
import { ModelPriceCell } from '@/features/pricing/components/model-price-cell'
import { SORT_OPTIONS } from '@/features/pricing/constants'
import { usePricingData } from '@/features/pricing/hooks/use-pricing-data'
import { sortModels } from '@/features/pricing/lib/filters'
import { useStatus } from '@/hooks/use-status'
import { getLobeIcon } from '@/lib/lobe-icon'
import { getModuleAccessFromStatus } from '@/lib/nav-modules'
import { useAuthStore } from '@/stores/auth-store'

import '@/styles/home-landing.css'

import { apifoxOrigin, families, useDocsUrl, type FamilyPath } from './families'
import { ModelLinks } from './ModelLinks'

function FamilyPricing(props: {
  family: (typeof families)[FamilyPath]['family']
}) {
  const { t } = useTranslation()
  const { models, priceRate, usdExchangeRate, isLoading, error, refetch } =
    usePricingData()
  if (isLoading) return <LoadingState />
  if (error) {
    return (
      <ErrorState
        title={t('Failed to load models')}
        onRetry={() => void refetch()}
      />
    )
  }
  const matches = models.filter((model) =>
    model.model_name.toLowerCase().startsWith(`${props.family}-`)
  )
  if (!matches.length) return <EmptyState title={t('No models available')} />
  const preview = sortModels(matches, SORT_OPTIONS.DEFAULT).slice(0, 4)
  return (
    <section className='min-w-0 rounded-2xl border border-(--hl-card-border) bg-(--hl-card-bg) px-5 sm:px-7'>
      <div className='flex flex-wrap items-center justify-between gap-2 py-5'>
        <h2 className='text-xl font-semibold'>{t('Model Pricing')}</h2>
        <Link
          to='/pricing'
          search={{ search: props.family }}
          className='inline-flex items-center gap-1.5 text-sm font-medium text-(--hl-blue) hover:underline'
        >
          {t('See full pricing')}
          <ArrowRight aria-hidden='true' className='size-4' />
        </Link>
      </div>
      <ul>
        {preview.map((model) => (
          <li key={model.model_name} className='border-t border-(--hl-line)'>
            <Link
              to='/pricing/$modelId'
              params={{ modelId: model.model_name }}
              className='group grid grid-cols-[1fr_auto] items-center gap-x-3 gap-y-2 py-4 sm:grid-cols-[minmax(0,1fr)_minmax(0,1.2fr)_auto]'
            >
              <span className='font-mono text-sm font-medium wrap-anywhere group-hover:text-(--hl-blue)'>
                {model.model_name}
              </span>
              <span className='col-span-2 min-w-0 sm:col-span-1'>
                <ModelPriceCell
                  model={model}
                  options={{ priceRate, usdExchangeRate }}
                  showExpression={false}
                />
              </span>
              <ChevronRight
                aria-hidden='true'
                className='col-start-2 row-start-1 size-4 text-(--hl-muted) group-hover:text-(--hl-blue) sm:col-start-3'
              />
            </Link>
          </li>
        ))}
      </ul>
    </section>
  )
}

export function ModelFamilyPage(props: { path: FamilyPath }) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const signedIn = useAuthStore((state) => !!state.auth.user)
  const pricing = getModuleAccessFromStatus(status, 'pricing')
  const canBrowse =
    status && pricing.enabled && (!pricing.requireAuth || signedIn)
  const { family, name, doc } = families[props.path]
  const docsUrl = useDocsUrl()
  const description = {
    claude: t(
      'Call Claude models with one API key. Use them to review code changes, trace a bug across files or compare two versions of a long document.'
    ),
    gpt: t(
      'Call GPT models with one API key through an OpenAI-compatible API. Use them to build a support assistant that classifies tickets, extracts order details and drafts replies.'
    ),
    gemini: t(
      'Call Gemini models with one API key. Give them images and text together to read charts, extract fields from receipts or answer questions about screenshots.'
    ),
  }
  return (
    <PublicLayout showMainContainer={false}>
      <main className='hl'>
        <div className='hl-hero'>
          <div className='hl-wrap grid items-center gap-8 py-9 lg:min-h-[540px] lg:grid-cols-[2fr_3fr] lg:gap-14 lg:py-16'>
            <div>
              <h1 className='flex items-center gap-3 text-4xl font-bold tracking-tight sm:text-5xl xl:text-6xl'>
                <span aria-hidden='true'>
                  {getLobeIcon(SHOWCASE_MODELS[family].icon, 40)}
                </span>
                {name}
              </h1>
              <p className='mt-5 max-w-lg text-base leading-relaxed text-(--hl-muted) sm:text-lg'>
                {description[family]}
              </p>
              <div className='mt-7 flex flex-wrap gap-3'>
                {(signedIn || status?.register_enabled) && (
                  <Link
                    className={buttonVariants({ size: 'lg' })}
                    to={signedIn ? '/keys' : '/sign-up'}
                  >
                    {signedIn ? t('Get Your API Key') : t('Create account')}
                  </Link>
                )}
                {docsUrl && (
                  <a
                    className={buttonVariants({
                      variant: 'outline',
                      size: 'lg',
                    })}
                    href={
                      docsUrl === apifoxOrigin ? `${docsUrl}/${doc}` : docsUrl
                    }
                    target='_blank'
                    rel='noopener noreferrer'
                  >
                    {t('footer.columns.docs.links.apiDocs')}
                    <ArrowUpRight aria-hidden='true' />
                  </a>
                )}
              </div>
            </div>
            {canBrowse && <FamilyPricing family={family} />}
          </div>
        </div>
        <ModelLinks />
      </main>
      <Footer />
    </PublicLayout>
  )
}
