import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { beforeEach, describe, expect, it, vi } from 'vitest'

import { InvoiceTitleDialog } from '../components/invoice-title-dialog'
import type { InvoiceTitle } from '../types'

const mutateAsync = vi.fn()

vi.mock('../hooks/use-invoices', () => ({
  useSaveInvoiceTitle: () => ({ mutateAsync, isPending: false }),
}))

const verifiedTitle: InvoiceTitle = {
  id: 7,
  name: '测试科技有限公司',
  tax_id: '914403001922038216',
  address: '',
  phone: '',
  bank_name: '',
  bank_account: '',
  is_default: true,
  verify_status: 'verified',
  license_attachment_id: 3,
  reject_reason: '',
  verified_at: 1780000000,
  created_at: 1780000000,
  updated_at: 1780000000,
}

const OPTIONAL_LICENSE =
  'Business license or registration certificate (optional)'

describe('InvoiceTitleDialog certificate rules', () => {
  beforeEach(() => {
    mutateAsync.mockReset()
    mutateAsync.mockResolvedValue(verifiedTitle)
  })

  it('creates a title from the name and credit code alone', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    render(<InvoiceTitleDialog open onOpenChange={onOpenChange} />)

    await user.type(screen.getByLabelText('Organization name'), '测试大学')
    await user.type(
      screen.getByLabelText('Unified social credit code'),
      '914403001922038216'
    )
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(mutateAsync).toHaveBeenCalledWith({
      id: undefined,
      payload: expect.objectContaining({
        name: '测试大学',
        tax_id: '914403001922038216',
        license: null,
      }),
    })
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('saves optional field edits without a new certificate', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    render(
      <InvoiceTitleDialog
        open
        onOpenChange={onOpenChange}
        title={verifiedTitle}
      />
    )

    expect(
      screen.getByLabelText(
        'Business license or registration certificate (upload only to replace it)'
      )
    ).toBeInTheDocument()
    await user.type(screen.getByLabelText('Address (optional)'), '深圳市')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(mutateAsync).toHaveBeenCalledWith({
      id: 7,
      payload: expect.objectContaining({ address: '深圳市', license: null }),
    })
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('warns that a new credit code goes back to review and saves it', async () => {
    const user = userEvent.setup()
    render(
      <InvoiceTitleDialog
        open
        onOpenChange={vi.fn()}
        title={{ ...verifiedTitle, license_attachment_id: 0 }}
      />
    )

    const taxId = screen.getByLabelText('Unified social credit code')
    await user.clear(taxId)
    await user.type(taxId, '91330100716105852F')
    expect(
      screen.getByText(
        'Changing the name or credit code sends the title back to review.'
      )
    ).toBeVisible()
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(mutateAsync).toHaveBeenCalledWith({
      id: 7,
      payload: expect.objectContaining({
        tax_id: '91330100716105852F',
        license: null,
      }),
    })
  })

  it('rejects an unsupported certificate file before upload', async () => {
    const user = userEvent.setup({ applyAccept: false })
    render(<InvoiceTitleDialog open onOpenChange={vi.fn()} />)

    await user.upload(
      screen.getByLabelText(OPTIONAL_LICENSE),
      new File(['gif'], 'license.gif', { type: 'image/gif' })
    )

    expect(
      screen.getByText(
        'The certificate must be a JPG, PNG or PDF file no larger than 2 MB'
      )
    ).toBeVisible()
  })
})
