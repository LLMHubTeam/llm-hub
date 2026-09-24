import { render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { Pricing } from '../index'

vi.mock('@/components/layout', () => ({
  PublicLayout: ({ children }: { children: React.ReactNode }) => children,
}))

vi.mock('@/components/page-transition', () => ({
  PageTransition: ({ children }: { children: React.ReactNode }) => children,
}))

vi.mock('../components', () => ({
  LoadingSkeleton: () => null,
  EmptyState: () => null,
  SearchBar: () => <input aria-label='Search models' />,
  PricingTable: () => null,
  PricingSidebar: () => null,
  PricingToolbar: () => null,
  ModelCardGrid: () => null,
  ModelDetailsDrawer: () => null,
}))

vi.mock('../hooks/use-pricing-data', () => ({
  usePricingData: () => ({ models: [], vendors: [], isLoading: false }),
}))

vi.mock('../hooks/use-filters', () => ({
  useFilters: () => ({
    filteredModels: [],
    clearFilters: vi.fn(),
    clearSearch: vi.fn(),
  }),
}))

it('keeps the model marketplace introduction compact and light below public navigation', () => {
  render(<Pricing />)

  const heading = screen.getByRole('heading', { name: 'Model Square' })
  const banner = heading.closest('header')
  expect(banner).toHaveClass('bg-background', 'text-foreground')
  expect(heading).toHaveClass('text-[clamp(3rem,5vw,5.5rem)]')
  expect(heading.parentElement?.parentElement).toHaveClass('min-h-56')
})
