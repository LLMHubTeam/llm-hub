import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, it, vi } from 'vitest'

import { InvoiceableOrdersCard } from '../components/invoiceable-orders-card'
import type { InvoiceableOrder } from '../types'

const orders: InvoiceableOrder[] = [
  {
    trade_no: 'TOPUP-1',
    source_type: 'topup',
    payment_method: 'alipay',
    amount_cents: 1990,
    paid_at: 1780000000,
    deadline: 1801497599,
  },
  {
    trade_no: 'SUB-1',
    source_type: 'subscription',
    payment_method: 'wxpay',
    plan_title: 'Pro',
    amount_cents: 9900,
    paid_at: 1780000100,
    deadline: 1801497599,
  },
]

function SelectableOrders(props: { onRequest?: () => void }) {
  const [selected, setSelected] = useState<Set<string>>(new Set())
  return (
    <InvoiceableOrdersCard
      orders={orders}
      selected={selected}
      onSelectedChange={setSelected}
      onRequest={props.onRequest ?? vi.fn()}
    />
  )
}

describe('InvoiceableOrdersCard selection', () => {
  it('disables the request button until an order is selected', () => {
    render(<SelectableOrders />)

    expect(
      screen.getByRole('button', { name: 'Request invoice' })
    ).toBeDisabled()
  })

  it('updates the total when one order is selected', async () => {
    const user = userEvent.setup()
    const onRequest = vi.fn()
    render(<SelectableOrders onRequest={onRequest} />)

    await user.click(screen.getByRole('checkbox', { name: /SUB-1/ }))

    expect(screen.getByText(/Selected 1 orders, total CN¥99\.00/)).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Request invoice' }))
    expect(onRequest).toHaveBeenCalledOnce()
  })

  it('selects every order from the header checkbox', async () => {
    const user = userEvent.setup()
    render(<SelectableOrders />)

    await user.click(
      screen.getByRole('checkbox', { name: 'Select all orders' })
    )

    expect(
      screen.getByText(/Selected 2 orders, total CN¥118\.90/)
    ).toBeVisible()
    expect(screen.getByRole('checkbox', { name: /TOPUP-1/ })).toBeChecked()
  })

  it('shows the empty state when no order can be invoiced', () => {
    render(
      <InvoiceableOrdersCard
        orders={[]}
        selected={new Set()}
        onSelectedChange={vi.fn()}
        onRequest={vi.fn()}
      />
    )

    expect(screen.getByText('No orders to invoice')).toBeVisible()
    expect(screen.queryByRole('button', { name: 'Request invoice' })).toBeNull()
  })
})
