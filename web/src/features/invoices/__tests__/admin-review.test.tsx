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

function makeTitle(
  verifyStatus: InvoiceTitle['verify_status'],
  licenseAttachmentId = 3
): InvoiceTitle {
  return {
    id: 7,
    name: '测试科技有限公司',
    tax_id: '914403001922038216',
    address: '',
    phone: '',
    bank_name: '',
    bank_account: '',
    is_default: true,
    verify_status: verifyStatus,
    license_attachment_id: licenseAttachmentId,
    reject_reason: '',
    verified_at: 0,
    created_at: 1781600000,
    updated_at: 1781600000,
  }
}

function makeDetail(
  status: AdminInvoiceDetail['status'],
  titleStatus: InvoiceTitle['verify_status']
): AdminInvoiceDetail {
  return {
    id: 1,
    user_id: 42,
    username: 'buyer',
    user_email: 'buyer@example.com',
    request_no: 'INV20261217120000ABCDEF',
    status,
    invoice_type: 'normal',
    title_id: 7,
    title_verify_status: titleStatus,
    title: makeTitle(titleStatus),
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
    invoice_number: status === 'issued' ? '26442000000012345678' : '',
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
    onVerifyTitle: vi.fn(),
    onRejectTitle: vi.fn(),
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
  it('keeps issuing disabled until the title is approved', () => {
    detailState.data = makeDetail('pending', 'pending')
    const { dialog } = renderDetail(true)

    expect(
      within(dialog).getByRole('button', { name: 'Mark as issued' })
    ).toBeDisabled()
    expect(
      within(dialog).getByRole('button', { name: 'Approve title' })
    ).toBeEnabled()
  })

  it('reviews a title without a certificate against public records', async () => {
    const user = userEvent.setup()
    detailState.data = {
      ...makeDetail('pending', 'pending'),
      title: makeTitle('pending', 0),
    }
    const { dialog, onVerifyTitle } = renderDetail(true)

    expect(
      within(dialog).getByText(
        'No certificate was uploaded. Check the name and unified social credit code against public registration records.'
      )
    ).toBeVisible()
    expect(
      within(dialog).queryByRole('button', { name: 'View certificate' })
    ).not.toBeInTheDocument()
    await user.click(
      within(dialog).getByRole('button', { name: 'Approve title' })
    )

    expect(onVerifyTitle).toHaveBeenCalledWith(
      expect.objectContaining({ id: 7, license_attachment_id: 0 })
    )
  })

  it('issues a pending request once the title is verified', async () => {
    const user = userEvent.setup()
    detailState.data = makeDetail('pending', 'verified')
    const { dialog, onIssue } = renderDetail(true)

    expect(
      within(dialog).queryByRole('button', { name: 'Approve title' })
    ).not.toBeInTheDocument()
    await user.click(
      within(dialog).getByRole('button', { name: 'Mark as issued' })
    )

    expect(onIssue).toHaveBeenCalledWith(
      expect.objectContaining({ id: 1, request_no: 'INV20261217120000ABCDEF' })
    )
  })

  it('offers only voiding for an issued invoice', async () => {
    const user = userEvent.setup()
    detailState.data = makeDetail('issued', 'verified')
    const { dialog, onVoid } = renderDetail(true)

    expect(
      within(dialog).queryByRole('button', { name: 'Mark as issued' })
    ).not.toBeInTheDocument()
    await user.click(
      within(dialog).getByRole('button', { name: 'Void invoice' })
    )

    expect(onVoid).toHaveBeenCalledWith(expect.objectContaining({ id: 1 }))
  })

  it('shows no review actions without the manage permission', () => {
    detailState.data = makeDetail('pending', 'pending')
    const { dialog } = renderDetail(false)

    expect(
      within(dialog).getByRole('button', { name: 'View certificate' })
    ).toBeEnabled()
    for (const name of ['Mark as issued', 'Reject', 'Approve title']) {
      expect(
        within(dialog).queryByRole('button', { name })
      ).not.toBeInTheDocument()
    }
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
        invoice={makeDetail('pending', 'verified')}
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
        invoice={makeDetail('pending', 'verified')}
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
        invoice={makeDetail('pending', 'verified')}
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
