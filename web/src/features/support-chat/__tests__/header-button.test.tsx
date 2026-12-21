import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { SupportChatHeaderButton } from '../components/support-chat-header-button'
import type { ChatwootWidget } from '../lib/chatwoot-sdk'

function mockStatus(status: Record<string, unknown>) {
  // The HTTP API is the external boundary; every other module runs for real.
  return vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/status') return { data: { success: true, data: status } }
    throw new Error(`unexpected request ${url}`)
  })
}

function renderButton() {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <SupportChatHeaderButton />
    </QueryClientProvider>
  )
}

function loadedWidget(): ChatwootWidget {
  const widget: ChatwootWidget = {
    hasLoaded: true,
    setUser: vi.fn(),
    reset: vi.fn(),
    setLocale: vi.fn(),
    toggle: vi.fn(),
    toggleBubbleVisibility: vi.fn(),
  }
  window.$chatwoot = widget
  return widget
}

beforeEach(() => {
  localStorage.clear()
})

afterEach(() => {
  vi.restoreAllMocks()
  delete window.$chatwoot
})

it('opens the support chat from the header button when the site offers chat', async () => {
  mockStatus({
    chatwoot_base_url: 'https://chat.example.com',
    chatwoot_website_token: 'site-token',
  })
  const widget = loadedWidget()
  renderButton()

  const button = await screen.findByRole('button', { name: 'Contact support' })
  await userEvent.click(button)

  expect(widget.toggle).toHaveBeenCalledWith('open')
})

it('shows no header button when the site has no support chat configured', async () => {
  const get = mockStatus({})
  renderButton()

  await waitFor(() => expect(get).toHaveBeenCalledWith('/api/status'))

  expect(
    screen.queryByRole('button', { name: 'Contact support' })
  ).not.toBeInTheDocument()
})
