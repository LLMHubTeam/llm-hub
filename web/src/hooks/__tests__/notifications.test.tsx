import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { act, cleanup, renderHook } from '@testing-library/react'
import { afterEach, expect, it } from 'vitest'

import { STATUS_QUERY_KEY } from '@/lib/status-query'
import { useNotificationStore } from '@/stores/notification-store'

import { useNotifications } from '../use-notifications'

const client = new QueryClient()

afterEach(() => {
  cleanup()
  client.clear()
  useNotificationStore.setState(useNotificationStore.getInitialState(), true)
  useNotificationStore.persist.clearStorage()
})

it('clears the unread badge immediately when switching from a read notice to Timeline', () => {
  client.setQueryData(['notice'], { success: true, data: 'Maintenance' })
  client.setQueryData(STATUS_QUERY_KEY, {
    announcements_enabled: true,
    announcements: [8, 7, 6, 5, 4].map((id) => ({ id })),
  })
  useNotificationStore.setState({
    lastReadNotice: 'Maintenance',
    readAnnouncementKeys: ['id:6', 'id:5', 'id:4'],
  })
  const { result } = renderHook(useNotifications, {
    wrapper: ({ children }) => (
      <QueryClientProvider client={client}>{children}</QueryClientProvider>
    ),
  })

  act(() => result.current.setPopoverOpen(true))
  expect(result.current.unreadCount).toBe(2)

  act(() => result.current.setActiveTab('announcements'))
  expect(result.current.unreadCount).toBe(0)
  expect(result.current.unreadAnnouncementsCount).toBe(0)
})
