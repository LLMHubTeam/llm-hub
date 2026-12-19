import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'
import { Route as OAuthCallbackRoute } from '@/routes/oauth/$provider'

import { SignUp } from '../../sign-up'
import type { SystemStatus } from '../../types'
import { SignIn } from '../index'

const mocks = vi.hoisted(() => ({
  status: null as SystemStatus | null,
  createOAuthFlow: vi.fn(),
  navigate: vi.fn(),
  search: {} as Record<string, string>,
}))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: mocks.status }),
}))
vi.mock('@tanstack/react-router', () => ({
  Link: (props: { children: React.ReactNode }) => (
    <a href='/'>{props.children}</a>
  ),
  useNavigate: () => mocks.navigate,
  useSearch: () => mocks.search,
  useParams: () => ({ provider: 'oidc' }),
  createFileRoute: () => (options: unknown) => ({ options }),
}))
vi.mock('../../auth-layout', () => ({
  AuthLayout: (props: { children: React.ReactNode }) => (
    <div>{props.children}</div>
  ),
}))
vi.mock('@/features/auth/api', async (importOriginal) => ({
  ...(await importOriginal<typeof import('@/features/auth/api')>()),
  logout: vi.fn().mockResolvedValue({ success: true }),
  createOAuthFlow: mocks.createOAuthFlow,
}))

const oidcOnlyStatus = {
  password_login_enabled: true,
  password_register_enabled: false,
  register_enabled: true,
  user_agreement_enabled: true,
  privacy_policy_enabled: true,
  oidc_enabled: true,
  oidc_authorization_endpoint: 'https://idp.example.com/login/oauth/authorize',
  oidc_client_id: 'client',
  oidc_display_name: 'Casdoor',
} as SystemStatus

function renderPage(page: React.ReactNode, status: SystemStatus, url: string) {
  mocks.status = status
  window.history.replaceState({}, '', url)
  render(
    <QueryClientProvider client={new QueryClient()}>{page}</QueryClientProvider>
  )
}

function openedUrl(open: ReturnType<typeof vi.spyOn>): URL {
  return new URL(String(open.mock.calls[0]?.[0]))
}

describe('sign-in and sign-up pages when OIDC is the only method', () => {
  let open: ReturnType<typeof vi.spyOn>

  beforeEach(() => {
    open = vi.spyOn(window, 'open').mockReturnValue(null)
    mocks.createOAuthFlow.mockResolvedValue('state-1')
  })

  afterEach(() => {
    open.mockRestore()
    mocks.status = null
    mocks.createOAuthFlow.mockReset()
    window.history.replaceState({}, '', '/')
  })

  it('sign-in goes straight to the provider login page', async () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in')

    expect(screen.getByRole('status').textContent).toContain(
      'Redirecting to OIDC login...'
    )
    await waitFor(() => expect(open).toHaveBeenCalledTimes(1))
    const url = openedUrl(open)
    expect(url.pathname).toBe('/login/oauth/authorize')
    expect(url.searchParams.get('state')).toBe('state-1')
    expect(mocks.createOAuthFlow).toHaveBeenCalledWith('oidc', 'login')
  })

  it('sign-in shows no sign-up link, terms, cancel or password form while redirecting', () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in')

    expect(screen.queryByRole('link', { name: 'Sign up' })).toBeNull()
    expect(
      screen.queryByText('By clicking sign in, you agree to our', {
        exact: false,
      })
    ).toBeNull()
    expect(screen.queryByRole('button', { name: 'Cancel' })).toBeNull()
    expect(screen.queryByLabelText('Username or Email')).toBeNull()
  })

  it('sign-up goes straight to the Casdoor registration page', async () => {
    renderPage(<SignUp />, oidcOnlyStatus, '/sign-up')

    await waitFor(() => expect(open).toHaveBeenCalledTimes(1))
    const url = openedUrl(open)
    expect(url.pathname).toBe('/signup/oauth/authorize')
    expect(url.searchParams.get('client_id')).toBe('client')
    expect(url.searchParams.get('state')).toBe('state-1')
    expect(screen.queryByRole('link', { name: 'Sign in' })).toBeNull()
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('sign-up keeps the login URL for a provider without a Casdoor path', async () => {
    renderPage(
      <SignUp />,
      {
        ...oidcOnlyStatus,
        oidc_authorization_endpoint: 'https://idp.example.com/oauth2/authorize',
      } as SystemStatus,
      '/sign-up'
    )

    await waitFor(() => expect(open).toHaveBeenCalledTimes(1))
    expect(openedUrl(open).pathname).toBe('/oauth2/authorize')
  })

  it('sign-in after a failed sign-in shows the failure and retries from the button', async () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in?login_failed=true')

    expect(screen.getByRole('alert').textContent).toBe(
      'Sign-in did not complete. Please try again.'
    )
    expect(mocks.createOAuthFlow).not.toHaveBeenCalled()
    expect(screen.queryByRole('link', { name: 'Sign up' })).toBeNull()

    await userEvent.click(
      screen.getByRole('button', { name: 'Continue with Casdoor' })
    )

    expect(mocks.createOAuthFlow).toHaveBeenCalledWith('oidc', 'login')
  })

  it('sign-in falls back to the OIDC button when the redirect fails to start', async () => {
    mocks.createOAuthFlow.mockRejectedValue(new Error('flow unavailable'))
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in')

    expect(
      await screen.findByRole('button', { name: 'Continue with Casdoor' })
    ).toBeTruthy()
    expect(mocks.createOAuthFlow).toHaveBeenCalledTimes(1)
    expect(open).not.toHaveBeenCalled()
  })

  it('sign-in keeps the full form and terms without redirecting when password registration is on', () => {
    renderPage(
      <SignIn />,
      { ...oidcOnlyStatus, password_register_enabled: true } as SystemStatus,
      '/sign-in'
    )

    expect(screen.getByRole('link', { name: 'Sign up' })).toBeTruthy()
    expect(
      screen.getByText('By clicking sign in, you agree to our', {
        exact: false,
      })
    ).toBeTruthy()
    expect(screen.getByLabelText('Username or Email')).toBeTruthy()
    expect(mocks.createOAuthFlow).not.toHaveBeenCalled()
  })

  it('sign-in shows the password form without redirecting when password_login=true is requested', () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in?password_login=true')

    expect(screen.getByLabelText('Username or Email')).toBeTruthy()
    expect(mocks.createOAuthFlow).not.toHaveBeenCalled()
  })
})

describe('OAuth callback failures', () => {
  afterEach(() => {
    vi.restoreAllMocks()
    mocks.navigate.mockReset()
    mocks.search = {}
  })

  function renderCallback() {
    const Callback = (
      OAuthCallbackRoute as unknown as {
        options: { component: () => React.ReactNode }
      }
    ).options.component
    render(
      <QueryClientProvider client={new QueryClient()}>
        <Callback />
      </QueryClientProvider>
    )
  }

  it('returns to sign-in marked as failed when the OIDC login is rejected', async () => {
    mocks.search = { code: 'code-1', state: 'state-1' }
    vi.spyOn(api, 'get').mockResolvedValue({
      data: { success: false, message: 'User is disabled' },
    })

    renderCallback()

    await waitFor(() =>
      expect(mocks.navigate).toHaveBeenCalledWith({
        href: '/sign-in?login_failed=true',
        replace: true,
      })
    )
  })

  it('returns to sign-in marked as failed when the callback has no code', async () => {
    renderCallback()

    await waitFor(() =>
      expect(mocks.navigate).toHaveBeenCalledWith({
        href: '/sign-in?login_failed=true',
        replace: true,
      })
    )
  })
})
