import { History } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
import {
  StaticDataTable,
  type StaticDataTableColumn,
} from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { TitledCard } from '@/components/ui/titled-card'
import { formatTimestampToDate } from '@/lib/format'

import {
  INVOICE_REQUEST_PAGE_SIZE,
  INVOICE_STATUS_CONFIG,
  INVOICE_TYPE_LABEL_KEYS,
} from '../constants'
import {
  useCancelInvoiceRequest,
  useInvoiceRequests,
} from '../hooks/use-invoices'
import { formatInvoiceAmount } from '../lib/format'
import type { Invoice } from '../types'
import { InvoiceDetailDialog } from './invoice-detail-dialog'
import { InvoicePager } from './invoice-pager'

export function InvoiceRequestsCard() {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const [page, setPage] = useState(1)
  const requests = useInvoiceRequests(page, INVOICE_REQUEST_PAGE_SIZE)
  const cancelRequest = useCancelInvoiceRequest()
  const [detailId, setDetailId] = useState<number | null>(null)
  const [cancelling, setCancelling] = useState<Invoice | null>(null)

  const items = requests.data?.items ?? []
  const total = requests.data?.total ?? 0

  const confirmCancel = async () => {
    if (!cancelling) return
    try {
      await cancelRequest.mutateAsync(cancelling.id)
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    setCancelling(null)
  }

  const columns: StaticDataTableColumn<Invoice>[] = [
    {
      id: 'request',
      header: t('Request number'),
      cell: (invoice) => (
        <div className='min-w-0'>
          <div className='font-mono text-xs'>{invoice.request_no}</div>
          <div className='text-muted-foreground text-xs'>
            {formatTimestampToDate(invoice.created_at)}
          </div>
        </div>
      ),
    },
    {
      id: 'buyer',
      header: t('Invoice title'),
      cell: (invoice) => (
        <div className='min-w-0'>
          <div className='truncate'>{invoice.buyer_name}</div>
          <div className='text-muted-foreground text-xs'>
            {t(INVOICE_TYPE_LABEL_KEYS[invoice.invoice_type])}
          </div>
        </div>
      ),
    },
    {
      id: 'amount',
      header: t('Amount'),
      className: 'text-right',
      cellClassName: 'text-right font-mono tabular-nums',
      cell: (invoice) => formatInvoiceAmount(invoice.amount_cents, language),
    },
    {
      id: 'status',
      header: t('Status'),
      cell: (invoice) => {
        const status = INVOICE_STATUS_CONFIG[invoice.status]
        return status ? (
          <StatusBadge
            label={t(status.labelKey)}
            variant={status.variant}
            size='sm'
          />
        ) : (
          invoice.status
        )
      },
    },
    {
      id: 'actions',
      header: <span className='sr-only'>{t('Actions')}</span>,
      className: 'text-right',
      cellClassName: 'text-right',
      cell: (invoice) => (
        <div className='flex justify-end gap-1'>
          <Button
            variant='ghost'
            size='sm'
            onClick={() => setDetailId(invoice.id)}
          >
            {t('Details')}
          </Button>
          {invoice.status === 'pending' && (
            <Button
              variant='ghost'
              size='sm'
              className='text-destructive'
              onClick={() => setCancelling(invoice)}
            >
              {t('Cancel request')}
            </Button>
          )}
        </div>
      ),
    },
  ]

  let content
  if (requests.isLoading) {
    content = <LoadingState />
  } else if (requests.isError) {
    content = <ErrorState onRetry={() => void requests.refetch()} />
  } else if (items.length === 0) {
    content = (
      <EmptyState
        icon={History}
        title={t('No invoice requests yet')}
        description={t(
          'Issued invoices are sent to the receiving email of each request.'
        )}
      />
    )
  } else {
    content = (
      <>
        <StaticDataTable
          columns={columns}
          data={items}
          getRowKey={(invoice) => invoice.id}
        />
        <InvoicePager
          page={page}
          pageSize={INVOICE_REQUEST_PAGE_SIZE}
          total={total}
          onPageChange={setPage}
        />
      </>
    )
  }

  return (
    <>
      <TitledCard
        title={t('Invoice requests')}
        description={t(
          'Issued invoices are sent to the receiving email of each request.'
        )}
        icon={<History className='h-4 w-4' aria-hidden='true' />}
        iconTone='chart-4'
        disableHoverEffect
        contentClassName='space-y-4'
      >
        {content}
      </TitledCard>

      <InvoiceDetailDialog
        invoiceId={detailId}
        onOpenChange={(open) => {
          if (!open) setDetailId(null)
        }}
      />

      <ConfirmDialog
        open={cancelling != null}
        onOpenChange={(open) => {
          if (!open) setCancelling(null)
        }}
        title={t('Cancel invoice request')}
        desc={t(
          'The orders of this request become available to invoice again.'
        )}
        confirmText={t('Cancel request')}
        destructive
        isLoading={cancelRequest.isPending}
        handleConfirm={() => void confirmCancel()}
      />
    </>
  )
}
