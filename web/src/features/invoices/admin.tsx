import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { SectionPageLayout } from '@/components/layout'
import {
  ADMIN_PERMISSION_ACTIONS,
  ADMIN_PERMISSION_RESOURCES,
  hasPermission,
} from '@/lib/admin-permissions'
import { useAuthStore } from '@/stores/auth-store'

import { AdminInvoiceDetailDialog } from './components/admin/admin-invoice-detail-dialog'
import { AdminInvoiceRequestsCard } from './components/admin/admin-invoice-requests-card'
import { InvoiceIssueDialog } from './components/admin/invoice-issue-dialog'
import { InvoiceReasonDialog } from './components/admin/invoice-reason-dialog'
import { useRejectInvoice, useVoidInvoice } from './hooks/use-invoice-admin'
import type { AdminInvoice } from './types'

type ReasonTarget =
  | { kind: 'reject'; invoice: AdminInvoice }
  | { kind: 'void'; invoice: AdminInvoice }

/** Administrator handling of invoice requests. */
export function InvoiceAdmin() {
  const { t } = useTranslation()
  const user = useAuthStore((state) => state.auth.user)
  const canManage = hasPermission(
    user,
    ADMIN_PERMISSION_RESOURCES.INVOICE,
    ADMIN_PERMISSION_ACTIONS.MANAGE
  )
  const rejectInvoice = useRejectInvoice()
  const voidInvoice = useVoidInvoice()
  const [detailId, setDetailId] = useState<number | null>(null)
  const [issuing, setIssuing] = useState<AdminInvoice | null>(null)
  const [reasonTarget, setReasonTarget] = useState<ReasonTarget | null>(null)

  const submitReason = (reason: string) => {
    if (!reasonTarget) return Promise.resolve()
    const mutation =
      reasonTarget.kind === 'reject' ? rejectInvoice : voidInvoice
    return mutation.mutateAsync({ id: reasonTarget.invoice.id, reason })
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
        { invoiceNumber: reasonTarget.invoice.invoice_number ?? '' }
      ),
      confirmText: t('Void invoice'),
    }
  }

  // SectionPageLayout renders only its slots, so the dialogs sit beside it.
  return (
    <>
      <SectionPageLayout>
        <SectionPageLayout.Title>
          {t('Invoice management')}
        </SectionPageLayout.Title>
        <SectionPageLayout.Content>
          <div className='mx-auto flex w-full max-w-7xl flex-col gap-4'>
            <AdminInvoiceRequestsCard
              onOpenDetail={(invoice) => setDetailId(invoice.id)}
            />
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
        isPending={rejectInvoice.isPending || voidInvoice.isPending}
        onSubmit={submitReason}
      />
    </>
  )
}
