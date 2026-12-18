import { Building2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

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
import { useDebounce } from '@/hooks/use-debounce'
import { formatTimestampToDate } from '@/lib/format'

import { getAdminInvoiceTitleLicense } from '../../api'
import {
  INVOICE_ADMIN_PAGE_SIZE,
  INVOICE_TITLE_STATUS_CONFIG,
} from '../../constants'
import { useAdminInvoiceTitles } from '../../hooks/use-invoice-admin'
import { openInvoiceLicense } from '../../lib/license'
import type {
  AdminInvoiceTitle,
  InvoiceTitle,
  InvoiceTitleStatus,
} from '../../types'
import { InvoicePager } from '../invoice-pager'

const STATUS_FILTERS: InvoiceTitleStatus[] = ['pending', 'verified', 'rejected']

interface AdminInvoiceTitlesCardProps {
  canManage: boolean
  onVerify: (title: InvoiceTitle) => void
  onReject: (title: InvoiceTitle) => void
}

export function AdminInvoiceTitlesCard(props: AdminInvoiceTitlesCardProps) {
  const { t } = useTranslation()
  const [status, setStatus] = useState<string>('pending')
  const [keyword, setKeyword] = useState('')
  const [page, setPage] = useState(1)
  const debouncedKeyword = useDebounce(keyword.trim(), 400)
  const titles = useAdminInvoiceTitles({
    page,
    pageSize: INVOICE_ADMIN_PAGE_SIZE,
    status,
    keyword: debouncedKeyword,
  })
  const items = titles.data?.items ?? []

  const columns: StaticDataTableColumn<AdminInvoiceTitle>[] = [
    {
      id: 'organization',
      header: t('Organization'),
      cell: (title) => (
        <div className='min-w-0'>
          <div className='break-all'>{title.name}</div>
          <div className='text-muted-foreground font-mono text-xs'>
            {title.tax_id}
          </div>
          {title.verify_status === 'rejected' && title.reject_reason && (
            <div className='text-destructive text-xs'>
              {title.reject_reason}
            </div>
          )}
        </div>
      ),
    },
    {
      id: 'user',
      header: t('User'),
      cell: (title) => (
        <div className='min-w-0'>
          <div className='truncate'>{title.username || '-'}</div>
          <div className='text-muted-foreground text-xs'>
            ID: {title.user_id}
          </div>
        </div>
      ),
    },
    {
      id: 'updated',
      header: t('Submitted at'),
      cell: (title) => formatTimestampToDate(title.updated_at),
    },
    {
      id: 'status',
      header: t('Status'),
      cell: (title) => {
        const config = INVOICE_TITLE_STATUS_CONFIG[title.verify_status]
        return config ? (
          <StatusBadge
            label={t(config.labelKey)}
            variant={config.variant}
            size='sm'
          />
        ) : (
          title.verify_status
        )
      },
    },
    {
      id: 'actions',
      header: <span className='sr-only'>{t('Actions')}</span>,
      className: 'text-right',
      cellClassName: 'text-right',
      cell: (title) => (
        <div className='flex justify-end gap-1'>
          {title.license_attachment_id > 0 ? (
            <Button
              variant='ghost'
              size='sm'
              onClick={() =>
                void openInvoiceLicense(() =>
                  getAdminInvoiceTitleLicense(title.id)
                )
              }
            >
              {t('View certificate')}
            </Button>
          ) : (
            <span className='text-muted-foreground self-center px-2 text-xs'>
              {t('No certificate')}
            </span>
          )}
          {props.canManage && title.verify_status === 'pending' && (
            <Button
              variant='outline'
              size='sm'
              onClick={() => props.onVerify(title)}
            >
              {t('Approve')}
            </Button>
          )}
          {props.canManage && title.verify_status !== 'rejected' && (
            <Button
              variant='ghost'
              size='sm'
              className='text-destructive'
              onClick={() => props.onReject(title)}
            >
              {t('Reject')}
            </Button>
          )}
        </div>
      ),
    },
  ]

  let content
  if (titles.isLoading) {
    content = <LoadingState />
  } else if (titles.isError) {
    content = <ErrorState onRetry={() => void titles.refetch()} />
  } else if (items.length === 0) {
    content = (
      <EmptyState
        icon={Building2}
        title={t('No invoice titles')}
        description={t('Titles matching the filter appear here.')}
      />
    )
  } else {
    content = (
      <>
        <StaticDataTable
          columns={columns}
          data={items}
          getRowKey={(title) => title.id}
        />
        <InvoicePager
          page={page}
          pageSize={INVOICE_ADMIN_PAGE_SIZE}
          total={titles.data?.total ?? 0}
          onPageChange={setPage}
        />
      </>
    )
  }

  return (
    <TitledCard
      title={t('Invoice titles')}
      description={t(
        'Check that each name matches its unified social credit code, using the certificate when there is one and public registration records otherwise.'
      )}
      icon={<Building2 className='h-4 w-4' aria-hidden='true' />}
      iconTone='info'
      disableHoverEffect
      contentClassName='space-y-4'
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
              {t(INVOICE_TITLE_STATUS_CONFIG[value].labelKey)}
            </NativeSelectOption>
          ))}
        </NativeSelect>
        <Input
          type='search'
          aria-label={t('Search')}
          placeholder={t('Tax ID or organization name')}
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
