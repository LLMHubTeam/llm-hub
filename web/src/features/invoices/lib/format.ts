import { toIntlLocale } from '@/i18n/languages'

/**
 * Invoice amounts are always Chinese yuan stored in fen, independent of the
 * site's quota display currency, so `@/lib/currency` (which formats in the
 * configured display currency) cannot express them.
 */
export function formatInvoiceAmount(cents: number, language: string): string {
  return new Intl.NumberFormat(toIntlLocale(language), {
    style: 'currency',
    currency: 'CNY',
    minimumFractionDigits: 2,
    maximumFractionDigits: 2,
  }).format(cents / 100)
}

/** Sums the amounts of the selected orders in fen. */
export function sumInvoiceCents(
  orders: ReadonlyArray<{ trade_no: string; amount_cents: number }>,
  selected: ReadonlySet<string>
): number {
  let total = 0
  for (const order of orders) {
    if (selected.has(order.trade_no)) total += order.amount_cents
  }
  return total
}

/** Joins the non-empty parts of a combined field such as "address phone". */
export function joinInvoiceFields(...values: string[]): string {
  return values.filter((value) => value !== '').join(' ')
}
