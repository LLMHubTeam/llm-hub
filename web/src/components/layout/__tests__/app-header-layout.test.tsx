import { render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { AppHeader } from '../components/app-header'

vi.mock('../components/header', () => ({
  Header: ({ children }: { children: React.ReactNode }) => (
    <header>{children}</header>
  ),
}))

vi.mock('../components/top-nav', () => ({
  TopNav: () => <nav aria-label='Primary navigation' />,
}))

vi.mock('@/components/language-switcher', () => ({
  LanguageSwitcher: () => null,
}))

vi.mock('@/hooks/use-notifications', () => ({
  useNotifications: () => ({}),
}))

vi.mock('@/hooks/use-top-nav-links', () => ({
  useTopNavLinks: () => [],
}))

it('aligns the dashboard primary navigation with the public header on desktop', () => {
  render(
    <AppHeader
      showSearch={false}
      showNotifications={false}
      showConfigDrawer={false}
      showProfileDropdown={false}
    />
  )

  expect(
    screen.getByRole('navigation', { name: 'Primary navigation' }).parentElement
      ?.parentElement
  ).toHaveClass('justify-end')
})
