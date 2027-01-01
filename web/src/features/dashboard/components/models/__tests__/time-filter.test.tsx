import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'

import { DEFAULT_DASHBOARD_CHART_PREFERENCES } from '@/features/dashboard/constants'

import { ModelsFilter } from '../models-filter-dialog'

test('reversed dates disable applying the time range until a valid preset is chosen', async ({
  onTestFinished,
}) => {
  // jsdom has no Web Animations API for the scroll area in this dialog.
  const original = Object.getOwnPropertyDescriptor(
    HTMLElement.prototype,
    'getAnimations'
  )
  Object.defineProperty(HTMLElement.prototype, 'getAnimations', {
    configurable: true,
    value: () => [],
  })
  onTestFinished(() => {
    if (original) {
      Object.defineProperty(HTMLElement.prototype, 'getAnimations', original)
    } else Reflect.deleteProperty(HTMLElement.prototype, 'getAnimations')
  })
  const user = userEvent.setup()
  const apply = vi.fn()
  render(
    <ModelsFilter
      preferences={DEFAULT_DASHBOARD_CHART_PREFERENCES}
      currentFilters={{
        start_timestamp: new Date('2026-02-02'),
        end_timestamp: new Date('2026-02-01'),
      }}
      onReset={vi.fn()}
      onFilterChange={apply}
    />
  )
  await user.click(screen.getByRole('button', { name: 'Filter' }))
  const submit = await screen.findByRole('button', { name: 'Apply Filters' })
  expect(submit).toBeDisabled()
  expect(screen.getByRole('alert')).toHaveTextContent(
    'End time must be after start time'
  )
  const range = screen.getByRole('button', { name: '7 Days' })
  await user.click(range)
  expect(range).toHaveAttribute('aria-pressed', 'true')
  expect(submit).toBeEnabled()
  await user.click(submit)
  expect(apply).toHaveBeenCalledWith(
    expect.objectContaining({ time_granularity: 'day' })
  )
})
