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
  reject_reason: '',
  verified_at: 1780000000,
  created_at: 1780000000,
  updated_at: 1780000000,
}

const LICENSE_REQUIRED = 'Upload the business license of this company'

describe('InvoiceTitleDialog license rules', () => {
  beforeEach(() => {
    mutateAsync.mockResolvedValue(verifiedTitle)
  })

  it('requires a license when creating a title', async () => {
    const user = userEvent.setup()
    render(<InvoiceTitleDialog open onOpenChange={vi.fn()} />)

    await user.type(screen.getByLabelText('Company name'), '测试科技有限公司')
    await user.type(
      screen.getByLabelText('Unified social credit code'),
      '914403001922038216'
    )
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText(LICENSE_REQUIRED)).toBeVisible()
    expect(screen.getByLabelText('Business license')).toHaveAttribute(
      'aria-invalid',
      'true'
    )
    expect(mutateAsync).not.toHaveBeenCalled()
  })

  it('saves optional field edits without a new license', async () => {
    const user = userEvent.setup()
    const onOpenChange = vi.fn()
    render(
      <InvoiceTitleDialog
        open
        onOpenChange={onOpenChange}
        title={verifiedTitle}
      />
    )

    await user.type(screen.getByLabelText('Address (optional)'), '深圳市')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(mutateAsync).toHaveBeenCalledWith({
      id: 7,
      payload: expect.objectContaining({ address: '深圳市', license: null }),
    })
    expect(onOpenChange).toHaveBeenCalledWith(false)
  })

  it('requires a new license after the credit code changes', async () => {
    const user = userEvent.setup()
    render(
      <InvoiceTitleDialog open onOpenChange={vi.fn()} title={verifiedTitle} />
    )

    const taxId = screen.getByLabelText('Unified social credit code')
    await user.clear(taxId)
    await user.type(taxId, '91330100716105852F')
    await user.click(screen.getByRole('button', { name: 'Save' }))

    expect(await screen.findByText(LICENSE_REQUIRED)).toBeVisible()
    expect(mutateAsync).not.toHaveBeenCalled()
  })

  it('rejects an unsupported license file before upload', async () => {
    const user = userEvent.setup({ applyAccept: false })
    render(<InvoiceTitleDialog open onOpenChange={vi.fn()} />)

    await user.upload(
      screen.getByLabelText('Business license'),
      new File(['gif'], 'license.gif', { type: 'image/gif' })
    )

    expect(
      screen.getByText(
        'The business license must be a JPG, PNG or PDF file no larger than 2 MB'
      )
    ).toBeVisible()
  })
})
