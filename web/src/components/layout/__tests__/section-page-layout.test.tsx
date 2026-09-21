import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'

import { SectionPageLayout } from '../components/section-page-layout'

function renderLayout(fixedContent: boolean) {
  render(
    <SectionPageLayout fixedContent={fixedContent}>
      <SectionPageLayout.Title>Models</SectionPageLayout.Title>
      <SectionPageLayout.Actions>
        <button type='button'>Create</button>
      </SectionPageLayout.Actions>
      <SectionPageLayout.Content>
        <div>Page content</div>
      </SectionPageLayout.Content>
    </SectionPageLayout>
  )
}

it('keeps fixed workspaces clipped while preserving their title and actions', () => {
  renderLayout(true)

  expect(screen.getByRole('heading', { name: 'Models' })).toBeVisible()
  expect(screen.getByRole('button', { name: 'Create' })).toBeVisible()
  expect(screen.getByText('Page content').parentElement).toHaveClass(
    'overflow-hidden'
  )
})

it('lets standard pages scroll their content region', () => {
  renderLayout(false)

  expect(screen.getByText('Page content').parentElement).toHaveClass(
    'overflow-auto'
  )
})
