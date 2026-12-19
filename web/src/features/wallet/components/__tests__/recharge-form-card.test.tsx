// [LLM Hub BEGIN: 充值表单汇率转换与自定义金额测试] -- LLM Hub
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { useState } from 'react'
import { describe, expect, test, vi } from 'vitest'

import type { TopupInfo } from '../../types'
import { RechargeFormCard } from '../recharge-form-card'

const mockTopupInfo: TopupInfo = {
  enable_online_topup: true,
  enable_stripe_topup: false,
  min_topup: 1.25,
  stripe_min_topup: 1,
  pay_methods: [
    {
      name: 'Alipay',
      type: 'alipay',
      min_topup: 1.25,
    },
  ],
  amount_options: [1.25, 2.5],
  discount: {},
  creem_products: [],
  waffo_pay_methods: [],
}

const mockPresets = [{ value: 1.25 }, { value: 2.5 }]

describe('RechargeFormCard currency conversion', () => {
  test('displays converted amount in custom amount input when usdExchangeRate is set', () => {
    render(
      <RechargeFormCard
        topupInfo={mockTopupInfo}
        presetAmounts={mockPresets}
        selectedPreset={1.25}
        onSelectPreset={vi.fn()}
        topupAmount={1.25}
        onTopupAmountChange={vi.fn()}
        paymentAmount={10}
        calculating={false}
        onPaymentMethodSelect={vi.fn()}
        paymentLoading={null}
        redemptionCode=''
        onRedemptionCodeChange={vi.fn()}
        onRedeem={vi.fn()}
        redeeming={false}
        usdExchangeRate={8}
      />
    )

    const input = screen.getByRole('spinbutton') as HTMLInputElement
    expect(input.value).toBe('10')
    expect(input.placeholder).toBe('Minimum 10')
  })

  test('converts user entered amount from display currency to USD', async () => {
    const user = userEvent.setup()
    const handleTopupAmountChange = vi.fn()

    render(
      <RechargeFormCard
        topupInfo={mockTopupInfo}
        presetAmounts={mockPresets}
        selectedPreset={null}
        onSelectPreset={vi.fn()}
        topupAmount={1.25}
        onTopupAmountChange={handleTopupAmountChange}
        paymentAmount={10}
        calculating={false}
        onPaymentMethodSelect={vi.fn()}
        paymentLoading={null}
        redemptionCode=''
        onRedemptionCodeChange={vi.fn()}
        onRedeem={vi.fn()}
        redeeming={false}
        usdExchangeRate={8}
      />
    )

    const input = screen.getByRole('spinbutton')
    await user.clear(input)
    await user.type(input, '20')

    // 20 in display currency / 8 = 2.5 in USD
    expect(handleTopupAmountChange).toHaveBeenLastCalledWith(2.5)
  })

  test('preset buttons display amounts in local currency', () => {
    render(
      <RechargeFormCard
        topupInfo={mockTopupInfo}
        presetAmounts={mockPresets}
        selectedPreset={1.25}
        onSelectPreset={vi.fn()}
        topupAmount={1.25}
        onTopupAmountChange={vi.fn()}
        paymentAmount={10}
        calculating={false}
        onPaymentMethodSelect={vi.fn()}
        paymentLoading={null}
        redemptionCode=''
        onRedemptionCodeChange={vi.fn()}
        onRedeem={vi.fn()}
        redeeming={false}
        usdExchangeRate={8}
      />
    )

    // 1.25 * 8 = 10, 2.5 * 8 = 20
    expect(screen.getAllByText('10').length).toBeGreaterThanOrEqual(1)
    expect(screen.getByText('20')).toBeInTheDocument()
  })
})

// The wallet page owns the amount; the card mirrors it in the text field.
function AmountHarness(props: { initial: number }) {
  const [amount, setAmount] = useState(props.initial)
  return (
    <>
      <button type='button' onClick={() => setAmount(2.5)}>
        Pick 2.5 USD
      </button>
      <RechargeFormCard
        topupInfo={mockTopupInfo}
        presetAmounts={mockPresets}
        selectedPreset={null}
        onSelectPreset={vi.fn()}
        topupAmount={amount}
        onTopupAmountChange={setAmount}
        paymentAmount={10}
        calculating={false}
        onPaymentMethodSelect={vi.fn()}
        paymentLoading={null}
        redemptionCode=''
        onRedemptionCodeChange={vi.fn()}
        onRedeem={vi.fn()}
        redeeming={false}
        usdExchangeRate={8}
      />
    </>
  )
}

describe('RechargeFormCard amount field', () => {
  test('shows the new amount when the page changes it', async () => {
    const user = userEvent.setup()
    render(<AmountHarness initial={1.25} />)

    await user.click(screen.getByRole('button', { name: 'Pick 2.5 USD' }))

    expect(screen.getByRole('spinbutton')).toHaveValue(20)
  })

  test('keeps showing a newly typed amount after the page takes it', async () => {
    const user = userEvent.setup()
    render(<AmountHarness initial={1.25} />)
    const input = screen.getByRole('spinbutton') as HTMLInputElement

    await user.clear(input)
    await user.type(input, '24')

    expect(input.value).toBe('24')
  })

  test('stays empty after the user clears it', async () => {
    const user = userEvent.setup()
    render(<AmountHarness initial={1.25} />)
    const input = screen.getByRole('spinbutton') as HTMLInputElement

    await user.clear(input)

    expect(input.value).toBe('')
  })
})
// [LLM Hub END: 充值表单汇率转换与自定义金额测试] -- LLM Hub
