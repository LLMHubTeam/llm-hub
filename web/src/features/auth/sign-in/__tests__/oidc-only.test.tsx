import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { SignUp } from '../../sign-up'
import type { SystemStatus } from '../../types'
import { SignIn } from '../index'

const mocks = vi.hoisted(() => ({
  status: null as SystemStatus | null,
  createOAuthFlow: vi.fn(),
}))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: mocks.status }),
}))
vi.mock('@tanstack/react-router', () => ({
  Link: (props: { children: React.ReactNode }) => (
    <a href='/'>{props.children}</a>
  ),
  useNavigate: () => vi.fn(),
  useSearch: () => ({}),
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

describe('sign-in and sign-up pages when OIDC is the only method', () => {
  afterEach(() => {
    mocks.status = null
    mocks.createOAuthFlow.mockReset()
    window.history.replaceState({}, '', '/')
  })

  it('sign-in shows only the OIDC button without sign-up link, terms or cancel', () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in')

    expect(
      screen.getByRole('button', { name: 'Continue with Casdoor' })
    ).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Sign up' })).toBeNull()
    expect(
      screen.queryByText('By clicking sign in, you agree to our', {
        exact: false,
      })
    ).toBeNull()
    expect(screen.queryByText('User Agreement')).toBeNull()
    expect(screen.queryByText('Privacy Policy')).toBeNull()
    expect(screen.queryByRole('button', { name: 'Cancel' })).toBeNull()
    expect(screen.queryByLabelText('Username or Email')).toBeNull()
  })

  it('sign-in does not start the OIDC redirect by itself', () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in')

    expect(screen.queryByRole('status')).toBeNull()
    expect(mocks.createOAuthFlow).not.toHaveBeenCalled()
  })

  it('sign-in keeps the full form and terms when password registration is on', () => {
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
  })

  it('sign-in shows the password form when password_login=true is requested', () => {
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in?password_login=true')

    expect(screen.getByLabelText('Username or Email')).toBeTruthy()
  })

  it('sign-in falls back to the OIDC button when a requested redirect fails to start', async () => {
    mocks.createOAuthFlow.mockRejectedValue(new Error('flow unavailable'))
    renderPage(<SignIn />, oidcOnlyStatus, '/sign-in?auto_oidc=true')

    expect(screen.getByRole('status').textContent).toContain(
      'Redirecting to OIDC login...'
    )
    expect(
      await screen.findByRole('button', { name: 'Continue with Casdoor' })
    ).toBeTruthy()
    expect(mocks.createOAuthFlow).toHaveBeenCalledTimes(1)
    expect(screen.queryByRole('button', { name: 'Cancel' })).toBeNull()
  })

  it('sign-up shows only the OIDC button without sign-in link, terms or consent', () => {
    renderPage(<SignUp />, oidcOnlyStatus, '/sign-up')

    expect(
      screen.getByRole('button', { name: 'Continue with Casdoor' })
    ).toBeTruthy()
    expect(screen.queryByRole('link', { name: 'Sign in' })).toBeNull()
    expect(screen.queryByText('User Agreement')).toBeNull()
    expect(screen.queryByRole('checkbox')).toBeNull()
  })

  it('starting OIDC from the button begins a login flow', async () => {
    mocks.createOAuthFlow.mockRejectedValue(new Error('flow unavailable'))
    renderPage(<SignUp />, oidcOnlyStatus, '/sign-up')

    await userEvent.click(
      screen.getByRole('button', { name: 'Continue with Casdoor' })
    )

    expect(mocks.createOAuthFlow).toHaveBeenCalledWith('oidc', 'login')
  })
})
