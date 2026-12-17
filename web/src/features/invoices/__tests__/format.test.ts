import { describe, expect, it } from 'vitest'

import { formatInvoiceAmount, sumInvoiceCents } from '../lib/format'

describe('formatInvoiceAmount', () => {
  it('formats fen as yuan with the zh-CN symbol for zhCN', () => {
    expect(formatInvoiceAmount(123450, 'zhCN')).toBe('¥1,234.50')
  })

  it('maps zhTW to zh-TW instead of zh-CN', () => {
    expect(formatInvoiceAmount(123450, 'zhTW')).toBe('CN¥1,234.50')
  })

  it.each(['en', 'fr', 'ru', 'ja', 'vi'])(
    'keeps two decimals of yuan for %s',
    (language) => {
      const formatted = formatInvoiceAmount(123450, language)

      expect(formatted).toMatch(/1\D?234\D50/)
      expect(formatted).toMatch(/CN¥|CNY|元/)
    }
  )

  it('falls back to the runtime locale for an invalid language', () => {
    expect(() => formatInvoiceAmount(5, 'not a locale!')).not.toThrow()
    expect(formatInvoiceAmount(5, 'not a locale!')).toMatch(/0\D05/)
  })
})

describe('sumInvoiceCents', () => {
  const orders = [
    { trade_no: 'a', amount_cents: 1990 },
    { trade_no: 'b', amount_cents: 9900 },
  ]

  it('sums only the selected orders', () => {
    expect(sumInvoiceCents(orders, new Set(['b']))).toBe(9900)
  })

  it('ignores selected trade numbers that are no longer listed', () => {
    expect(sumInvoiceCents(orders, new Set(['a', 'gone']))).toBe(1990)
  })
})
