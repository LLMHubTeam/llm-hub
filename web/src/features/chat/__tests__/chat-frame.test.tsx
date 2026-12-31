import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen } from '@testing-library/react'
import { expect, it } from 'vitest'

import { STATUS_QUERY_KEY } from '@/lib/status-query'
import { Route } from '@/routes/_authenticated/chat/$chatId'

it.each([
  { url: `${window.location.origin}/chat-client`, external: false },
  { url: 'https://chat.example.org/', external: true },
])(
  'sandboxes a web chat at $url and preserves its origin only for external clients',
  async ({ url, external }) => {
    const client = new QueryClient()
    client.setQueryData(STATUS_QUERY_KEY, { chats: [{ Client: url }] })
    const root = createRootRoute()
    const chat = createRoute({
      getParentRoute: () => root,
      path: '/chat/$chatId',
      component: Route.options.component,
    })
    const router = createRouter({
      routeTree: root.addChildren([chat]),
      history: createMemoryHistory({ initialEntries: ['/chat/0'] }),
    })
    await router.load()
    render(
      <QueryClientProvider client={client}>
        <RouterProvider router={router} />
      </QueryClientProvider>
    )

    const frame = await screen.findByTitle('Chat preset: Client')
    expect(frame).toHaveAttribute('src', url)
    const permissions = frame.getAttribute('sandbox')?.split(' ')
    expect(permissions).toContain('allow-scripts')
    expect(permissions).not.toContain('allow-top-navigation')
    expect(permissions?.includes('allow-same-origin')).toBe(external)
  }
)
