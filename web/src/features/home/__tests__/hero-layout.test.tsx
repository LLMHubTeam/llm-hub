import { render, screen } from '@testing-library/react'
import { vi, expect, it } from 'vitest'

import { CTA } from '../components/sections/cta'
import { Features } from '../components/sections/features'
import { Hero } from '../components/sections/hero'
import { HowItWorks } from '../components/sections/how-it-works'
import { ModelMarketplace } from '../components/sections/model-marketplace'
import { Pricing } from '../components/sections/pricing'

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
    'GPT-6 Astra',
    'Claude Fable 5.1',
    'Gemini 3.8 Flash',
    'DeepSeek V4.1 Flash',
    'Qwen3.8 Max',
    'Doubao Seed 2.1',
  ]) {
    expect(screen.getByText(model)).toBeVisible()
  }
  expect(screen.queryByText('Grok 4')).not.toBeInTheDocument()
  expect(
    screen.getByRole('heading', { name: /Every model.*One reliable API/i })
  ).toHaveClass('text-[clamp(2.75rem,6vw,5.5rem)]')
  expect(
    screen.getByRole('heading', { name: /Every model.*One reliable API/i })
      .parentElement?.parentElement
  ).toHaveClass('justify-start', 'gap-20')
  expect(container.firstElementChild).not.toHaveClass('bg-background')
  expect(container.firstElementChild).not.toHaveClass('min-h-svh')
  expect(
    container.querySelector('[style*="background-size: 72px"]')
  ).not.toBeInTheDocument()
  expect(screen.queryByText('gateway.live / routes')).not.toBeInTheDocument()
  expect(
    screen.queryByText('POST /v1/chat/completions')
  ).not.toBeInTheDocument()
  expect(screen.getByTestId('model-routing-panel')).toHaveClass(
    'bg-card',
    'text-card-foreground',
    'self-start'
  )
  expect(screen.getByTestId('model-routing-panel').className).not.toContain(
    'min-h-'
  )
})

it('uses the updated curated model lineup without Grok 4', () => {
  render(<ModelMarketplace />)

  for (const model of [
    'GPT-6 Astra',
    'Claude Fable 5.1',
    'Gemini 3.8 Flash',
    'DeepSeek V4.1 Flash',
    'Qwen3.8 Max',
    'Doubao-Seed-2.1 Pro',
  ]) {
    expect(screen.getByText(model)).toBeInTheDocument()
  }
  expect(screen.queryByText('Grok 4')).not.toBeInTheDocument()
})

it('keeps the supporting section headlines at the reduced display size', () => {
  render(
    <>
      <ModelMarketplace />
      <Features />
      <HowItWorks />
      <Pricing />
      <CTA />
    </>
  )

  for (const heading of [
    /Choose the model.*Keep the interface/i,
    /Infrastructure for every model.*Control it from one place/i,
    /From account to first request in minutes/i,
    /One balance.*Clear usage-based pricing/i,
    /Ship with the world's leading AI models/i,
  ]) {
    expect(screen.getByRole('heading', { name: heading })).toHaveClass(
      'text-3xl',
      'md:text-5xl'
    )
  }
  expect(
    screen
      .getByRole('heading', {
        name: /Ship with the world's leading AI models/i,
      })
      .closest('.bg-card')
  ).toHaveClass('bg-card', 'text-foreground')
  expect(
    screen
      .getByRole('heading', { name: /One balance.*Clear usage-based pricing/i })
      .closest('section')
  ).toHaveClass('bg-[var(--brand-dark)]')
})
