import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type {
  AdminInvoice,
  AdminInvoiceDetail,
  AdminInvoiceTitle,
  ApiResponse,
  Invoice,
  InvoiceAdminQuery,
  InvoiceAdminStats,
  InvoiceExport,
  InvoiceDetail,
  InvoiceOverview,
  InvoicePage,
  InvoiceRequestPayload,
  InvoiceTitle,
  InvoiceTitlePayload,
  InvoiceableOrder,
  Paged,
} from './types'

function requireData<T>(response: ApiResponse<T>): T {
  return requireServerSuccess(response).data as T
}

export async function getInvoiceOverview(): Promise<InvoiceOverview> {
  const res = await api.get('/api/invoice/overview')
  return requireData<InvoiceOverview>(res.data)
}

export async function getInvoiceableOrders(): Promise<InvoiceableOrder[]> {
  const res = await api.get('/api/invoice/orders')
  return requireData<InvoiceableOrder[]>(res.data) ?? []
}

export async function getInvoiceTitles(): Promise<InvoiceTitle[]> {
  const res = await api.get('/api/invoice/titles')
  return requireData<InvoiceTitle[]>(res.data) ?? []
}

function toTitleFormData(payload: InvoiceTitlePayload): FormData {
  const form = new FormData()
  form.append('name', payload.name)
  form.append('tax_id', payload.tax_id)
  form.append('address', payload.address)
  form.append('phone', payload.phone)
  form.append('bank_name', payload.bank_name)
  form.append('bank_account', payload.bank_account)
  form.append('is_default', String(payload.is_default))
  if (payload.license) {
    form.append('license', payload.license)
  }
  return form
}

export async function createInvoiceTitle(
  payload: InvoiceTitlePayload
): Promise<InvoiceTitle> {
  const res = await api.post('/api/invoice/titles', toTitleFormData(payload))
  return requireData<InvoiceTitle>(res.data)
}

export async function updateInvoiceTitle(
  id: number,
  payload: InvoiceTitlePayload
): Promise<InvoiceTitle> {
  const res = await api.put(
    `/api/invoice/titles/${id}`,
    toTitleFormData(payload)
  )
  return requireData<InvoiceTitle>(res.data)
}

export async function deleteInvoiceTitle(id: number): Promise<void> {
  const res = await api.delete(`/api/invoice/titles/${id}`)
  requireServerSuccess(res.data)
}

/**
 * License endpoints answer a file on success and a JSON error otherwise, so
 * the blob is parsed back to JSON when the server reports a failure.
 */
async function getLicenseBlob(url: string): Promise<Blob> {
  const res = await api.get(url, { responseType: 'blob' })
  const blob = res.data as Blob
  if (blob.type.includes('application/json')) {
    requireServerSuccess(JSON.parse(await blob.text()))
  }
  return blob
}

export function getInvoiceTitleLicense(id: number): Promise<Blob> {
  return getLicenseBlob(`/api/invoice/titles/${id}/license`)
}

export async function createInvoiceRequest(
  payload: InvoiceRequestPayload
): Promise<Invoice> {
  const res = await api.post('/api/invoice/', payload)
  return requireData<Invoice>(res.data)
}

export async function getUserInvoices(
  page: number,
  pageSize: number
): Promise<InvoicePage> {
  const params = new URLSearchParams({
    p: String(page),
    page_size: String(pageSize),
  })
  const res = await api.get(`/api/invoice/self?${params.toString()}`)
  return requireData<InvoicePage>(res.data)
}

export async function getUserInvoiceDetail(id: number): Promise<InvoiceDetail> {
  const res = await api.get(`/api/invoice/self/${id}`)
  return requireData<InvoiceDetail>(res.data)
}

export async function cancelInvoiceRequest(id: number): Promise<void> {
  const res = await api.post(`/api/invoice/self/${id}/cancel`)
  requireServerSuccess(res.data)
}

// Administrator review

function adminQueryParams(query: Partial<InvoiceAdminQuery>): string {
  const params = new URLSearchParams()
  if (query.page) params.set('p', String(query.page))
  if (query.pageSize) params.set('page_size', String(query.pageSize))
  if (query.status) params.set('status', query.status)
  const keyword = query.keyword?.trim()
  if (keyword) params.set('keyword', keyword)
  return params.toString()
}

export async function getInvoiceAdminStats(): Promise<InvoiceAdminStats> {
  const res = await api.get('/api/invoice/admin/stats')
  return requireData<InvoiceAdminStats>(res.data)
}

export async function getAdminInvoices(
  query: InvoiceAdminQuery
): Promise<Paged<AdminInvoice>> {
  const res = await api.get(
    `/api/invoice/admin/requests?${adminQueryParams(query)}`
  )
  return requireData<Paged<AdminInvoice>>(res.data)
}

export async function exportAdminInvoices(
  query: Pick<InvoiceAdminQuery, 'status' | 'keyword'>
): Promise<InvoiceExport> {
  const res = await api.get(
    `/api/invoice/admin/requests/export?${adminQueryParams(query)}`
  )
  return requireData<InvoiceExport>(res.data)
}

export async function getAdminInvoiceDetail(
  id: number
): Promise<AdminInvoiceDetail> {
  const res = await api.get(`/api/invoice/admin/requests/${id}`)
  return requireData<AdminInvoiceDetail>(res.data)
}

export async function issueAdminInvoice(
  id: number,
  invoiceNumber: string
): Promise<Invoice> {
  const res = await api.post(`/api/invoice/admin/requests/${id}/issue`, {
    invoice_number: invoiceNumber,
  })
  return requireData<Invoice>(res.data)
}

export async function rejectAdminInvoice(
  id: number,
  reason: string
): Promise<Invoice> {
  const res = await api.post(`/api/invoice/admin/requests/${id}/reject`, {
    reason,
  })
  return requireData<Invoice>(res.data)
}

export async function voidAdminInvoice(
  id: number,
  reason: string
): Promise<Invoice> {
  const res = await api.post(`/api/invoice/admin/requests/${id}/void`, {
    reason,
  })
  return requireData<Invoice>(res.data)
}

export async function getAdminInvoiceTitles(
  query: InvoiceAdminQuery
): Promise<Paged<AdminInvoiceTitle>> {
  const res = await api.get(
    `/api/invoice/admin/titles?${adminQueryParams(query)}`
  )
  return requireData<Paged<AdminInvoiceTitle>>(res.data)
}

export function getAdminInvoiceTitleLicense(id: number): Promise<Blob> {
  return getLicenseBlob(`/api/invoice/admin/titles/${id}/license`)
}

export async function verifyAdminInvoiceTitle(
  id: number
): Promise<InvoiceTitle> {
  const res = await api.post(`/api/invoice/admin/titles/${id}/verify`)
  return requireData<InvoiceTitle>(res.data)
}

export async function rejectAdminInvoiceTitle(
  id: number,
  reason: string
): Promise<{ title: InvoiceTitle; rejected_requests: number }> {
  const res = await api.post(`/api/invoice/admin/titles/${id}/reject`, {
    reason,
  })
  return requireData<{ title: InvoiceTitle; rejected_requests: number }>(
    res.data
  )
}
