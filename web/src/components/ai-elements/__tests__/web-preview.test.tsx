import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'

import { WebPreview, WebPreviewBody } from '../web-preview'

it('runs preview scripts without granting access to the parent origin', () => {
  render(
    <WebPreview defaultUrl='/preview'>
      <WebPreviewBody />
    </WebPreview>
  )

  const frame = screen.getByTitle('Preview')
  expect(frame).toHaveAttribute('src', '/preview')
  const permissions = frame.getAttribute('sandbox')?.split(' ')
  expect(permissions).toContain('allow-scripts')
  expect(permissions).not.toContain('allow-same-origin')
})
