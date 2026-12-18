import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { CopyButton } from '@/components/copy-button'
import {
  StaticDataTable,
  type StaticDataTableColumn,
} from '@/components/data-table'
import { Dialog } from '@/components/dialog'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { formatTimestampToDate } from '@/lib/format'

import { INVOICE_STATUS_CONFIG, INVOICE_TYPE_LABEL_KEYS } from '../constants'
import { useInvoiceDetail } from '../hooks/use-invoices'
import { formatInvoiceAmount } from '../lib/format'
import type { InvoiceItem } from '../types'

interface InvoiceDetailDialogProps {
  invoiceId: number | null
  onOpenChange: (open: boolean) => void
}

export function InvoiceDetailDialog(props: InvoiceDetailDialogProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const detail = useInvoiceDetail(props.invoiceId)
  const invoice = detail.data

  const itemColumns: StaticDataTableColumn<InvoiceItem>[] = [
    {
      id: 'order',
      header: t('Paid order'),
      cell: (item) => (
        <div className='min-w-0'>
          <div>
            {item.source_type === 'subscription'
              ? t('Subscription')
              : t('Wallet top-up')}
          </div>
          <div className='text-muted-foreground truncate font-mono text-xs'>
            {item.source_trade_no}
          </div>
        </div>
      ),
    },
    {
      id: 'paid_at',
      header: t('Paid at'),
      cell: (item) => formatTimestampToDate(item.paid_at),
    },
    {
      id: 'amount',
      header: t('Amount'),
      className: 'text-right',
      cellClassName: 'text-right font-mono tabular-nums',
      cell: (item) => formatInvoiceAmount(item.amount_cents, language),
    },
  ]

  let content: ReactNode
  if (detail.isLoading) {
    content = <LoadingState />
  } else if (detail.isError || !invoice) {
    content = <ErrorState onRetry={() => void detail.refetch()} />
  } else {
    const status = INVOICE_STATUS_CONFIG[invoice.status]
    const rows: { label: string; value: ReactNode }[] = [
      {
        label: t('Status'),
        value: status ? (
          <StatusBadge
            label={t(status.labelKey)}
            variant={status.variant}
            size='sm'
          />
        ) : (
          invoice.status
        ),
      },
      { label: t('Request number'), value: invoice.request_no },
      {
        label: t('Invoice type'),
        value: t(INVOICE_TYPE_LABEL_KEYS[invoice.invoice_type]),
      },
      { label: t('Organization name'), value: invoice.buyer_name },
      { label: t('Unified social credit code'), value: invoice.buyer_tax_id },
      { label: t('Invoice item'), value: invoice.item_name },
      {
        label: t('Amount'),
        value: formatInvoiceAmount(invoice.amount_cents, language),
      },
      { label: t('Sent to'), value: invoice.receive_email || '-' },
      {
        label: t('Requested at'),
        value: formatTimestampToDate(invoice.created_at),
      },
    ]
    if (invoice.invoice_number) {
      rows.push({
        label: t('Invoice number'),
        value: (
          <span className='inline-flex items-center gap-1'>
            {invoice.invoice_number}
            <CopyButton value={invoice.invoice_number} />
          </span>
        ),
      })
    }
    if (invoice.issued_at) {
      rows.push({
        label: t('Issued at'),
        value: formatTimestampToDate(invoice.issued_at),
      })
    }
    if (invoice.reject_reason) {
      rows.push({ label: t('Reason'), value: invoice.reject_reason })
    }
    if (invoice.user_remark) {
      rows.push({ label: t('Remark'), value: invoice.user_remark })
    }

    content = (
      <div className='space-y-4 py-2'>
        <dl className='grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm'>
          {rows.map((row) => (
            <div key={row.label} className='contents'>
              <dt className='text-muted-foreground'>{row.label}</dt>
              <dd className='min-w-0 break-all'>{row.value}</dd>
            </div>
          ))}
        </dl>
        <StaticDataTable
          columns={itemColumns}
          data={invoice.items}
          getRowKey={(item) => item.id}
        />
      </div>
    )
  }

  return (
    <Dialog
      open={props.invoiceId != null}
      onOpenChange={props.onOpenChange}
      title={t('Invoice request details')}
      contentClassName='sm:max-w-2xl'
      contentHeight='auto'
    >
      {content}
    </Dialog>
  )
}
