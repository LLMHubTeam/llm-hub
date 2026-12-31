import { render, screen } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'

import { DatabaseStep } from '../database-step'

afterEach(() => {
  vi.unstubAllGlobals()
})

it('shows SQLite persistence advice without exposing a client-side data directory', () => {
  const dataDir = '/client/private-data'
  vi.stubGlobal('electron', { isElectron: true, dataDir })

  render(
    <DatabaseStep
      status={{ status: false, root_init: false, database_type: 'sqlite' }}
    />
  )

  const alert = screen.getByRole('alert')
  expect(alert).toHaveTextContent('Persist your data file')
  expect(alert).toHaveTextContent('persistent storage')
  expect(alert).not.toHaveTextContent(dataDir)
})
