import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { Wallet } from '../index'
import type { PresetAmount, TopupInfo } from '../types'

const topupInfo = {
  enable_online_topup: true,
  enable_stripe_topup: false,
  pay_methods: [],
  min_topup: 10,
  stripe_min_topup: 10,
  amount_options: [10, 50],
  discount: {},
} as TopupInfo
const presetAmounts: PresetAmount[] = [{ value: 10 }, { value: 50 }]

vi.mock('@/hooks/use-status', () => ({ useStatus: () => ({ status: {} }) }))
vi.mock('@/hooks/use-system-config', () => ({
  useSystemConfig: () => ({ currency: { quotaDisplayType: 'USD' } }),
}))
vi.mock('@/lib/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/lib/api')>()),
  getSelf: vi.fn().mockResolvedValue({ success: false }),
}))
vi.mock('../hooks', () => ({
  useTopupInfo: () => ({ topupInfo, presetAmounts, loading: false }),
  usePayment: () => ({
    amount: 0,
    calculating: false,
    processing: false,
    calculatePaymentAmount: vi.fn(),
    processPayment: vi.fn(),
  }),
  useAffiliate: () => ({
    affiliateLink: '',
    loading: false,
    transferQuota: vi.fn(),
    transferring: false,
  }),
  useRedemption: () => ({ redeeming: false, redeemCode: vi.fn() }),
  useCreemPayment: () => ({ processing: false, processCreemPayment: vi.fn() }),
  useWaffoPayment: () => ({ processing: false, processWaffoPayment: vi.fn() }),
  useWaffoPancakePayment: () => ({
    processing: false,
    processWaffoPancakePayment: vi.fn(),
  }),
}))
vi.mock('../components/wallet-stats-card', () => ({
  WalletStatsCard: () => null,
}))
vi.mock('../components/subscription-plans-card', () => ({
  SubscriptionPlansCard: () => null,
}))
vi.mock('../components/affiliate-rewards-card', () => ({
  AffiliateRewardsCard: () => null,
}))
vi.mock('@/components/layout', () => {
  const Layout = (props: { children: React.ReactNode }) => (
    <div>{props.children}</div>
  )
  Layout.Title = (props: { children: React.ReactNode }) => (
    <h1>{props.children}</h1>
  )
  Layout.Content = Layout
  return { SectionPageLayout: Layout }
})

function presetButton(value: string) {
  const funds = document.querySelector('#wallet-add-funds') as HTMLElement
  return within(funds).getByRole('button', { name: value })
}

describe('Wallet recharge preset highlight', () => {
  afterEach(() => {
    vi.clearAllMocks()
  })

  it('highlights the preset equal to the minimum amount on load', async () => {
    render(<Wallet />)

    expect(await screen.findByDisplayValue('10')).toBeTruthy()
    expect(presetButton('10').getAttribute('aria-pressed')).toBe('true')
    expect(presetButton('50').getAttribute('aria-pressed')).toBe('false')
  })

  it('highlights a preset when the typed amount equals it and clears it otherwise', async () => {
    render(<Wallet />)
    const input = await screen.findByDisplayValue('10')

    await userEvent.clear(input)
    await userEvent.type(input, '50')
    expect(presetButton('50').getAttribute('aria-pressed')).toBe('true')

    await userEvent.type(input, '1')
    expect(presetButton('50').getAttribute('aria-pressed')).toBe('false')
    expect(presetButton('10').getAttribute('aria-pressed')).toBe('false')
  })

  it('highlights a preset after it is clicked', async () => {
    render(<Wallet />)
    await screen.findByDisplayValue('10')

    await userEvent.click(presetButton('50'))

    expect(presetButton('50').getAttribute('aria-pressed')).toBe('true')
    expect(presetButton('10').getAttribute('aria-pressed')).toBe('false')
  })
})
