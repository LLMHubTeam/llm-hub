import { cleanup, render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, expect, test, vi } from 'vitest'

import { StatusCodeRiskDialog } from '../dialogs/status-code-risk-dialog'

afterEach(cleanup)

test('requires all four checks and the correct phrase for each high-risk retry confirmation', async () => {
  const user = userEvent.setup()
  const props = {
    onOpenChange: vi.fn(),
    detailItems: ['401 → 429'],
    onConfirm: vi.fn(),
  }
  const { rerender } = render(<StatusCodeRiskDialog open {...props} />)
  expect(screen.getByText('401 → 429')).toBeVisible()
  const confirm = screen.getByRole('button', {
    name: 'I confirm enabling high-risk retry',
  })
  const field = screen.getByRole('textbox', { name: 'Action confirmation' })
  const checks = screen.getAllByRole('checkbox')
  expect(checks).toHaveLength(4)
  for (const check of checks) await user.click(check)
  await user.type(field, 'incorrect')
  expect(confirm).toBeDisabled()
  await user.clear(field)
  await user.type(field, 'High-risk status code retry confirmation text')
  expect(confirm).toBeEnabled()
  await user.click(checks[0])
  expect(confirm).toBeDisabled()
  await user.click(checks[0])
  await user.click(confirm)
  expect(props.onConfirm).toHaveBeenCalledTimes(1)
  rerender(<StatusCodeRiskDialog open={false} {...props} />)
  rerender(<StatusCodeRiskDialog open {...props} />)
  expect(screen.getByRole('textbox')).toHaveValue('')
  expect(
    screen.getByRole('button', { name: 'I confirm enabling high-risk retry' })
  ).toBeDisabled()
  await user.click(screen.getByRole('button', { name: 'Cancel' }))
  expect(props.onOpenChange).toHaveBeenCalledWith(false, expect.anything())
  expect(props.onConfirm).toHaveBeenCalledTimes(1)
})
