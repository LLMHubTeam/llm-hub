import { render, screen } from '@testing-library/react'
import { vi, expect, it } from 'vitest'

import { AuthLayout } from './auth-layout'

vi.mock('@tanstack/react-router', () => ({
  Link: ({ children, ...props }: React.ComponentProps<'a'>) => (
    <a {...props}>{children}</a>
  ),
}))

vi.mock('@/hooks/use-system-config', () => ({
  useSystemConfig: () => ({
    systemName: 'LLM Hub',
    logo: '/logo.svg',
    loading: false,
  }),
}))

it('separates product context from the authentication workspace', () => {
  const { container } = render(
    <AuthLayout>
      <form aria-label='Sign in form' />
    </AuthLayout>
  )

  expect(screen.getByRole('heading', { name: /One Key/i })).toBeVisible()
  expect(screen.getByRole('form', { name: 'Sign in form' })).toBeVisible()
  expect(container.querySelector('aside')).toBeInTheDocument()
  expect(container.querySelector('main')).toHaveClass('min-h-svh')
})
