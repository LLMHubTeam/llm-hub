import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  getAdminInvoiceDetail,
  getAdminInvoices,
  issueAdminInvoice,
  rejectAdminInvoice,
  voidAdminInvoice,
} from '../api'
import { INVOICE_ADMIN_QUERY_KEYS } from '../constants'
import type { InvoiceAdminQuery } from '../types'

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

/**
 * Every action can change the list and the open detail, so all administrator
 * invoice queries are refreshed together.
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
