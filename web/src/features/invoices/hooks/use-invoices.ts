import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import {
  cancelInvoiceRequest,
  createInvoiceRequest,
  createInvoiceTitle,
  deleteInvoiceTitle,
  getInvoiceOverview,
  getInvoiceTitles,
  getInvoiceableOrders,
  getUserInvoiceDetail,
  getUserInvoices,
  updateInvoiceTitle,
} from '../api'
import { INVOICE_QUERY_KEYS } from '../constants'
import type { InvoiceRequestPayload, InvoiceTitlePayload } from '../types'

export function useInvoiceOverview() {
  return useQuery({
    queryKey: INVOICE_QUERY_KEYS.overview(),
    queryFn: getInvoiceOverview,
  })
}

export function useInvoiceableOrders() {
  return useQuery({
    queryKey: INVOICE_QUERY_KEYS.orders(),
    queryFn: getInvoiceableOrders,
  })
}

export function useInvoiceTitles() {
  return useQuery({
    queryKey: INVOICE_QUERY_KEYS.titles(),
    queryFn: getInvoiceTitles,
  })
}

export function useInvoiceRequests(page: number, pageSize: number) {
  return useQuery({
    queryKey: INVOICE_QUERY_KEYS.requests(page, pageSize),
    queryFn: () => getUserInvoices(page, pageSize),
    placeholderData: (previous) => previous,
  })
}

export function useInvoiceDetail(id: number | null) {
  return useQuery({
    queryKey: INVOICE_QUERY_KEYS.detail(id ?? 0),
    queryFn: () => getUserInvoiceDetail(id as number),
    enabled: id != null,
  })
}

/** Invalidates every invoice query: orders, totals and lists move together. */
function useInvalidateInvoices() {
  const queryClient = useQueryClient()
  return () =>
    queryClient.invalidateQueries({ queryKey: INVOICE_QUERY_KEYS.all })
}

export function useSaveInvoiceTitle() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoices()
  return useMutation({
    mutationFn: (args: { id?: number; payload: InvoiceTitlePayload }) =>
      args.id == null
        ? createInvoiceTitle(args.payload)
        : updateInvoiceTitle(args.id, args.payload),
    onSuccess: () => {
      toast.success(t('Invoice title saved'))
      return invalidate()
    },
  })
}

export function useDeleteInvoiceTitle() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoices()
  return useMutation({
    mutationFn: deleteInvoiceTitle,
    onSuccess: () => {
      toast.success(t('Invoice title deleted'))
      return invalidate()
    },
  })
}

export function useCreateInvoiceRequest() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoices()
  return useMutation({
    mutationFn: (payload: InvoiceRequestPayload) =>
      createInvoiceRequest(payload),
    onSuccess: () => {
      toast.success(t('Invoice request submitted'))
    },
    // Refresh on failure too: a stale order list is the usual cause of a
    // rejected request.
    onSettled: () => invalidate(),
  })
}

export function useCancelInvoiceRequest() {
  const { t } = useTranslation()
  const invalidate = useInvalidateInvoices()
  return useMutation({
    mutationFn: cancelInvoiceRequest,
    onSuccess: () => {
      toast.success(t('Invoice request cancelled'))
      return invalidate()
    },
  })
}
