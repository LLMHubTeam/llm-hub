import { render, screen } from '@testing-library/react'
import { vi, expect, it } from 'vitest'

import { AuthenticatedLayout } from '../components/authenticated-layout'

vi.mock('@/components/page-transition', () => ({
  AnimatedOutlet: () => <div>Outlet</div>,
}))

vi.mock('@/components/skip-to-main', () => ({
  SkipToMain: () => <a href='#main'>Skip</a>,
}))

vi.mock('@/components/ui/sidebar', () => ({
  SidebarProvider: ({ children }: { children: React.ReactNode }) => (
    <div data-testid='sidebar-provider'>{children}</div>
  ),
  SidebarInset: ({
    children,
    className,
  }: {
    children: React.ReactNode
    className?: string
  }) => (
    <main data-testid='sidebar-inset' className={className}>
      {children}
    </main>
  ),
}))

vi.mock('@/context/layout-provider', () => ({
  LayoutProvider: ({ children }: { children: React.ReactNode }) => children,
}))

vi.mock('@/context/search-provider', () => ({
  SearchProvider: ({ children }: { children: React.ReactNode }) => children,
}))

vi.mock('@/lib/cookies', () => ({ getCookie: () => undefined }))
vi.mock('../components/app-header', () => ({
  AppHeader: () => <header>Command bar</header>,
}))
vi.mock('../components/app-sidebar', () => ({
  AppSidebar: () => <aside>Workspace navigation</aside>,
}))

it('keeps navigation full-height beside the command workspace', () => {
  render(
    <AuthenticatedLayout>
      <section>Dashboard content</section>
    </AuthenticatedLayout>
  )

  const navigation = screen.getByText('Workspace navigation')
  const workspace = screen.getByTestId('sidebar-inset')

  expect(navigation.compareDocumentPosition(workspace)).toBe(
    Node.DOCUMENT_POSITION_FOLLOWING
  )
  expect(workspace).toHaveClass('h-svh', 'overflow-hidden')
  expect(workspace).toHaveClass('md:peer-data-[variant=inset]:mt-0')
  expect(screen.getByText('Command bar')).toBeVisible()
  expect(screen.getByText('Dashboard content')).toBeVisible()
})
