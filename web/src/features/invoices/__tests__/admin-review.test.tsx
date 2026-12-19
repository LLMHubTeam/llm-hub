import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { AdminInvoiceDetailDialog } from '../components/admin/admin-invoice-detail-dialog'
import { InvoiceIssueDialog } from '../components/admin/invoice-issue-dialog'
import type { AdminInvoiceDetail, InvoiceTitle } from '../types'

const detailState: { data?: AdminInvoiceDetail } = {}
const issueMutateAsync = vi.fn()

vi.mock('../hooks/use-invoice-admin', () => ({
  useAdminInvoiceDetail: () => ({
    data: detailState.data,
    isLoading: false,
    isError: false,
    refetch: vi.fn(),
  }),
  useIssueInvoice: () => ({ mutateAsync: issueMutateAsync, isPending: false }),
}))

function makeTitle(licenseAttachmentId = 3): InvoiceTitle {
  return {
    id: 7,
    name: '测试科技有限公司',
    tax_id: '914403001922038216',
    address: '',
    phone: '',
    bank_name: '',
    bank_account: '',
    is_default: true,
    license_attachment_id: licenseAttachmentId,
    created_at: 1781600000,
    updated_at: 1781600000,
  }
}

function makeDetail(status: AdminInvoiceDetail['status']): AdminInvoiceDetail {
  return {
    id: 1,
    user_id: 42,
    username: 'buyer',
    user_email: 'buyer@example.com',
    request_no: 'INV20261217120000ABCDEF',
    status,
    invoice_type: 'normal',
    title_id: 7,
    title: makeTitle(),
    buyer_name: '测试科技有限公司',
    buyer_tax_id: '914403001922038216',
    buyer_address: '',
    buyer_phone: '',
    buyer_bank_name: '',
    buyer_bank_account: '',
    receive_email: 'buyer@example.com',
    amount_cents: 15050,
    item_name: '*生产生活服务*技术服务费',
    user_remark: '',
    reject_reason: '',
    invoice_number: status === 'issued' ? '26442000000012345678' : null,
    issued_at: status === 'issued' ? 1781668800 : 0,
    handled_at: 0,
    created_at: 1781600000,
    items: [],
  }
}

function renderDetail(canManage: boolean) {
  const handlers = {
    onIssue: vi.fn(),
    onReject: vi.fn(),
    onVoid: vi.fn(),
  }
  render(
    <AdminInvoiceDetailDialog
      invoiceId={1}
      onOpenChange={vi.fn()}
      canManage={canManage}
      {...handlers}
    />
  )
  return { ...handlers, dialog: screen.getByRole('dialog') }
}

describe('AdminInvoiceDetailDialog actions', () => {
  it('issues a pending request without a separate title review', async () => {
    const user = userEvent.setup()
    detailState.data = makeDetail('pending')
    const { dialog, onIssue } = renderDetail(true)

    await user.click(
      within(dialog).getByRole('button', { name: 'Mark as issued' })
    )

    expect(onIssue).toHaveBeenCalledWith(
      expect.objectContaining({ id: 1, request_no: 'INV20261217120000ABCDEF' })
    )
  })

  it('offers only voiding for an issued invoice', async () => {
    const user = userEvent.setup()
    detailState.data = makeDetail('issued')
    const { dialog, onVoid } = renderDetail(true)

    expect(
      within(dialog).queryByRole('button', { name: 'Mark as issued' })
    ).not.toBeInTheDocument()
    await user.click(
      within(dialog).getByRole('button', { name: 'Void invoice' })
    )

    expect(onVoid).toHaveBeenCalledWith(expect.objectContaining({ id: 1 }))
  })

  it('shows no handling actions without the manage permission', () => {
    detailState.data = makeDetail('pending')
    const { dialog } = renderDetail(false)

    expect(
      within(dialog).getByRole('button', { name: 'View certificate' })
    ).toBeEnabled()
    for (const name of ['Mark as issued', 'Reject']) {
      expect(
        within(dialog).queryByRole('button', { name })
      ).not.toBeInTheDocument()
    }
  })
})

describe('AdminInvoiceDetailDialog certificate', () => {
  it.each([
    ['no certificate was uploaded', makeTitle(0), 'Not uploaded'],
    [
      'the title was changed or deleted',
      null,
      'Unavailable: the invoice title was changed or deleted',
    ],
  ])('says so when %s', (_case, title, text) => {
    detailState.data = { ...makeDetail('pending'), title }
    const { dialog } = renderDetail(true)

    expect(within(dialog).getByText(text)).toBeVisible()
    expect(
      within(dialog).queryByRole('button', { name: 'View certificate' })
    ).not.toBeInTheDocument()
  })
})

describe('InvoiceIssueDialog', () => {
  beforeEach(() => {
    issueMutateAsync.mockReset()
    issueMutateAsync.mockResolvedValue({})
  })

  it('submits the invoice number without spaces and closes', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    render(
      <InvoiceIssueDialog
        invoice={makeDetail('pending')}
        onOpenChange={onOpenChange}
      />
    )

    await user.type(
      screen.getByLabelText('Invoice number'),
      '2644 2000 0000 1234 5678'
    )
    await user.click(screen.getByRole('button', { name: 'Mark as issued' }))

    await waitFor(() => expect(onOpenChange).toHaveBeenCalledWith(false))
    expect(issueMutateAsync).toHaveBeenCalledWith({
      id: 1,
      invoiceNumber: '26442000000012345678',
    })
  })

  it('blocks a number that is not 20 digits', async () => {
    const user = userEvent.setup()
    render(
      <InvoiceIssueDialog
        invoice={makeDetail('pending')}
        onOpenChange={vi.fn()}
      />
    )

    await user.type(screen.getByLabelText('Invoice number'), '12345')
    await user.click(screen.getByRole('button', { name: 'Mark as issued' }))

    expect(
      await screen.findByText('Enter the 20-digit digital invoice number')
    ).toBeVisible()
    expect(screen.getByLabelText('Invoice number')).toHaveAttribute(
      'aria-invalid',
      'true'
    )
    expect(issueMutateAsync).not.toHaveBeenCalled()
  })

  it('stays open when the server refuses the number', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    let rejectRequest: (error: Error) => void = () => {}
    const request = new Promise((_, reject) => {
      rejectRequest = reject
    })
    issueMutateAsync.mockReturnValue(request)
    render(
      <InvoiceIssueDialog
        invoice={makeDetail('pending')}
        onOpenChange={onOpenChange}
      />
    )

    await user.type(
      screen.getByLabelText('Invoice number'),
      '26442000000012345678'
    )
    await user.click(screen.getByRole('button', { name: 'Mark as issued' }))

    await waitFor(() => expect(issueMutateAsync).toHaveBeenCalled())
    rejectRequest(new Error('duplicated'))
    await expect(request).rejects.toThrow('duplicated')

    expect(onOpenChange).not.toHaveBeenCalled()
    expect(screen.getByLabelText('Invoice number')).toHaveValue(
      '26442000000012345678'
    )
  })
})
