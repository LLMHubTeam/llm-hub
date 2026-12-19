// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）交互测试] -- LLM Hub
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, test, vi } from 'vitest'

import { LandingPage } from '../landing-page'

// @lobehub/icons pulls JSON assets the vitest ESM loader rejects; icon
// rendering is not part of the contracts under test.
vi.mock('@/lib/lobe-icon', () => ({
  getLobeIcon: () => null,
}))

vi.mock('@/features/dashboard/hooks/use-status-data', () => ({
  useServerAddress: () => 'https://api.example.com/',
}))

vi.mock('@/hooks/use-system-config', () => ({
  useSystemConfig: () => ({ systemName: 'LLM Hub', logo: '' }),
}))

function routeButton(name: RegExp) {
  const group = screen.getByRole('group', { name: 'Choose a target model' })
  return within(group).getByRole('button', { name })
}

function codeSection() {
  return screen.getByRole('region', { name: 'Code examples' })
}

describe('LandingPage', () => {
  test('copy endpoint shows the configured server address without a trailing slash', () => {
    render(<LandingPage />)

    const copy = screen.getByRole('button', { name: 'Copy API endpoint' })
    expect(copy).toHaveTextContent('https://api.example.com')
    expect(copy).not.toHaveTextContent('https://api.example.com/')
  })

  test('choosing a hero model routes to it and opens its native SDK example', async () => {
    const user = userEvent.setup()
    render(<LandingPage />)

    await user.click(screen.getByRole('button', { name: 'Claude' }))

    expect(routeButton(/Claude Fable 5\.2/)).toHaveAttribute(
      'aria-pressed',
      'true'
    )
    expect(routeButton(/GPT-6\.2 Sol/)).toHaveAttribute('aria-pressed', 'false')
    expect(screen.getByRole('tab', { name: 'Anthropic SDK' })).toHaveAttribute(
      'aria-selected',
      'true'
    )
    expect(codeSection()).toHaveFocus()
    await waitFor(() =>
      expect(codeSection()).toHaveTextContent('model="claude-sonnet-5-5"')
    )
  })

  test('choosing a route destination presses it without changing the code sample', async () => {
    const user = userEvent.setup()
    render(<LandingPage />)

    await user.click(routeButton(/DeepSeek V4\.1 Flash/))

    expect(routeButton(/DeepSeek V4\.1 Flash/)).toHaveAttribute(
      'aria-pressed',
      'true'
    )
    expect(routeButton(/GPT-6\.2 Sol/)).toHaveAttribute('aria-pressed', 'false')
    await waitFor(() =>
      expect(codeSection()).toHaveTextContent('model="gpt-6.2-sol"')
    )
    expect(codeSection()).not.toHaveTextContent('deepseek-v4.1-flash')
  })
})
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）交互测试] -- LLM Hub
