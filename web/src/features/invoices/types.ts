export type InvoiceStatus =
  | 'pending'
  | 'issued'
  | 'rejected'
  | 'cancelled'
  | 'voided'

export type InvoiceType = 'normal' | 'special'

export type InvoiceSourceType = 'topup' | 'subscription'

export interface InvoiceSummary {
  invoiceable_cents: number
  invoiceable_count: number
  pending_cents: number
  issued_cents: number
}

export interface InvoiceOverview {
  summary: InvoiceSummary
  email: string
  item_name: string
  grace_days: number
  special_invoice_enabled: boolean
}

export interface InvoiceableOrder {
  trade_no: string
  source_type: InvoiceSourceType
  payment_method: string
  plan_title?: string
  amount_cents: number
  paid_at: number
  /** Last second (Unix seconds) at which the order can still be invoiced. */
  deadline: number
}

export interface InvoiceTitle {
  id: number
  name: string
  tax_id: string
  address: string
  phone: string
  bank_name: string
  bank_account: string
  is_default: boolean
  /** 0 when no business license or registration certificate was uploaded */
  license_attachment_id: number
  created_at: number
  updated_at: number
}

export interface Invoice {
  id: number
  user_id: number
  request_no: string
  status: InvoiceStatus
  invoice_type: InvoiceType
  title_id: number
  buyer_name: string
  buyer_tax_id: string
  buyer_address: string
  buyer_phone: string
  buyer_bank_name: string
  buyer_bank_account: string
  receive_email: string
  amount_cents: number
  item_name: string
  user_remark: string
  reject_reason: string
  /** Null until the invoice is issued. */
  invoice_number: string | null
  issued_at: number
  handled_at: number
  created_at: number
}

export interface InvoiceItem {
  id: number
  source_type: InvoiceSourceType
  source_trade_no: string
  amount_cents: number
  paid_at: number
}

export interface InvoiceDetail extends Invoice {
  items: InvoiceItem[]
}

export interface Paged<T> {
  page: number
  page_size: number
  total: number
  items: T[]
}

export type InvoicePage = Paged<Invoice>

export interface ApiResponse<T = unknown> {
  success: boolean
  message?: string
  data?: T
}

export interface InvoiceTitlePayload {
  name: string
  tax_id: string
  address: string
  phone: string
  bank_name: string
  bank_account: string
  is_default: boolean
  license?: File | null
}

export interface InvoiceRequestPayload {
  trade_nos: string[]
  title_id: number
  invoice_type: InvoiceType
  receive_email: string
  remark: string
}

/** An invoice request as administrators see it. */
export interface AdminInvoice extends Invoice {
  username: string
}

export interface AdminInvoiceDetail extends AdminInvoice {
  user_email: string
  /**
   * The title the request was filed against, for its certificate; null once
   * the user deleted it or changed its name or credit code.
   */
  title: InvoiceTitle | null
  items: InvoiceItem[]
}

export interface InvoiceAdminQuery {
  page: number
  pageSize: number
  /** Empty for every status. */
  status: string
  keyword: string
}

export interface InvoiceExport {
  items: AdminInvoice[]
  /** More requests matched than one export returns. */
  truncated: boolean
}
