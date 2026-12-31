import { fireEvent, render, screen } from '@testing-library/react'
import { expect, it, vi } from 'vitest'

import { HeroTerminalDemo } from '../hero-terminal-demo'

it('switches examples without submitting an enclosing form', async () => {
  const onSubmit = vi.fn((event: React.FormEvent) => event.preventDefault())
  render(
    <form onSubmit={onSubmit}>
      <HeroTerminalDemo />
    </form>
  )

  fireEvent.click(screen.getByRole('button', { name: 'Claude' }))

  expect(onSubmit).not.toHaveBeenCalled()
  expect(await screen.findByText('/v1/messages')).toBeVisible()
  expect(
    screen.getByText('Claude message routed.', { exact: false })
  ).toBeVisible()
})
