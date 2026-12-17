import { describe, expect, it } from 'vitest'

import {
  invoiceIssueFormSchema,
  invoiceReasonFormSchema,
  invoiceTitleFormSchema,
  isValidUnifiedSocialCreditCode,
  normalizeTaxId,
  validateLicenseFile,
} from '../lib/schema'

const LICENSE_ERROR =
  'The business license must be a JPG, PNG or PDF file no larger than 2 MB'

describe('unified social credit code', () => {
  it.each([
    ['914403001922038216', true],
    ['91330100716105852F', true],
    ['914403001922038217', false],
    ['91440300192203821I', false],
    ['440300192203821', false],
  ])('validates %s as %s', (code, expected) => {
    expect(isValidUnifiedSocialCreditCode(code)).toBe(expected)
  })

  it('accepts lowercase input with spaces after normalization', () => {
    expect(
      isValidUnifiedSocialCreditCode(normalizeTaxId(' 9144 0300 7152 6726xg '))
    ).toBe(true)
  })
})

describe('invoice title form schema', () => {
  const valid = {
    name: '  测试科技有限公司 ',
    tax_id: '9144030071526726xg',
    address: '',
    phone: '',
    bank_name: '',
    bank_account: '6222 0000 1234',
    is_default: false,
  }

  it('normalizes the name, tax ID and bank account', () => {
    const result = invoiceTitleFormSchema.parse(valid)

    expect(result.name).toBe('测试科技有限公司')
    expect(result.tax_id).toBe('9144030071526726XG')
    expect(result.bank_account).toBe('62220000' + '1234')
  })

  it('rejects a tax ID with a wrong check character', () => {
    const result = invoiceTitleFormSchema.safeParse({
      ...valid,
      tax_id: '914403001922038217',
    })

    expect(result.success).toBe(false)
    expect(result.error?.issues[0]?.message).toBe(
      'Enter a valid 18-character unified social credit code'
    )
  })

  it('rejects a blank company name', () => {
    const result = invoiceTitleFormSchema.safeParse({ ...valid, name: '   ' })

    expect(result.success).toBe(false)
    expect(result.error?.issues[0]?.path).toEqual(['name'])
  })
})

describe('business license file', () => {
  it('accepts a PNG under 2 MB', () => {
    const file = new File(['png'], 'license.png', { type: 'image/png' })

    expect(validateLicenseFile(file)).toBeNull()
  })

  it('rejects an unsupported type', () => {
    const file = new File(['gif'], 'license.gif', { type: 'image/gif' })

    expect(validateLicenseFile(file)).toBe(LICENSE_ERROR)
  })

  it('rejects a file over 2 MB', () => {
    const file = new File([new Uint8Array(2 * 1024 * 1024 + 1)], 'big.pdf', {
      type: 'application/pdf',
    })

    expect(validateLicenseFile(file)).toBe(LICENSE_ERROR)
  })

  it('rejects an empty file', () => {
    const file = new File([], 'empty.png', { type: 'image/png' })

    expect(validateLicenseFile(file)).toBe(LICENSE_ERROR)
  })
})

describe('invoice number', () => {
  it('accepts 20 digits typed with spaces and strips them', () => {
    const result = invoiceIssueFormSchema.safeParse({
      invoice_number: ' 2644 2000 0000 1234 5678 ',
    })

    expect(result.success).toBe(true)
    expect(result.data?.invoice_number).toBe('26442000000012345678')
  })

  it.each([
    ['too short', '2644200000001234567'],
    ['too long', '264420000000123456789'],
    ['with a letter', '2644200000001234567X'],
    ['empty', ''],
  ])('rejects a number that is %s', (_, value) => {
    const result = invoiceIssueFormSchema.safeParse({ invoice_number: value })

    expect(result.success).toBe(false)
    expect(result.error?.issues[0]?.message).toBe(
      'Enter the 20-digit digital invoice number'
    )
  })
})

describe('review reason', () => {
  it('trims the reason', () => {
    const result = invoiceReasonFormSchema.safeParse({ reason: '  金额有误 ' })

    expect(result.data?.reason).toBe('金额有误')
  })

  it.each([
    ['blank', '   '],
    ['over 200 characters', '因'.repeat(201)],
  ])('rejects a reason that is %s', (_, reason) => {
    const result = invoiceReasonFormSchema.safeParse({ reason })

    expect(result.success).toBe(false)
    expect(result.error?.issues[0]?.message).toBe(
      'Enter a reason, up to 200 characters'
    )
  })
})
