import type { TFunction } from 'i18next'
import { describe, expect, it } from 'vitest'

import { buildInvoiceCsvLines } from '../lib/export'
import type { AdminInvoice } from '../types'

const t = ((key: string) => key) as unknown as TFunction

const issued: AdminInvoice = {
  id: 1,
  user_id: 42,
  username: 'buyer',
  request_no: 'INV20261217120000ABCDEF',
  status: 'issued',
  invoice_type: 'special',
  title_id: 7,
  title_verify_status: 'verified',
  buyer_name: '测试科技有限公司',
  buyer_tax_id: '914403001922038216',
  buyer_address: '深圳市南山区',
  buyer_phone: '0755-12345678',
  buyer_bank_name: '',
  buyer_bank_account: '6222020000000000000',
  receive_email: 'buyer@example.com',
  amount_cents: 15050,
  item_name: '*生产生活服务*技术服务费',
  user_remark: '',
  reject_reason: '',
  invoice_number: '26442000000012345678',
  issued_at: 1781668800,
  handled_at: 1781668800,
  created_at: 1781600000,
}

function cells(line: string): string[] {
  return line
    .trimEnd()
    .slice(1, -1)
    .split('","')
    .map((cell) => cell.replaceAll('""', '"'))
}

describe('invoice CSV export', () => {
  it('writes a header and one row per request', () => {
    const lines = buildInvoiceCsvLines([issued], t)

    expect(lines).toHaveLength(2)
    expect(cells(lines[0])).toContain('Unified social credit code')
  })

  it('writes the amount in yuan with two decimals', () => {
    const row = cells(buildInvoiceCsvLines([issued], t)[1])

    expect(row[8]).toBe('150.50')
  })

  it('keeps long digit strings as text for spreadsheet apps', () => {
    const row = cells(buildInvoiceCsvLines([issued], t)[1])

    expect(row[4]).toBe('914403001922038216\t')
    expect(row[6]).toBe('6222020000000000000\t')
    expect(row[13]).toBe('26442000000012345678\t')
  })

  it('leaves empty optional fields empty', () => {
    const row = cells(
      buildInvoiceCsvLines(
        [{ ...issued, status: 'pending', invoice_number: '', issued_at: 0 }],
        t
      )[1]
    )

    expect(row[1]).toBe('Processing')
    expect(row[13]).toBe('')
    expect(row[15]).toBe('')
  })
})
