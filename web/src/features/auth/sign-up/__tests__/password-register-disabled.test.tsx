import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { SystemStatus } from '../../types'
import { SignUpForm } from '../components/sign-up-form'

const mocks = vi.hoisted(() => ({ status: null as SystemStatus | null }))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: mocks.status }),
}))

function renderForm(status: SystemStatus) {
  mocks.status = status
  render(
    <QueryClientProvider client={new QueryClient()}>
      <SignUpForm />
    </QueryClientProvider>
  )
}

describe('SignUpForm when password registration is disabled', () => {
  afterEach(() => {
    mocks.status = null
  })

  it('shows only the third-party provider buttons without password fields or divider', () => {
    renderForm({
      password_register_enabled: false,
      oidc_enabled: true,
      oidc_authorization_endpoint: 'https://idp.example.com/auth',
      oidc_client_id: 'client',
    } as SystemStatus)

    expect(
      screen.getByRole('button', { name: 'Continue with OIDC' })
    ).toBeTruthy()
    expect(screen.queryByRole('button', { name: 'Create account' })).toBeNull()
    expect(screen.queryByText('Or continue with')).toBeNull()
    expect(screen.queryByPlaceholderText('Enter your username')).toBeNull()
  })

  it('keeps the password form when password registration is enabled', () => {
    renderForm({
      password_register_enabled: true,
      oidc_enabled: true,
      oidc_authorization_endpoint: 'https://idp.example.com/auth',
      oidc_client_id: 'client',
    } as SystemStatus)

    expect(screen.getByRole('button', { name: 'Create account' })).toBeTruthy()
    expect(screen.getByText('Or continue with')).toBeTruthy()
  })
})
