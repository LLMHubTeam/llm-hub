import { FileText, Receipt } from 'lucide-react'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import {
  StaticDataTable,
  type StaticDataTableColumn,
} from '@/components/data-table'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import { TitledCard } from '@/components/ui/titled-card'
import { getPaymentMethodName } from '@/features/wallet/lib/billing'
import { formatDateStr, formatTimestampToDate } from '@/lib/format'

import { formatInvoiceAmount, sumInvoiceCents } from '../lib/format'
import type { InvoiceableOrder } from '../types'

interface InvoiceableOrdersCardProps {
  orders: InvoiceableOrder[]
  loading?: boolean
  error?: boolean
  onRetry?: () => void
  selected: ReadonlySet<string>
  onSelectedChange: (selected: Set<string>) => void
  onRequest: () => void
}

export function InvoiceableOrdersCard(props: InvoiceableOrdersCardProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const selectedCount = props.orders.filter((order) =>
    props.selected.has(order.trade_no)
  ).length
  const allSelected =
    props.orders.length > 0 && selectedCount === props.orders.length
  const selectedCents = sumInvoiceCents(props.orders, props.selected)

  const toggleOrder = (tradeNo: string, checked: boolean) => {
    const next = new Set(props.selected)
    if (checked) {
      next.add(tradeNo)
    } else {
      next.delete(tradeNo)
    }
    props.onSelectedChange(next)
  }

  const toggleAll = (checked: boolean) => {
    props.onSelectedChange(
      checked ? new Set(props.orders.map((order) => order.trade_no)) : new Set()
    )
  }

  const columns: StaticDataTableColumn<InvoiceableOrder>[] = [
    {
      id: 'select',
      header: (
        <Checkbox
          checked={allSelected}
          indeterminate={selectedCount > 0 && !allSelected}
          onCheckedChange={(checked) => toggleAll(checked === true)}
          aria-label={t('Select all orders')}
        />
      ),
      className: 'w-10',
      cell: (order) => (
        <Checkbox
          checked={props.selected.has(order.trade_no)}
          onCheckedChange={(checked) =>
            toggleOrder(order.trade_no, checked === true)
          }
          aria-label={t('Select order {{tradeNo}}', {
            tradeNo: order.trade_no,
          })}
        />
      ),
    },
    {
      id: 'order',
      header: t('Paid order'),
      cell: (order) => (
        <div className='min-w-0'>
          <div className='font-medium'>
            {order.source_type === 'subscription'
              ? t('Subscription: {{plan}}', {
                  plan: order.plan_title || t('Plan'),
                })
              : t('Wallet top-up')}
          </div>
          <div className='text-muted-foreground truncate font-mono text-xs'>
            {order.trade_no}
          </div>
        </div>
      ),
    },
    {
      id: 'payment',
      header: t('Payment method'),
      cell: (order) => getPaymentMethodName(order.payment_method, t),
    },
    {
      id: 'paid_at',
      header: t('Paid at'),
      cell: (order) => formatTimestampToDate(order.paid_at),
    },
    {
      id: 'deadline',
      header: t('Invoice by'),
      cell: (order) => formatDateStr(new Date(order.deadline * 1000)),
    },
    {
      id: 'amount',
      header: t('Amount'),
      className: 'text-right',
      cellClassName: 'text-right font-mono tabular-nums',
      cell: (order) => formatInvoiceAmount(order.amount_cents, language),
    },
  ]

  let content: ReactNode
  if (props.loading) {
    content = <LoadingState />
  } else if (props.error) {
    content = <ErrorState onRetry={props.onRetry} />
  } else if (props.orders.length === 0) {
    content = (
      <EmptyState
        icon={FileText}
        title={t('No orders to invoice')}
        description={t(
          'Orders paid by Alipay or WeChat Pay appear here until their invoicing deadline.'
        )}
      />
    )
  } else {
    content = (
      <StaticDataTable
        columns={columns}
        data={props.orders}
        getRowKey={(order) => order.trade_no}
      />
    )
  }

  return (
    <TitledCard
      title={t('Orders to invoice')}
      description={t('Select the orders to put on one invoice')}
      icon={<Receipt className='h-4 w-4' aria-hidden='true' />}
      iconTone='success'
      disableHoverEffect
      contentClassName='space-y-4'
    >
      {content}
      {props.orders.length > 0 && (
        <div className='flex flex-col gap-3 border-t pt-4 sm:flex-row sm:items-center sm:justify-between'>
          <div className='text-sm' aria-live='polite'>
            {t('Selected {{selected}} orders, total {{amount}}', {
              selected: selectedCount,
              amount: formatInvoiceAmount(selectedCents, language),
            })}
          </div>
          <Button
            onClick={props.onRequest}
            disabled={selectedCount === 0}
            className='w-full sm:w-auto'
          >
            {t('Request invoice')}
          </Button>
        </div>
      )}
    </TitledCard>
  )
}
