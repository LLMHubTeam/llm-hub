import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  getAdminInvoiceDetail,
  getAdminInvoiceTitles,
  getAdminInvoices,
  getInvoiceAdminStats,
  issueAdminInvoice,
  rejectAdminInvoice,
  rejectAdminInvoiceTitle,
  verifyAdminInvoiceTitle,
  voidAdminInvoice,
} from '../api'
import { INVOICE_ADMIN_QUERY_KEYS } from '../constants'
import type { InvoiceAdminQuery } from '../types'

export function useInvoiceAdminStats() {
  return useQuery({
    queryKey: INVOICE_ADMIN_QUERY_KEYS.stats(),
    queryFn: getInvoiceAdminStats,
  })
}

export function useAdminInvoices(query: InvoiceAdminQuery) {
  return useQuery({
    queryKey: INVOICE_ADMIN_QUERY_KEYS.requests(query),
    queryFn: () => getAdminInvoices(query),
    placeholderData: (previous) => previous,
  })
}

export function useAdminInvoiceDetail(id: number | null) {
  return useQuery({
    queryKey: INVOICE_ADMIN_QUERY_KEYS.detail(id ?? 0),
    queryFn: () => getAdminInvoiceDetail(id as number),
    enabled: id != null,
  })
}

export function useAdminInvoiceTitles(query: InvoiceAdminQuery) {
  return useQuery({
    queryKey: INVOICE_ADMIN_QUERY_KEYS.titles(query),
    queryFn: () => getAdminInvoiceTitles(query),
    placeholderData: (previous) => previous,
  })
}

/**
 * Every review action can change counts, lists and the open detail, so all
 * administrator invoice queries are refreshed together.
 */
function useInvalidateInvoiceAdmin() {
  const queryClient = useQueryClient()
  return () =>
    queryClient.invalidateQueries({ queryKey: INVOICE_ADMIN_QUERY_KEYS.all })
}

export function useIssueInvoice() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoiceAdmin()
  return useMutation({
    mutationFn: (args: { id: number; invoiceNumber: string }) =>
      issueAdminInvoice(args.id, args.invoiceNumber),
    onSuccess: () => {
      toast.success(t('Invoice marked as issued'))
      return invalidate()
    },
  })
}

export function useRejectInvoice() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoiceAdmin()
  return useMutation({
    mutationFn: (args: { id: number; reason: string }) =>
      rejectAdminInvoice(args.id, args.reason),
    onSuccess: () => {
      toast.success(t('Invoice request rejected'))
      return invalidate()
    },
  })
}

export function useVoidInvoice() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoiceAdmin()
  return useMutation({
    mutationFn: (args: { id: number; reason: string }) =>
      voidAdminInvoice(args.id, args.reason),
    onSuccess: () => {
      toast.success(t('Invoice voided'))
      return invalidate()
    },
  })
}

export function useVerifyInvoiceTitle() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoiceAdmin()
  return useMutation({
    mutationFn: verifyAdminInvoiceTitle,
    onSuccess: () => {
      toast.success(t('Invoice title verified'))
      return invalidate()
    },
  })
}

export function useRejectInvoiceTitle() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoiceAdmin()
  return useMutation({
    mutationFn: (args: { id: number; reason: string }) =>
      rejectAdminInvoiceTitle(args.id, args.reason),
    onSuccess: (result) => {
      toast.success(
        result.rejected_requests > 0
          ? t('Invoice title rejected, along with {{total}} pending requests', {
              total: result.rejected_requests,
            })
          : t('Invoice title rejected')
      )
      return invalidate()
    },
  })
}
