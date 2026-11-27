import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'

import type { SystemStatus } from '../../types'
import { ForgotPassword } from '../index'

const mocks = vi.hoisted(() => ({ status: null as SystemStatus | null }))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: mocks.status }),
}))
vi.mock('@tanstack/react-router', () => ({
  Link: (props: { children: React.ReactNode }) => (
    <a href='/'>{props.children}</a>
  ),
}))
vi.mock('../components/forgot-password-form', () => ({
  ForgotPasswordForm: () => null,
}))
vi.mock('../../auth-layout', () => ({
  AuthLayout: (props: { children: React.ReactNode }) => (
    <div>{props.children}</div>
  ),
}))

describe('ForgotPassword sign-up link', () => {
  afterEach(() => {
    mocks.status = null
  })

  it.each([
    ['registration is disabled', { register_enabled: false }, false],
    ['self-use mode is on', { self_use_mode_enabled: true }, false],
    ['registration is open', { register_enabled: true }, true],
  ])('when %s, link visible is %s', (_name, status, visible) => {
    mocks.status = status as SystemStatus
    render(<ForgotPassword />)

    expect(screen.queryByRole('link', { name: 'Sign up' }) !== null).toBe(
      visible
    )
  })
})
