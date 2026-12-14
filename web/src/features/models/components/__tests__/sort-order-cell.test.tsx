import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'

import { api } from '@/lib/api'

import { SortOrderCell } from '../sort-order-cell'

function renderCell() {
  render(
    <QueryClientProvider
      client={
        new QueryClient({ defaultOptions: { mutations: { retry: false } } })
      }
    >
      <SortOrderCell id={7} sortOrder={20} />
    </QueryClientProvider>
  )
  return screen.getByRole('spinbutton', { name: 'Sort Order' })
}

describe('SortOrderCell', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('saves a changed order when Enter is pressed', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: {} })
    const input = renderCell()

    await userEvent.clear(input)
    await userEvent.type(input, '30{Enter}')

    expect(put).toHaveBeenCalledWith('/api/models/?sort_order_only=true', {
      id: 7,
      sort_order: 30,
    })
  })

  it('does not save when the order is unchanged', async () => {
    const put = vi.spyOn(api, 'put').mockResolvedValue({ data: {} })
    const input = renderCell()

    await userEvent.click(input)
    await userEvent.keyboard('{Enter}')

    expect(put).not.toHaveBeenCalled()
  })

  it('restores the saved order when saving fails', async () => {
    vi.spyOn(api, 'put').mockRejectedValue(new Error('save failed'))
    const input = renderCell()

    await userEvent.clear(input)
    await userEvent.type(input, '30{Enter}')

    await waitFor(() => expect(input).toHaveValue(20))
  })
})
