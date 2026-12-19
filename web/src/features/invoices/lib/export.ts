import type { TFunction } from 'i18next'

import { toCsvLine } from '@/features/usage-logs/lib/export'
import { formatTimestampToDate } from '@/lib/format'

import { INVOICE_STATUS_CONFIG, INVOICE_TYPE_LABEL_KEYS } from '../constants'
import type { AdminInvoice } from '../types'
import { joinInvoiceFields } from './format'

/**
 * Spreadsheet apps turn long digit strings such as tax IDs, bank accounts
 * and 20-digit invoice numbers into rounded numbers; a trailing tab keeps
 * them as text.
 */
function asText(value: string): string {
  return value ? `${value}\t` : ''
}

/** CSV lines (header first) for exported invoice requests. */
export function buildInvoiceCsvLines(
  invoices: AdminInvoice[],
  t: TFunction
): string[] {
  const header = [
    t('Request number'),
    t('Status'),
    t('Invoice type'),
    t('Organization name'),
    t('Unified social credit code'),
    t('Address and phone'),
    t('Bank and account'),
    t('Invoice item'),
    t('Amount (CNY)'),
    t('Send to'),
    t('User'),
    t('User ID'),
    t('Remark'),
    t('Invoice number'),
    t('Requested at'),
    t('Issued at'),
    t('Reason'),
  ]
  const lines = [toCsvLine(header)]
  for (const invoice of invoices) {
    const status = INVOICE_STATUS_CONFIG[invoice.status]
    lines.push(
      toCsvLine([
        invoice.request_no,
        status ? t(status.labelKey) : invoice.status,
        t(INVOICE_TYPE_LABEL_KEYS[invoice.invoice_type]),
        invoice.buyer_name,
        asText(invoice.buyer_tax_id),
        joinInvoiceFields(invoice.buyer_address, invoice.buyer_phone),
        asText(
          joinInvoiceFields(invoice.buyer_bank_name, invoice.buyer_bank_account)
        ),
        invoice.item_name,
        (invoice.amount_cents / 100).toFixed(2),
        invoice.receive_email,
        invoice.username,
        String(invoice.user_id),
        invoice.user_remark,
        asText(invoice.invoice_number ?? ''),
        formatTimestampToDate(invoice.created_at),
        invoice.issued_at ? formatTimestampToDate(invoice.issued_at) : '',
        invoice.reject_reason,
      ])
    )
  }
  return lines
}
