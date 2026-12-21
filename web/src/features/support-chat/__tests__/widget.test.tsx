import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  Outlet,
  RouterProvider,
} from '@tanstack/react-router'
import { act, render, waitFor } from '@testing-library/react'
import i18next from 'i18next'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import { useAuthStore } from '@/stores/auth-store'

import { SupportChatWidget } from '../components/support-chat-widget'
import type { ChatwootWidget } from '../lib/chatwoot-sdk'

const WEBSITE_TOKEN = 'site-token'
const ENABLED_STATUS = {
  chatwoot_base_url: 'https://chat.example.com',
  chatwoot_website_token: WEBSITE_TOKEN,
  chatwoot_identity_enabled: true,
}
const IDENTITY = {
  identifier: 'llmhub:42',
  identifier_hash: 'signed-by-server',
  name: 'Alice',
}
const USER_COOKIE = `cw_user_${WEBSITE_TOKEN}`
/** Identities the fake SDK actually forwarded to the widget iframe. */
const identifiedInWidget: string[] = []

function mockServer(status: Record<string, unknown>) {
  // The HTTP API is the external boundary; every other module runs for real.
  return vi.spyOn(api, 'get').mockImplementation(async (url: string) => {
    if (url === '/api/status') return { data: { success: true, data: status } }
    if (url === '/api/user/chatwoot/identity') {
      return { data: { success: true, data: IDENTITY } }
    }
    throw new Error(`unexpected request ${url}`)
  })
}

function renderWidget(initialPath = '/') {
  const root = createRootRoute({
    component: () => (
      <>
        <Outlet />
        <SupportChatWidget />
      </>
    ),
  })
  // Mirrors the app: public pages at the root, console pages under the
  // pathless `_authenticated` layout.
  const consoleLayout = createRoute({
    getParentRoute: () => root,
    id: '_authenticated',
    component: Outlet,
  })
  const publicPage = (path: string) =>
    createRoute({ getParentRoute: () => root, path, component: () => null })
  const consolePage = (path: string) =>
    createRoute({
      getParentRoute: () => consoleLayout,
      path,
      component: () => null,
    })
  const router = createRouter({
    routeTree: root.addChildren([
      publicPage('/'),
      publicPage('/pricing'),
      consoleLayout.addChildren([consolePage('/usage-logs')]),
    ]),
    history: createMemoryHistory({ initialEntries: [initialPath] }),
  })
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
  return router
}

function sdkScript(): HTMLScriptElement | null {
  return document.querySelector('script#chatwoot-sdk')
}

/** Play the part of the remote SDK: run on script load, then report ready. */
async function finishLoadingSdk(): Promise<ChatwootWidget> {
  await act(() => vi.advanceTimersByTimeAsync(1500))
  const script = sdkScript()
  expect(script).not.toBeNull()
  const widget: ChatwootWidget = {
    hasLoaded: false,
    setUser: vi.fn((identifier: string) => {
      // Like the real SDK: skip when the user cookie already records this identity.
      if (
        document.cookie.split('; ').includes(`${USER_COOKIE}=${identifier}`)
      ) {
        return
      }
      identifiedInWidget.push(identifier)
      document.cookie = `${USER_COOKIE}=${identifier}; path=/`
    }),
    reset: vi.fn(),
    setLocale: vi.fn(),
    toggle: vi.fn(),
    toggleBubbleVisibility: vi.fn(),
  }
  window.chatwootSDK = {
    run: () => {
      window.$chatwoot = widget
    },
  }
  act(() => {
    script?.dispatchEvent(new Event('load'))
    widget.hasLoaded = true
    window.dispatchEvent(new Event('chatwoot:ready'))
  })
  return widget
}

function clearCookies() {
  for (const cookie of document.cookie.split(';')) {
    const name = cookie.split('=')[0].trim()
    if (name) document.cookie = `${name}=; path=/; max-age=0`
  }
}

beforeEach(() => {
  vi.useFakeTimers({ shouldAdvanceTime: true })
  localStorage.clear()
  clearCookies()
  identifiedInWidget.length = 0
  useAuthStore.getState().auth.setUser(null)
})

afterEach(async () => {
  vi.useRealTimers()
  sdkScript()?.remove()
  delete window.$chatwoot
  delete window.chatwootSDK
  delete window.chatwootSettings
  await i18next.changeLanguage('en')
})

it('does not load the Chatwoot SDK when the site has no widget configured', async () => {
  const get = mockServer({})
  renderWidget()

  await waitFor(() => expect(get).toHaveBeenCalledWith('/api/status'))
  await act(() => vi.advanceTimersByTimeAsync(1500))

  expect(sdkScript()).toBeNull()
})

it('loads the SDK from the configured site in the interface language', async () => {
  mockServer(ENABLED_STATUS)
  await i18next.changeLanguage('zhCN')
  renderWidget()

  await finishLoadingSdk()

  expect(sdkScript()?.src).toBe('https://chat.example.com/packs/js/sdk.js')
  expect(window.chatwootSettings).toMatchObject({ locale: 'zh_CN' })
})

it('identifies a signed-in user with the server-signed identity', async () => {
  mockServer(ENABLED_STATUS)
  useAuthStore.getState().auth.setUser({ id: 42, username: 'alice', role: 1 })
  renderWidget()

  const widget = await finishLoadingSdk()

  await waitFor(() =>
    expect(widget.setUser).toHaveBeenCalledWith('llmhub:42', {
      name: 'Alice',
      identifier_hash: 'signed-by-server',
    })
  )
  expect(localStorage.getItem(`support-chat-user:${WEBSITE_TOKEN}`)).toBe('42')
})

it('starts an anonymous chat session after the user signs out', async () => {
  mockServer(ENABLED_STATUS)
  useAuthStore.getState().auth.setUser({ id: 42, username: 'alice', role: 1 })
  renderWidget()
  const widget = await finishLoadingSdk()
  await waitFor(() => expect(widget.setUser).toHaveBeenCalled())
  widget.user = { name: 'Alice', identifier_hash: 'signed-by-server' }

  act(() => useAuthStore.getState().auth.setUser(null))

  await waitFor(() => expect(widget.reset).toHaveBeenCalledTimes(1))
  // The SDK re-sends a remembered user after reset; it must be forgotten.
  expect(widget.user).toBeUndefined()
  expect(localStorage.getItem(`support-chat-user:${WEBSITE_TOKEN}`)).toBeNull()
})

it('drops the previous user chat session before a signed-out visitor loads the widget', async () => {
  mockServer(ENABLED_STATUS)
  localStorage.setItem(`support-chat-user:${WEBSITE_TOKEN}`, '7')
  document.cookie = 'cw_conversation=previous-user-token; path=/'
  renderWidget()

  const widget = await finishLoadingSdk()

  expect(document.cookie).not.toContain('cw_conversation=')
  expect(localStorage.getItem(`support-chat-user:${WEBSITE_TOKEN}`)).toBeNull()
  expect(widget.reset).not.toHaveBeenCalled()
})

it('keeps the chat session of the same signed-in user across page loads', async () => {
  mockServer(ENABLED_STATUS)
  localStorage.setItem(`support-chat-user:${WEBSITE_TOKEN}`, '42')
  document.cookie = 'cw_conversation=own-token; path=/'
  useAuthStore.getState().auth.setUser({ id: 42, username: 'alice', role: 1 })
  renderWidget()

  await finishLoadingSdk()

  expect(document.cookie).toContain('cw_conversation=own-token')
})

it('identifies the signed-in user again when the browser kept the identity cookie from an earlier visit', async () => {
  // Chatwoot may have deleted or merged the contact behind that cookie since,
  // so trusting the cookie would leave the user chatting anonymously.
  mockServer(ENABLED_STATUS)
  localStorage.setItem(`support-chat-user:${WEBSITE_TOKEN}`, '42')
  document.cookie = 'cw_conversation=new-anonymous-token; path=/'
  document.cookie = `${USER_COOKIE}=llmhub:42; path=/`
  useAuthStore.getState().auth.setUser({ id: 42, username: 'alice', role: 1 })
  renderWidget()

  const widget = await finishLoadingSdk()

  await waitFor(() => expect(widget.setUser).toHaveBeenCalled())
  expect(identifiedInWidget).toEqual(['llmhub:42'])
  expect(document.cookie).toContain('cw_conversation=new-anonymous-token')
})

it('hides the launcher bubble on console pages and shows it on public pages', async () => {
  // Console pages keep tables' pagination and side sheets' buttons in the
  // bottom-right corner; there the chat opens from the header button instead.
  mockServer(ENABLED_STATUS)
  const router = renderWidget('/usage-logs')
  const widget = await finishLoadingSdk()

  expect(window.chatwootSettings).toMatchObject({ hideMessageBubble: true })
  await waitFor(() =>
    expect(widget.toggleBubbleVisibility).toHaveBeenLastCalledWith('hide')
  )

  await act(() => router.navigate({ to: '/pricing' }))

  await waitFor(() =>
    expect(widget.toggleBubbleVisibility).toHaveBeenLastCalledWith('show')
  )
})

it('switches the widget language when the interface language changes', async () => {
  mockServer(ENABLED_STATUS)
  renderWidget()
  const widget = await finishLoadingSdk()

  await act(() => i18next.changeLanguage('zhTW'))

  await waitFor(() =>
    expect(widget.setLocale).toHaveBeenLastCalledWith('zh_TW')
  )
})
