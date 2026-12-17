import { Link } from '@tanstack/react-router'
import { ArrowLeft, FileX } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { EmptyState } from '@/components/empty-state'
import { SectionPageLayout } from '@/components/layout'
import { Button } from '@/components/ui/button'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useStatus } from '@/hooks/use-status'

import { InvoiceRequestDialog } from './components/invoice-request-dialog'
import { InvoiceRequestsCard } from './components/invoice-requests-card'
import { InvoiceSummaryCard } from './components/invoice-summary-card'
import { InvoiceTitleDialog } from './components/invoice-title-dialog'
import { InvoiceTitlesCard } from './components/invoice-titles-card'
import { InvoiceableOrdersCard } from './components/invoiceable-orders-card'
import {
  useInvoiceOverview,
  useInvoiceTitles,
  useInvoiceableOrders,
} from './hooks/use-invoices'
import { sumInvoiceCents } from './lib/format'

type InvoiceTab = 'orders' | 'requests' | 'titles'

function InvoicesContent() {
  const { t } = useTranslation()
  const overview = useInvoiceOverview()
  const orders = useInvoiceableOrders()
  const titles = useInvoiceTitles()
  const [tab, setTab] = useState<InvoiceTab>('orders')
  const [selected, setSelected] = useState<Set<string>>(new Set())
  const [requestOpen, setRequestOpen] = useState(false)
  const [titleDialogOpen, setTitleDialogOpen] = useState(false)

  const orderList = orders.data ?? []
  // Orders that left the list (invoiced elsewhere, past the deadline) drop
  // out of the selection on the next refresh.
  const selectedTradeNos = orderList
    .filter((order) => selected.has(order.trade_no))
    .map((order) => order.trade_no)

  return (
    <div className='mx-auto flex w-full max-w-7xl flex-col gap-4 sm:gap-5'>
      <InvoiceSummaryCard
        summary={overview.data?.summary}
        loading={overview.isLoading}
      />

      <Tabs
        value={tab}
        onValueChange={(value) => setTab(value as InvoiceTab)}
        className='gap-4'
      >
        <TabsList>
          <TabsTrigger value='orders'>{t('Orders to invoice')}</TabsTrigger>
          <TabsTrigger value='requests'>{t('Invoice requests')}</TabsTrigger>
          <TabsTrigger value='titles'>{t('Invoice titles')}</TabsTrigger>
        </TabsList>
        <TabsContent value='orders'>
          <InvoiceableOrdersCard
            orders={orderList}
            loading={orders.isLoading}
            error={orders.isError}
            onRetry={() => void orders.refetch()}
            selected={selected}
            onSelectedChange={setSelected}
            onRequest={() => setRequestOpen(true)}
          />
        </TabsContent>
        <TabsContent value='requests'>
          <InvoiceRequestsCard />
        </TabsContent>
        <TabsContent value='titles'>
          <InvoiceTitlesCard
            titles={titles.data ?? []}
            loading={titles.isLoading}
            error={titles.isError}
            onRetry={() => void titles.refetch()}
          />
        </TabsContent>
      </Tabs>

      <InvoiceRequestDialog
        open={requestOpen}
        onOpenChange={setRequestOpen}
        tradeNos={selectedTradeNos}
        amountCents={sumInvoiceCents(orderList, selected)}
        titles={titles.data ?? []}
        overview={overview.data}
        onSubmitted={() => {
          setSelected(new Set())
          setTab('requests')
        }}
        onAddTitle={() => {
          setRequestOpen(false)
          setTitleDialogOpen(true)
        }}
      />

      <InvoiceTitleDialog
        open={titleDialogOpen}
        onOpenChange={setTitleDialogOpen}
      />
    </div>
  )
}

export function Invoices() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const enabled = status?.invoice_enabled === true

  return (
    <SectionPageLayout>
      <SectionPageLayout.Title>{t('Invoices')}</SectionPageLayout.Title>
      <SectionPageLayout.Actions>
        <Button variant='outline' size='sm' render={<Link to='/wallet' />}>
          <ArrowLeft className='h-4 w-4' aria-hidden='true' />
          {t('Wallet')}
        </Button>
      </SectionPageLayout.Actions>
      <SectionPageLayout.Content>
        {enabled ? (
          <InvoicesContent />
        ) : (
          <EmptyState
            icon={FileX}
            title={t('Invoicing is not available')}
            description={t('Contact the administrator if you need an invoice.')}
          />
        )}
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}
