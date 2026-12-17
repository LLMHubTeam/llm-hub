import type { StatusVariant } from '@/components/status-badge'

import type {
  InvoiceAdminQuery,
  InvoiceStatus,
  InvoiceTitleStatus,
  InvoiceType,
} from './types'

export const INVOICE_QUERY_KEYS = {
  all: ['invoices'] as const,
  overview: () => [...INVOICE_QUERY_KEYS.all, 'overview'] as const,
  orders: () => [...INVOICE_QUERY_KEYS.all, 'orders'] as const,
  titles: () => [...INVOICE_QUERY_KEYS.all, 'titles'] as const,
  requests: (page: number, pageSize: number) =>
    [...INVOICE_QUERY_KEYS.all, 'requests', page, pageSize] as const,
  detail: (id: number) => [...INVOICE_QUERY_KEYS.all, 'detail', id] as const,
}

export const INVOICE_ADMIN_QUERY_KEYS = {
  all: ['invoice-admin'] as const,
  stats: () => [...INVOICE_ADMIN_QUERY_KEYS.all, 'stats'] as const,
  requests: (query: InvoiceAdminQuery) =>
    [...INVOICE_ADMIN_QUERY_KEYS.all, 'requests', query] as const,
  detail: (id: number) =>
    [...INVOICE_ADMIN_QUERY_KEYS.all, 'detail', id] as const,
  titles: (query: InvoiceAdminQuery) =>
    [...INVOICE_ADMIN_QUERY_KEYS.all, 'titles', query] as const,
}

export const INVOICE_ADMIN_PAGE_SIZE = 20

/** Mirrors model.InvoiceLicenseMaxBytes on the server. */
export const INVOICE_LICENSE_MAX_BYTES = 2 * 1024 * 1024

export const INVOICE_LICENSE_ACCEPT =
  '.jpg,.jpeg,.png,.pdf,image/jpeg,image/png,application/pdf'

export const INVOICE_LICENSE_MIME_TYPES = [
  'image/jpeg',
  'image/png',
  'application/pdf',
]

export const INVOICE_REQUEST_PAGE_SIZE = 10

export const INVOICE_STATUS_CONFIG: Record<
  InvoiceStatus,
  { labelKey: string; variant: StatusVariant }
> = {
  pending: { labelKey: 'Processing', variant: 'warning' },
  issued: { labelKey: 'Issued', variant: 'success' },
  rejected: { labelKey: 'Rejected', variant: 'danger' },
  cancelled: { labelKey: 'Cancelled', variant: 'neutral' },
  voided: { labelKey: 'Voided', variant: 'neutral' },
}

export const INVOICE_TITLE_STATUS_CONFIG: Record<
  InvoiceTitleStatus,
  { labelKey: string; variant: StatusVariant }
> = {
  pending: { labelKey: 'Under review', variant: 'warning' },
  verified: { labelKey: 'Verified', variant: 'success' },
  rejected: { labelKey: 'Rejected', variant: 'danger' },
}

export const INVOICE_TYPE_LABEL_KEYS: Record<InvoiceType, string> = {
  normal: 'Digital general invoice',
  special: 'Digital special VAT invoice',
}
