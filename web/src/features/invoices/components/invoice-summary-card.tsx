import { CheckCircle2, Clock, Receipt } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { IconBadge, type IconBadgeTone } from '@/components/ui/icon-badge'
import { Skeleton } from '@/components/ui/skeleton'

import { formatInvoiceAmount } from '../lib/format'
import type { InvoiceSummary } from '../types'

interface InvoiceSummaryCardProps {
  summary?: InvoiceSummary
  loading?: boolean
}

export function InvoiceSummaryCard(props: InvoiceSummaryCardProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language

  if (props.loading || !props.summary) {
    return (
      <div className='grid grid-cols-3 divide-x rounded-lg border'>
        {['invoiceable', 'pending', 'issued'].map((key) => (
          <div key={key} className='min-w-0 px-2.5 py-2.5 sm:px-5 sm:py-4'>
            <Skeleton className='h-3.5 w-full' />
            <Skeleton className='mt-2 h-6 w-full sm:h-7' />
          </div>
        ))}
      </div>
    )
  }

  const stats: {
    label: string
    value: string
    description: string
    icon: typeof Receipt
    tone: IconBadgeTone
  }[] = [
    {
      label: t('Available to invoice'),
      value: formatInvoiceAmount(props.summary.invoiceable_cents, language),
      description: t('Orders: {{total}}', {
        total: props.summary.invoiceable_count,
      }),
      icon: Receipt,
      tone: 'success',
    },
    {
      label: t('Processing'),
      value: formatInvoiceAmount(props.summary.pending_cents, language),
      description: t('Waiting for the invoice to be issued'),
      icon: Clock,
      tone: 'warning',
    },
    {
      label: t('Issued'),
      value: formatInvoiceAmount(props.summary.issued_cents, language),
      description: t('Invoices already issued'),
      icon: CheckCircle2,
      tone: 'info',
    },
  ]

  return (
    <div className='grid grid-cols-3 divide-x rounded-lg border'>
      {stats.map((item) => (
        <div key={item.label} className='min-w-0 px-2.5 py-2.5 sm:px-5 sm:py-4'>
          <div className='flex items-center gap-1.5 sm:gap-2.5'>
            <IconBadge tone={item.tone} size='stat'>
              <item.icon aria-hidden='true' />
            </IconBadge>
            <div className='text-muted-foreground truncate text-[11px] font-medium tracking-wider uppercase sm:text-xs'>
              {item.label}
            </div>
          </div>
          <div className='text-foreground mt-1.5 font-mono text-sm font-bold tracking-tight break-all tabular-nums sm:mt-2.5 sm:text-2xl'>
            {item.value}
          </div>
          <div className='text-muted-foreground/60 mt-1 hidden text-xs md:block'>
            {item.description}
          </div>
        </div>
      ))}
    </div>
  )
}
