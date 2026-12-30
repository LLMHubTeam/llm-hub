import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { InvoiceRequestDialog } from '../components/invoice-request-dialog'
import type { InvoiceOverview, InvoiceTitle } from '../types'

const mutateAsync = vi.fn()

vi.mock('../hooks/use-invoices', () => ({
  useCreateInvoiceRequest: () => ({ mutateAsync, isPending: false }),
}))

const title: InvoiceTitle = {
  id: 7,
  name: '测试大学',
  tax_id: '914403001922038216',
  address: '',
  phone: '',
  bank_name: '',
  bank_account: '',
  is_default: true,
  license_attachment_id: 0,
  created_at: 1780000000,
  updated_at: 1780000000,
}

function renderDialog(accountEmail: string) {
  const overview: InvoiceOverview = {
    summary: {
      invoiceable_cents: 1000,
      invoiceable_count: 1,
      pending_cents: 0,
      issued_cents: 0,
    },
    email: accountEmail,
    item_name: '*生产生活服务*技术服务费',
    grace_days: 31,
    special_invoice_enabled: true,
  }
  render(
    <InvoiceRequestDialog
      open
      onOpenChange={vi.fn()}
      tradeNos={['TOPUP-1']}
      amountCents={1000}
      titles={[title]}
      overview={overview}
      onSubmitted={vi.fn()}
      onAddTitle={vi.fn()}
    />
  )
}

function emailField() {
  return screen.getByRole('textbox', { name: 'Receiving email' })
}

async function submit(user: ReturnType<typeof userEvent.setup>) {
  await user.click(
    screen.getByRole('button', { name: 'Submit invoice request' })
  )
}

describe('InvoiceRequestDialog receiving email', () => {
  beforeEach(() => {
    mutateAsync.mockReset()
    mutateAsync.mockResolvedValue({})
  })

  it('submits the account email when it is left unchanged', async () => {
    const user = userEvent.setup()
    renderDialog('buyer@example.com')

    expect(emailField()).toHaveValue('buyer@example.com')
    await submit(user)

    expect(mutateAsync).toHaveBeenCalledWith(
      expect.objectContaining({ receive_email: 'buyer@example.com' })
    )
  })

  it('submits another address typed by the user', async () => {
    const user = userEvent.setup()
    renderDialog('buyer@example.com')

    await user.clear(emailField())
    await user.type(emailField(), 'finance@example.com')
    await submit(user)

    expect(mutateAsync).toHaveBeenCalledWith(
      expect.objectContaining({ receive_email: 'finance@example.com' })
    )
  })

  it('lets an account without an email type an address', async () => {
    const user = userEvent.setup()
    renderDialog('')

    await user.type(emailField(), 'finance@example.com')
    await submit(user)

    expect(mutateAsync).toHaveBeenCalledWith(
      expect.objectContaining({ receive_email: 'finance@example.com' })
    )
  })

  it.each([
    ['empty', ''],
    ['malformed', 'finance@'],
  ])('shows a field error when the address is %s', async (_, value) => {
    const user = userEvent.setup()
    renderDialog('buyer@example.com')

    await user.clear(emailField())
    if (value) await user.type(emailField(), value)
    await submit(user)

    expect(
      await screen.findByText(
        'Enter a valid email address to receive the invoice'
      )
    ).toBeVisible()
    expect(emailField()).toHaveAttribute('aria-invalid', 'true')
    expect(mutateAsync).not.toHaveBeenCalled()
  })
})
