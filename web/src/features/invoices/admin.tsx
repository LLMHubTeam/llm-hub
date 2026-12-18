import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { SectionPageLayout } from '@/components/layout'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsContent, TabsList, TabsTrigger } from '@/components/ui/tabs'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { useAuthStore } from '@/stores/auth-store'

import { AdminInvoiceDetailDialog } from './components/admin/admin-invoice-detail-dialog'
import { AdminInvoiceRequestsCard } from './components/admin/admin-invoice-requests-card'
import { AdminInvoiceTitlesCard } from './components/admin/admin-invoice-titles-card'
import { InvoiceIssueDialog } from './components/admin/invoice-issue-dialog'
import { InvoiceReasonDialog } from './components/admin/invoice-reason-dialog'
import {
  useInvoiceAdminStats,
  useRejectInvoice,
  useRejectInvoiceTitle,
  useVerifyInvoiceTitle,
  useVoidInvoice,
} from './hooks/use-invoice-admin'
import type { AdminInvoice, InvoiceTitle } from './types'

type ReviewTab = 'requests' | 'titles'

type ReasonTarget =
  | { kind: 'reject'; invoice: AdminInvoice }
  | { kind: 'void'; invoice: AdminInvoice }
  | { kind: 'reject-title'; title: InvoiceTitle }

function PendingCount(props: { count?: number }) {
  if (!props.count) return null
  return (
    <Badge variant='secondary' className='ms-1 tabular-nums'>
      {props.count}
    </Badge>
  )
}

/** Administrator review of invoice titles and invoice requests. */
export function InvoiceAdmin() {
  const { t } = useTranslation()
  const user = useAuthStore((state) => state.auth.user)
  const canManage = hasPermission(
    user,
    ADMIN_PERMISSION_RESOURCES.INVOICE,
    ADMIN_PERMISSION_ACTIONS.MANAGE
  )
  const stats = useInvoiceAdminStats()
  const rejectInvoice = useRejectInvoice()
  const voidInvoice = useVoidInvoice()
  const verifyTitle = useVerifyInvoiceTitle()
  const rejectTitle = useRejectInvoiceTitle()
  const [tab, setTab] = useState<ReviewTab>('requests')
  const [detailId, setDetailId] = useState<number | null>(null)
  const [issuing, setIssuing] = useState<AdminInvoice | null>(null)
  const [verifying, setVerifying] = useState<InvoiceTitle | null>(null)
  const [reasonTarget, setReasonTarget] = useState<ReasonTarget | null>(null)

  const confirmVerify = async () => {
    if (!verifying) return
    try {
      await verifyTitle.mutateAsync(verifying.id)
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    setVerifying(null)
  }

  const submitReason = (reason: string) => {
    switch (reasonTarget?.kind) {
      case 'reject':
        return rejectInvoice.mutateAsync({
          id: reasonTarget.invoice.id,
          reason,
        })
      case 'void':
        return voidInvoice.mutateAsync({ id: reasonTarget.invoice.id, reason })
      case 'reject-title':
        return rejectTitle.mutateAsync({ id: reasonTarget.title.id, reason })
      default:
        return Promise.resolve()
    }
  }

  let reasonDialog = {
    title: '',
    description: '',
    confirmText: '',
  }
  if (reasonTarget?.kind === 'reject') {
    reasonDialog = {
      title: t('Reject invoice request'),
      description: t(
        'Reject {{requestNo}}. Its orders become available to invoice again.',
        { requestNo: reasonTarget.invoice.request_no }
      ),
      confirmText: t('Reject'),
    }
  } else if (reasonTarget?.kind === 'void') {
    reasonDialog = {
      title: t('Void invoice'),
      description: t(
        'Record that invoice {{invoiceNumber}} was reversed in the tax bureau system. Its orders become available to invoice again until their deadline.',
        { invoiceNumber: reasonTarget.invoice.invoice_number }
      ),
      confirmText: t('Void invoice'),
    }
  } else if (reasonTarget?.kind === 'reject-title') {
    reasonDialog = {
      title: t('Reject invoice title'),
      description: t(
        'Reject {{name}}. Its pending invoice requests are rejected with the same reason, and the user must correct the title to submit it again.',
        { name: reasonTarget.title.name }
      ),
      confirmText: t('Reject'),
    }
  }

  // SectionPageLayout renders only its slots, so the dialogs sit beside it.
  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>{t('Invoices')}</SectionPageLayout.Title>
        <SectionPageLayout.Content>
          <div className='mx-auto flex w-full max-w-7xl flex-col gap-4'>
            <Tabs
              value={tab}
              onValueChange={(value) => setTab(value as ReviewTab)}
              className='gap-4'
            >
              <TabsList>
                <TabsTrigger value='requests'>
                  {t('Invoice requests')}
                  <PendingCount count={stats.data?.pending_invoices} />
                </TabsTrigger>
                <TabsTrigger value='titles'>
                  {t('Invoice titles')}
                  <PendingCount count={stats.data?.pending_titles} />
                </TabsTrigger>
              </TabsList>
              <TabsContent value='requests'>
                <AdminInvoiceRequestsCard
                  onOpenDetail={(invoice) => setDetailId(invoice.id)}
                />
              </TabsContent>
              <TabsContent value='titles'>
                <AdminInvoiceTitlesCard
                  canManage={canManage}
                  onVerify={setVerifying}
                  onReject={(title) =>
                    setReasonTarget({ kind: 'reject-title', title })
                  }
                />
              </TabsContent>
            </Tabs>
          </div>
        </SectionPageLayout.Content>
      </SectionPageLayout>

      <AdminInvoiceDetailDialog
        invoiceId={detailId}
        onOpenChange={(open) => {
          if (!open) setDetailId(null)
        }}
        canManage={canManage}
        onIssue={setIssuing}
        onReject={(invoice) => setReasonTarget({ kind: 'reject', invoice })}
        onVoid={(invoice) => setReasonTarget({ kind: 'void', invoice })}
        onVerifyTitle={setVerifying}
        onRejectTitle={(title) =>
          setReasonTarget({ kind: 'reject-title', title })
        }
      />

      <InvoiceIssueDialog
        invoice={issuing}
        onOpenChange={(open) => {
          if (!open) setIssuing(null)
        }}
      />

      <InvoiceReasonDialog
        open={reasonTarget != null}
        onOpenChange={(open) => {
          if (!open) setReasonTarget(null)
        }}
        title={reasonDialog.title}
        description={reasonDialog.description}
        confirmText={reasonDialog.confirmText}
        isPending={
          rejectInvoice.isPending ||
          voidInvoice.isPending ||
          rejectTitle.isPending
        }
        onSubmit={submitReason}
      />

      <ConfirmDialog
        open={verifying != null}
        onOpenChange={(open) => {
          if (!open) setVerifying(null)
        }}
        title={t('Approve invoice title')}
        desc={t(
          'Confirm that {{name}} is registered with unified social credit code {{taxId}}, using the certificate or public registration records.',
          { name: verifying?.name ?? '', taxId: verifying?.tax_id ?? '' }
        )}
        confirmText={t('Approve')}
        isLoading={verifyTitle.isPending}
        handleConfirm={() => void confirmVerify()}
      />
    </>
  )
}
