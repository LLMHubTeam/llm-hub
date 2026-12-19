// [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染测试] -- LLM Hub
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, render, screen } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, describe, expect, test, vi } from 'vitest'

import { STATUS_QUERY_KEY } from '@/lib/status-query'
import { useSystemConfigStore } from '@/stores/system-config-store'

import { Footer } from '../footer'

// Router links need a router context the footer does not own.
vi.mock('@tanstack/react-router', () => ({
  Link: (props: { to: string; children: ReactNode; className?: string }) => (
    <a href={props.to} className={props.className}>
      {props.children}
    </a>
  ),
}))

function renderFooter(footerHtml: string): void {
  useSystemConfigStore.getState().setConfig({ footerHtml })
  const queryClient = new QueryClient()
  queryClient.setQueryData(STATUS_QUERY_KEY, {
    user_agreement_enabled: true,
    privacy_policy_enabled: true,
  })
  render(
    <QueryClientProvider client={queryClient}>
      <Footer />
    </QueryClientProvider>
  )
}

afterEach(() => {
  cleanup()
  useSystemConfigStore.getState().setConfig({ footerHtml: undefined })
})

describe('custom footer legal links', () => {
  test('footer HTML that already links both legal pages shows each link once', () => {
    renderFooter(
      '<a href="https://www.example.com/user-agreement">用户协议</a>' +
        '<a href="https://www.example.com/privacy-policy">隐私政策</a>'
    )

    expect(
      document.querySelectorAll('footer a[href*="user-agreement"]')
    ).toHaveLength(1)
    expect(
      document.querySelectorAll('footer a[href*="privacy-policy"]')
    ).toHaveLength(1)
    expect(screen.queryByText('User Agreement')).toBeNull()
    expect(screen.queryByText('Privacy Policy')).toBeNull()
  })

  test('footer HTML missing one legal page still gets the enabled one appended', () => {
    renderFooter('<a href="/user-agreement">Terms</a>')

    expect(screen.queryByText('User Agreement')).toBeNull()
    expect(
      screen.getByRole('link', { name: 'Privacy Policy' })
    ).toHaveAttribute('href', '/privacy-policy')
  })

  test('footer HTML without legal links gets both enabled links appended', () => {
    renderFooter('<p>Contact us</p>')

    expect(screen.getByRole('link', { name: 'User Agreement' })).toBeVisible()
    expect(screen.getByRole('link', { name: 'Privacy Policy' })).toBeVisible()
  })
})
// [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染测试] -- LLM Hub
