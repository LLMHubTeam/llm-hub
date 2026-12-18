import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

import { InvoiceAdmin } from '../admin'
import type { AdminInvoice, InvoiceTitle } from '../types'

const title: InvoiceTitle = {
  id: 7,
  name: '上海测试大学',
  tax_id: '12310000MA1FL0000U',
  address: '',
  phone: '',
  bank_name: '',
  bank_account: '',
  is_default: true,
  license_attachment_id: 0,
  created_at: 1781600000,
  updated_at: 1781600000,
}

const request: AdminInvoice = {
  id: 1,
  user_id: 2,
  username: 'buyer',
  request_no: 'INV20261218120000ABCDEF',
  status: 'pending',
  invoice_type: 'normal',
  title_id: 7,
  buyer_name: title.name,
  buyer_tax_id: title.tax_id,
  buyer_address: '',
  buyer_phone: '',
  buyer_bank_name: '',
  buyer_bank_account: '',
  receive_email: 'buyer@example.com',
  amount_cents: 10000,
  item_name: '*生产生活服务*技术服务费',
  user_remark: '',
  reject_reason: '',
  invoice_number: null,
  issued_at: 0,
  handled_at: 0,
  created_at: 1781600000,
}

function page<T>(items: T[]) {
  return { page: 1, page_size: 20, total: items.length, items }
}

// Answers the endpoints the page reads, as the server would.
function respond(url: string) {
  if (url.startsWith('/api/invoice/admin/requests/1')) {
    return { ...request, user_email: 'buyer@example.com', title, items: [] }
  }
  if (url.startsWith('/api/invoice/admin/requests')) return page([request])
  throw new Error(`unexpected request ${url}`)
}

beforeEach(() => {
  vi.spyOn(api, 'get').mockImplementation(async (url: string) => ({
    data: { success: true, data: respond(url) },
  }))
  useAuthStore.getState().auth.setUser({
    id: 1,
    username: 'root',
    role: ROLE.SUPER_ADMIN,
  })
})

afterEach(() => {
  vi.restoreAllMocks()
  useAuthStore.getState().auth.reset()
})

function renderPage() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <InvoiceAdmin />
    </QueryClientProvider>
  )
}

describe('InvoiceAdmin dialogs', () => {
  it('opens the request details when Handle is clicked', async () => {
    const user = userEvent.setup()
    renderPage()

    const row = await screen.findByRole('row', {
      name: new RegExp(request.request_no),
    })
    await user.click(within(row).getByRole('button', { name: 'Handle' }))

    const dialog = await screen.findByRole('dialog', {
      name: 'Invoice request details',
    })
    expect(
      await within(dialog).findByRole('button', { name: 'Mark as issued' })
    ).toBeEnabled()
  })

  it('asks for a reason when a request is rejected', async () => {
    const user = userEvent.setup()
    renderPage()

    const row = await screen.findByRole('row', {
      name: new RegExp(request.request_no),
    })
    await user.click(within(row).getByRole('button', { name: 'Handle' }))
    const dialog = await screen.findByRole('dialog', {
      name: 'Invoice request details',
    })
    await user.click(
      await within(dialog).findByRole('button', { name: 'Reject' })
    )

    expect(
      await screen.findByRole('alertdialog', { name: 'Reject invoice request' })
    ).toBeVisible()
  })
})
