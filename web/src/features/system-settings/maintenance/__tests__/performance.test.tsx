import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, waitFor, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { expect, test, vi } from 'vitest'

import { api } from '@/lib/api'

import { PerformanceSection } from '../performance-section'

test('clearing inactive files refreshes stats without saving pending cache settings', async () => {
  const user = userEvent.setup()
  const get = vi
    .spyOn(api, 'get')
    .mockResolvedValue({ data: { success: true, data: {} } })
  const post = vi
    .spyOn(api, 'post')
    .mockResolvedValue({ data: { success: true } })
  const put = vi.spyOn(api, 'put')
  render(
    <QueryClientProvider client={new QueryClient()}>
      <PerformanceSection
        defaultValues={{
          'performance_setting.disk_cache_enabled': false,
          'performance_setting.disk_cache_threshold_mb': 10,
          'performance_setting.disk_cache_max_size_mb': 100,
          'performance_setting.disk_cache_path': '',
          'performance_setting.monitor_enabled': false,
          'performance_setting.monitor_cpu_threshold': 80,
          'performance_setting.monitor_memory_threshold': 80,
          'performance_setting.monitor_disk_threshold': 80,
        }}
      />
    </QueryClientProvider>
  )
  const size = screen.getByRole('spinbutton', {
    name: 'Max Disk Cache Size (MB)',
  })
  expect(size).toBeDisabled()
  await user.click(screen.getByRole('switch', { name: 'Enable Disk Cache' }))
  expect(size).toBeEnabled()
  await user.click(
    screen.getByRole('button', { name: 'Clean up inactive cache' })
  )
  expect(post).not.toHaveBeenCalled()
  get.mockClear()
  await user.click(
    within(await screen.findByRole('alertdialog')).getByRole('button', {
      name: 'Confirm',
    })
  )
  expect(post).toHaveBeenCalledExactlyOnceWith(
    '/api/performance/disk_cache/clear'
  )
  await waitFor(() =>
    expect(get).toHaveBeenCalledWith('/api/performance/stats')
  )
  expect(put).not.toHaveBeenCalled()
  expect(size).toBeEnabled()
})
