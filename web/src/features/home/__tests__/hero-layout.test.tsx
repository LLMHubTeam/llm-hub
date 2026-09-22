import { render, screen } from '@testing-library/react'
import { vi, expect, it } from 'vitest'

import { Hero } from '../components/sections/hero'

vi.mock('@tanstack/react-router', () => ({
  Link: ({
    children,
    to,
    ...props
  }: React.ComponentProps<'a'> & { to: string }) => (
    <a {...props} href={to}>
      {children}
    </a>
  ),
}))

vi.mock('@/hooks/use-status', () => ({
  useStatus: () => ({ status: { docs_link: '/docs' } }),
}))

it('presents the aggregation platform as an infrastructure routing workspace', () => {
  const { container } = render(<Hero />)

  expect(
    screen.getByRole('heading', { name: /Every model.*One reliable API/i })
  ).toBeVisible()
  for (const model of [
    'GPT-5.6',
    'Claude Fable 5',
    'Gemini 3.1 Pro',
    'DeepSeek V4',
    'Qwen3.8 Max',
    'Grok 4',
    'Doubao Seed 2.1',
  ]) {
    expect(screen.getByText(model)).toBeVisible()
  }
  expect(container.firstElementChild).toHaveClass('bg-background', 'min-h-svh')
  expect(screen.getByText('gateway.live / routes').closest('div')).toBeVisible()
})
