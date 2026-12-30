import { z } from 'zod'

import {
  INVOICE_LICENSE_MAX_BYTES,
  INVOICE_LICENSE_MIME_TYPES,
} from '../constants'

const CREDIT_CODE_CHARSET = '0123456789ABCDEFGHJKLMNPQRTUWXY'
const CREDIT_CODE_WEIGHTS = [
  1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28,
]

/** Removes whitespace and upper-cases, matching the server normalization. */
export function normalizeTaxId(value: string): string {
  return value.replaceAll(/\s+/g, '').toUpperCase()
}

/**
 * Checks an 18-character unified social credit code against the
 * GB 32100-2015 charset and check digit. The server repeats this check.
 */
export function isValidUnifiedSocialCreditCode(code: string): boolean {
  if (code.length !== 18) return false
  let sum = 0
  for (let i = 0; i < 17; i++) {
    const value = CREDIT_CODE_CHARSET.indexOf(code[i])
    if (value < 0) return false
    sum += value * CREDIT_CODE_WEIGHTS[i]
  }
  const check = (31 - (sum % 31)) % 31
  return code[17] === CREDIT_CODE_CHARSET[check]
}

/** Returns an i18n key describing why the file is rejected, or null. */
export function validateLicenseFile(file: File): string | null {
  if (!INVOICE_LICENSE_MIME_TYPES.includes(file.type)) {
    return 'The certificate must be a JPG, PNG or PDF file no larger than 2 MB'
  }
  if (file.size === 0 || file.size > INVOICE_LICENSE_MAX_BYTES) {
    return 'The certificate must be a JPG, PNG or PDF file no larger than 2 MB'
  }
  return null
}

export const invoiceTitleFormSchema = z.object({
  name: z
    .string()
    .trim()
    .min(1, 'Enter the organization name, up to 100 characters')
    .max(100, 'Enter the organization name, up to 100 characters'),
  tax_id: z
    .string()
    .transform(normalizeTaxId)
    .refine(
      isValidUnifiedSocialCreditCode,
      'Enter a valid 18-character unified social credit code'
    ),
  address: z.string().trim().max(200, 'This field is too long'),
  phone: z.string().trim().max(32, 'This field is too long'),
  bank_name: z.string().trim().max(100, 'This field is too long'),
  bank_account: z
    .string()
    .transform((value) => value.replaceAll(/\s+/g, ''))
    .pipe(z.string().max(64, 'This field is too long')),
  is_default: z.boolean(),
})

export type InvoiceTitleFormInput = z.input<typeof invoiceTitleFormSchema>
export type InvoiceTitleFormValues = z.output<typeof invoiceTitleFormSchema>

export const invoiceRequestFormSchema = z.object({
  title_id: z.string().min(1, 'Select a title'),
  invoice_type: z.enum(['normal', 'special']),
  receive_email: z
    .string()
    .trim()
    .max(254, 'Enter a valid email address to receive the invoice')
    .pipe(z.email('Enter a valid email address to receive the invoice')),
  remark: z.string().trim().max(200, 'The remark can be up to 200 characters'),
})

export type InvoiceRequestFormValues = z.infer<typeof invoiceRequestFormSchema>

export const invoiceReasonFormSchema = z.object({
  reason: z
    .string()
    .trim()
    .min(1, 'Enter a reason, up to 200 characters')
    .max(200, 'Enter a reason, up to 200 characters'),
})

export type InvoiceReasonFormValues = z.output<typeof invoiceReasonFormSchema>

/** A digital (数电) invoice number is 20 digits; spaces are ignored. */
export const invoiceIssueFormSchema = z.object({
  invoice_number: z
    .string()
    .transform((value) => value.replaceAll(/\s+/g, ''))
    .pipe(
      z.string().regex(/^\d{20}$/, 'Enter the 20-digit digital invoice number')
    ),
})

export type InvoiceIssueFormInput = z.input<typeof invoiceIssueFormSchema>
export type InvoiceIssueFormValues = z.output<typeof invoiceIssueFormSchema>
