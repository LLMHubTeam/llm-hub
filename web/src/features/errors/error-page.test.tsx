import { fireEvent, render, screen } from '@testing-library/react'
import { vi, expect, it } from 'vitest'

import { ErrorPage } from './error-page'

it('presents status context and recovery actions in one workspace', () => {
  const onBack = vi.fn()
  const onHome = vi.fn()

  render(
    <ErrorPage
      status={404}
      title='Page not found'
      description='The requested page does not exist.'
      onBack={onBack}
      onHome={onHome}
    />
  )

  expect(screen.getByText('404')).toBeVisible()
  expect(screen.getByRole('heading', { name: 'Page not found' })).toBeVisible()

  fireEvent.click(screen.getByRole('button', { name: 'Go Back' }))
  fireEvent.click(screen.getByRole('button', { name: 'Back to Home' }))

  expect(onBack).toHaveBeenCalledOnce()
  expect(onHome).toHaveBeenCalledOnce()
})
