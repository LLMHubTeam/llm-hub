// [LLM Hub BEGIN: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
import { render, screen } from '@testing-library/react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import type { SystemStatus } from '../../types'
import { ForgotPassword } from '../index'

const mocks = vi.hoisted(() => ({
  status: null as SystemStatus | null,
  // Starting OIDC leaves the page through window.location, so the hook is the
  // browser boundary here; it resolves to whether the redirect started.
  startOIDC: vi.fn<() => Promise<boolean>>(),
}))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: mocks.status }),
}))
vi.mock('@tanstack/react-router', () => ({
  Link: (props: { children: React.ReactNode }) => (
    <a href='/'>{props.children}</a>
  ),
}))
vi.mock('../components/forgot-password-form', () => ({
  ForgotPasswordForm: () => <form aria-label='Reset password' />,
}))
vi.mock('../../auth-layout', () => ({
  AuthLayout: (props: { children: React.ReactNode }) => (
    <div>{props.children}</div>
  ),
}))
vi.mock('../../hooks/use-oauth-login', () => ({
  useOAuthLogin: () => ({
    handleOIDCLogin: mocks.startOIDC,
    handleOIDCSignup: mocks.startOIDC,
  }),
}))

const oidcOnlyStatus = {
  password_register_enabled: false,
  password_login_enabled: true,
  oidc_enabled: true,
  oidc_authorization_endpoint: 'https://idp.example.com/login/oauth/authorize',
  oidc_client_id: 'client',
} as SystemStatus

describe('ForgotPassword OIDC-only redirect', () => {
  beforeEach(() => {
    mocks.startOIDC.mockResolvedValue(true)
  })

  afterEach(() => {
    mocks.status = null
    mocks.startOIDC.mockReset()
    window.history.replaceState(null, '', '/')
  })

  it('starts the OIDC sign-in instead of showing the reset form when the site is OIDC only', async () => {
    mocks.status = oidcOnlyStatus
    window.history.replaceState(null, '', '/forgot-password')

    render(<ForgotPassword />)

    expect(await screen.findByRole('status')).toBeInTheDocument()
    expect(mocks.startOIDC).toHaveBeenCalledTimes(1)
    expect(
      screen.queryByRole('form', { name: 'Reset password' })
    ).not.toBeInTheDocument()
  })

  it('offers the OIDC button, not the reset form, when the redirect fails to start', async () => {
    mocks.status = oidcOnlyStatus
    mocks.startOIDC.mockResolvedValue(false)
    window.history.replaceState(null, '', '/forgot-password')

    render(<ForgotPassword />)

    expect(
      await screen.findByRole('button', { name: 'Continue with OIDC' })
    ).toBeInTheDocument()
    expect(
      screen.queryByRole('form', { name: 'Reset password' })
    ).not.toBeInTheDocument()
  })

  it('shows the reset form for local accounts when password_login=true is requested', () => {
    mocks.status = oidcOnlyStatus
    window.history.replaceState(
      null,
      '',
      '/forgot-password?password_login=true'
    )

    render(<ForgotPassword />)

    expect(
      screen.getByRole('form', { name: 'Reset password' })
    ).toBeInTheDocument()
    expect(mocks.startOIDC).not.toHaveBeenCalled()
  })

  it('shows the reset form without redirecting when OIDC is not configured', () => {
    mocks.status = { ...oidcOnlyStatus, oidc_enabled: false } as SystemStatus
    window.history.replaceState(null, '', '/forgot-password')

    render(<ForgotPassword />)

    expect(
      screen.getByRole('form', { name: 'Reset password' })
    ).toBeInTheDocument()
    expect(mocks.startOIDC).not.toHaveBeenCalled()
  })
})
// [LLM Hub END: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
