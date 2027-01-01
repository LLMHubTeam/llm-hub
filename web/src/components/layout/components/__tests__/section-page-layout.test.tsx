import { cleanup, render, screen } from '@testing-library/react'
import { afterEach, expect, test } from 'vitest'

import { SectionPageLayout } from '../section-page-layout'

afterEach(cleanup)

test.each([
  { wrapActions: false, stackActionsOnMobile: false },
  { wrapActions: true, stackActionsOnMobile: false },
  { wrapActions: false, stackActionsOnMobile: true },
  { wrapActions: true, stackActionsOnMobile: true },
])(
  'the header respects wrapping=$wrapActions and mobile stacking=$stackActionsOnMobile',
  (options) => {
    render(
      <SectionPageLayout {...options}>
        <SectionPageLayout.Title>Channels</SectionPageLayout.Title>
        <SectionPageLayout.Actions>Create channel</SectionPageLayout.Actions>
      </SectionPageLayout>
    )

    const title = screen.getByRole('heading', {
      name: 'Channels',
    }).parentElement
    expect(title).toHaveClass(options.wrapActions ? 'flex-auto' : 'flex-1')
    if (options.stackActionsOnMobile) {
      expect(title).toHaveClass('max-sm:basis-full')
    } else {
      expect(title).not.toHaveClass('max-sm:basis-full')
    }
  }
)
