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
import { Button } from '@/components/ui/button'
import { formatTimestampToDate } from '@/lib/format'

import { getAdminInvoiceTitleLicense } from '../../api'
import {
  INVOICE_STATUS_CONFIG,
  INVOICE_TITLE_STATUS_CONFIG,
  INVOICE_TYPE_LABEL_KEYS,
} from '../../constants'
import { useAdminInvoiceDetail } from '../../hooks/use-invoice-admin'
import { formatInvoiceAmount, joinInvoiceFields } from '../../lib/format'
import { openInvoiceLicense } from '../../lib/license'
import type { AdminInvoice, InvoiceItem, InvoiceTitle } from '../../types'

interface AdminInvoiceDetailDialogProps {
  invoiceId: number | null
  onOpenChange: (open: boolean) => void
  canManage: boolean
  onIssue: (invoice: AdminInvoice) => void
  onReject: (invoice: AdminInvoice) => void
  onVoid: (invoice: AdminInvoice) => void
  onVerifyTitle: (title: InvoiceTitle) => void
  onRejectTitle: (title: InvoiceTitle) => void
}

interface DetailRow {
  label: string
  value: ReactNode
  /** Text copied into the tax bureau form; omitted for display-only rows. */
  copy?: string
}

export function AdminInvoiceDetailDialog(props: AdminInvoiceDetailDialogProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const detail = useAdminInvoiceDetail(props.invoiceId)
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
  let footer: ReactNode
  if (detail.isLoading) {
    content = <LoadingState />
  } else if (detail.isError || !invoice) {
    content = <ErrorState onRetry={() => void detail.refetch()} />
  } else {
    const status = INVOICE_STATUS_CONFIG[invoice.status]
    const title = invoice.title
    const titleStatus = title
      ? INVOICE_TITLE_STATUS_CONFIG[title.verify_status]
      : undefined
    const titleVerified = title?.verify_status === 'verified'
    const addressPhone = joinInvoiceFields(
      invoice.buyer_address,
      invoice.buyer_phone
    )
    const bankAccount = joinInvoiceFields(
      invoice.buyer_bank_name,
      invoice.buyer_bank_account
    )

    const buyerRows: DetailRow[] = [
      {
        label: t('Invoice type'),
        value: t(INVOICE_TYPE_LABEL_KEYS[invoice.invoice_type]),
      },
      {
        label: t('Organization name'),
        value: invoice.buyer_name,
        copy: invoice.buyer_name,
      },
      {
        label: t('Unified social credit code'),
        value: <span className='font-mono'>{invoice.buyer_tax_id}</span>,
        copy: invoice.buyer_tax_id,
      },
      {
        label: t('Address and phone'),
        value: addressPhone || '-',
        copy: addressPhone || undefined,
      },
      {
        label: t('Bank and account'),
        value: bankAccount || '-',
        copy: bankAccount || undefined,
      },
      {
        label: t('Invoice item'),
        value: invoice.item_name,
        copy: invoice.item_name,
      },
      {
        label: t('Amount'),
        value: formatInvoiceAmount(invoice.amount_cents, language),
        copy: (invoice.amount_cents / 100).toFixed(2),
      },
      {
        label: t('Send to'),
        value: invoice.receive_email || '-',
        copy: invoice.receive_email || undefined,
      },
    ]

    const requestRows: DetailRow[] = [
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
      {
        label: t('Request number'),
        value: <span className='font-mono'>{invoice.request_no}</span>,
        copy: invoice.request_no,
      },
      {
        label: t('User'),
        value: `${invoice.username || '-'} (ID: ${invoice.user_id})`,
      },
      {
        label: t('Requested at'),
        value: formatTimestampToDate(invoice.created_at),
      },
    ]
    if (invoice.user_remark) {
      requestRows.push({ label: t('Remark'), value: invoice.user_remark })
    }
    if (invoice.invoice_number) {
      requestRows.push({
        label: t('Invoice number'),
        value: <span className='font-mono'>{invoice.invoice_number}</span>,
        copy: invoice.invoice_number,
      })
    }
    if (invoice.issued_at) {
      requestRows.push({
        label: t('Issued at'),
        value: formatTimestampToDate(invoice.issued_at),
      })
    }
    if (invoice.reject_reason) {
      requestRows.push({ label: t('Reason'), value: invoice.reject_reason })
    }

    const renderRows = (rows: DetailRow[]) => (
      <dl className='grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 text-sm'>
        {rows.map((row) => (
          <div key={row.label} className='contents'>
            <dt className='text-muted-foreground'>{row.label}</dt>
            <dd className='flex min-w-0 items-center gap-1 break-all'>
              <span className='min-w-0'>{row.value}</span>
              {row.copy && <CopyButton value={row.copy} size='icon' />}
            </dd>
          </div>
        ))}
      </dl>
    )

    content = (
      <div className='space-y-5 py-2'>
        <section className='space-y-2'>
          <h3 className='text-sm font-medium'>{t('Buyer')}</h3>
          {renderRows(buyerRows)}
        </section>

        <section
          className='space-y-2 rounded-lg border p-3'
          aria-label={t('Invoice title review')}
        >
          <div className='flex flex-wrap items-center justify-between gap-2'>
            <div className='flex flex-wrap items-center gap-2 text-sm'>
              <span className='font-medium'>{t('Invoice title review')}</span>
              {titleStatus && (
                <StatusBadge
                  label={t(titleStatus.labelKey)}
                  variant={titleStatus.variant}
                  size='sm'
                />
              )}
            </div>
            {title && (
              <div className='flex flex-wrap gap-2'>
                {title.license_attachment_id > 0 && (
                  <Button
                    variant='outline'
                    size='sm'
                    onClick={() =>
                      void openInvoiceLicense(() =>
                        getAdminInvoiceTitleLicense(title.id)
                      )
                    }
                  >
                    {t('View certificate')}
                  </Button>
                )}
                {props.canManage && title.verify_status === 'pending' && (
                  <Button size='sm' onClick={() => props.onVerifyTitle(title)}>
                    {t('Approve title')}
                  </Button>
                )}
                {props.canManage && title.verify_status !== 'rejected' && (
                  <Button
                    variant='ghost'
                    size='sm'
                    className='text-destructive'
                    onClick={() => props.onRejectTitle(title)}
                  >
                    {t('Reject title')}
                  </Button>
                )}
              </div>
            )}
          </div>
          {!title && (
            <p className='text-muted-foreground text-sm'>
              {t('The user deleted this invoice title.')}
            </p>
          )}
          {title && title.license_attachment_id === 0 && (
            <p className='text-muted-foreground text-sm'>
              {t(
                'No certificate was uploaded. Check the name and unified social credit code against public registration records.'
              )}
            </p>
          )}
          {title?.verify_status === 'rejected' && title.reject_reason && (
            <p className='text-destructive text-sm'>
              {t('Review rejected: {{reason}}', {
                reason: title.reject_reason,
              })}
            </p>
          )}
        </section>

        <section className='space-y-2'>
          <h3 className='text-sm font-medium'>{t('Invoice request')}</h3>
          {renderRows(requestRows)}
        </section>

        <StaticDataTable
          columns={itemColumns}
          data={invoice.items}
          getRowKey={(item) => item.id}
        />
      </div>
    )

    if (props.canManage && invoice.status === 'pending') {
      footer = (
        <>
          {!titleVerified && (
            <span className='text-muted-foreground me-auto text-sm'>
              {t('Approve the invoice title before issuing.')}
            </span>
          )}
          <Button variant='outline' onClick={() => props.onReject(invoice)}>
            {t('Reject')}
          </Button>
          <Button
            disabled={!titleVerified}
            onClick={() => props.onIssue(invoice)}
          >
            {t('Mark as issued')}
          </Button>
        </>
      )
    } else if (props.canManage && invoice.status === 'issued') {
      footer = (
        <Button variant='outline' onClick={() => props.onVoid(invoice)}>
          {t('Void invoice')}
        </Button>
      )
    }
  }

  return (
    <Dialog
      open={props.invoiceId != null}
      onOpenChange={props.onOpenChange}
      title={t('Invoice request details')}
      contentClassName='sm:max-w-2xl'
      contentHeight='auto'
      footer={footer}
    >
      {content}
    </Dialog>
  )
}
