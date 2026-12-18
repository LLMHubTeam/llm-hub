import { Download, Inbox } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  StaticDataTable,
  type StaticDataTableColumn,
} from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Button } from '@/components/ui/button'
import { Input } from '@/components/ui/input'
import { NativeSelect, NativeSelectOption } from '@/components/ui/native-select'
import { TitledCard } from '@/components/ui/titled-card'
import { downloadCsv } from '@/features/usage-logs/lib/export'
import { useDebounce } from '@/hooks/use-debounce'
import dayjs from '@/lib/dayjs'
import { formatTimestampToDate } from '@/lib/format'
import { handleServerError } from '@/lib/handle-server-error'

import { exportAdminInvoices } from '../../api'
import {
  INVOICE_ADMIN_PAGE_SIZE,
  INVOICE_STATUS_CONFIG,
  INVOICE_TITLE_STATUS_CONFIG,
  INVOICE_TYPE_LABEL_KEYS,
} from '../../constants'
import { useAdminInvoices } from '../../hooks/use-invoice-admin'
import { buildInvoiceCsvLines } from '../../lib/export'
import { formatInvoiceAmount } from '../../lib/format'
import type { AdminInvoice, InvoiceStatus } from '../../types'
import { InvoicePager } from '../invoice-pager'

const STATUS_FILTERS: InvoiceStatus[] = [
  'pending',
  'issued',
  'rejected',
  'cancelled',
  'voided',
]

interface AdminInvoiceRequestsCardProps {
  onOpenDetail: (invoice: AdminInvoice) => void
}

export function AdminInvoiceRequestsCard(props: AdminInvoiceRequestsCardProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const [status, setStatus] = useState<string>('pending')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const [exporting, setExporting] = useState(false)
  const debouncedKeyword = useDebounce(keyword.trim(), 400)
  const requests = useAdminInvoices({
    page,
    pageSize: INVOICE_ADMIN_PAGE_SIZE,
    status,
    keyword: debouncedKeyword,
  })
  const items = requests.data?.items ?? []

  const exportCsv = async () => {
    setExporting(true)
    try {
      const result = await exportAdminInvoices({
        status,
        keyword: debouncedKeyword,
      })
      downloadCsv(
        `invoice-requests-${dayjs().format('YYYYMMDD-HHmmss')}.csv`,
        buildInvoiceCsvLines(result.items, t)
      )
      if (result.truncated) {
        toast.warning(
          t(
            'Only the newest {{total}} requests were exported. Narrow the filter to export the rest.',
            { total: result.items.length }
          )
        )
      }
    } catch (error) {
      handleServerError(error)
    } finally {
      setExporting(false)
    }
  }

  const columns: StaticDataTableColumn<AdminInvoice>[] = [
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
      id: 'user',
      header: t('User'),
      cell: (invoice) => (
        <div className='min-w-0'>
          <div className='truncate'>{invoice.username || '-'}</div>
          <div className='text-muted-foreground text-xs'>
            ID: {invoice.user_id}
          </div>
        </div>
      ),
    },
    {
      id: 'buyer',
      header: t('Invoice title'),
      cell: (invoice) => {
        const titleStatus = invoice.title_verify_status
          ? INVOICE_TITLE_STATUS_CONFIG[invoice.title_verify_status]
          : undefined
        return (
          <div className='min-w-0 space-y-1'>
            <div className='truncate'>{invoice.buyer_name}</div>
            <div className='text-muted-foreground flex flex-wrap items-center gap-2 text-xs'>
              <span>{t(INVOICE_TYPE_LABEL_KEYS[invoice.invoice_type])}</span>
              {invoice.status === 'pending' && titleStatus && (
                <StatusBadge
                  label={t(titleStatus.labelKey)}
                  variant={titleStatus.variant}
                  size='sm'
                />
              )}
            </div>
          </div>
        )
      },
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
        const config = INVOICE_STATUS_CONFIG[invoice.status]
        return config ? (
          <StatusBadge
            label={t(config.labelKey)}
            variant={config.variant}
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
        <Button
          variant={invoice.status === 'pending' ? 'outline' : 'ghost'}
          size='sm'
          onClick={() => props.onOpenDetail(invoice)}
        >
          {invoice.status === 'pending' ? t('Handle') : t('Details')}
        </Button>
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
        icon={Inbox}
        title={t('No invoice requests')}
        description={t('Requests matching the filter appear here.')}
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
          pageSize={INVOICE_ADMIN_PAGE_SIZE}
          total={requests.data?.total ?? 0}
          onPageChange={setPage}
        />
      </>
    )
  }

  return (
    <TitledCard
      title={t('Invoice requests')}
      description={t(
        'Issue each invoice in the tax bureau system, then record its number here and email it to the user.'
      )}
      icon={<Inbox className='h-4 w-4' aria-hidden='true' />}
      iconTone='chart-4'
      disableHoverEffect
      contentClassName='space-y-4'
      action={
        <Button
          variant='outline'
          size='sm'
          className='w-full gap-2 sm:w-auto'
          disabled={exporting}
          onClick={() => void exportCsv()}
        >
          <Download className='h-4 w-4' aria-hidden='true' />
          {t('Export CSV')}
        </Button>
      }
    >
      <div className='flex flex-col gap-2 sm:flex-row'>
        <NativeSelect
          aria-label={t('Status')}
          value={status}
          onChange={(event) => {
            setStatus(event.target.value)
            setPage(1)
          }}
          className='sm:w-40'
        >
          <NativeSelectOption value=''>{t('All statuses')}</NativeSelectOption>
          {STATUS_FILTERS.map((value) => (
            <NativeSelectOption key={value} value={value}>
              {t(INVOICE_STATUS_CONFIG[value].labelKey)}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Input
          type='search'
          aria-label={t('Search')}
          placeholder={t(
            'Request number, invoice number, tax ID or organization name'
          )}
          value={keyword}
          onChange={(event) => {
            setKeyword(event.target.value)
            setPage(1)
          }}
          className='sm:max-w-sm'
        />
      </div>
      {content}
    </TitledCard>
  )
}
