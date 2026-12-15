import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import {
  createMemoryHistory,
  createRootRoute,
  createRouter,
  RouterProvider,
} from '@tanstack/react-router'
import { render, screen, within } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, expect, test, vi } from 'vitest'

import { getPricing } from '@/features/pricing/api'
import { STATUS_QUERY_KEY } from '@/lib/status-query'

import { ModelFamilyPage } from '..'
import type { FamilyPath } from '../families'

vi.mock('@/lib/lobe-icon', () => ({ getLobeIcon: () => null }))
vi.mock('@/features/pricing/api', () => ({ getPricing: vi.fn() }))
vi.mock('@/components/layout', () => ({
  PublicLayout: ({ children }: { children: ReactNode }) => children,
}))
vi.mock('@/components/layout/components/footer', () => ({ Footer: () => null }))

beforeEach(() => {
  vi.spyOn(window, 'scrollTo').mockImplementation(() => {})
})
afterEach(() => {
  vi.restoreAllMocks()
  vi.resetAllMocks()
})

type Model = {
  model_name: string
  sort_order?: number
}
function catalog(models: Model[]) {
  return {
    success: true,
    vendors: [],
    group_ratio: { default: 1 },
    usable_group: {},
    supported_endpoint: {},
    auto_groups: [],
    data: models.map((model, id) => ({
      id,
      quota_type: 0,
      model_ratio: 1,
      completion_ratio: 1,
      enable_groups: ['default'],
      ...model,
    })),
  }
}
function showFamily(
  path: FamilyPath,
  models?: Model[],
  status: Record<string, unknown> = {}
) {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: Infinity } },
  })
  client.setQueryData(STATUS_QUERY_KEY, {
    docs_link: 'https://docs.llmhub.com.cn/',
    register_enabled: true,
    ...status,
  })
  if (models) client.setQueryData(['pricing'], catalog(models))
  const router = createRouter({
    history: createMemoryHistory(),
    routeTree: createRootRoute({
      component: () => <ModelFamilyPage path={path} />,
    }),
  })
  render(
    <QueryClientProvider client={client}>
      <RouterProvider router={router} />
    </QueryClientProvider>
  )
}

test('previews four models in catalog order with prices and links to the family and model details', async () => {
  showFamily('/gpt-api', [
    { model_name: 'claude-chat' },
    { model_name: 'gpt-other' },
    { model_name: 'gpt-c', sort_order: 3 },
    { model_name: 'gpt-d', sort_order: 4 },
    { model_name: 'gpt-b', sort_order: 2 },
    { model_name: 'gpt-a', sort_order: 1 },
  ])
  const rows = within(await screen.findByRole('list')).getAllByRole('link')
  expect(rows.map((row) => row.getAttribute('href'))).toEqual([
    '/pricing/gpt-a',
    '/pricing/gpt-b',
    '/pricing/gpt-c',
    '/pricing/gpt-d',
  ])
  expect(rows[0]).toHaveTextContent(/Input.*\d.*Output.*\d/)
  expect(
    screen.getByRole('link', { name: 'See full pricing' })
  ).toHaveAttribute('href', '/pricing?search=gpt')
  expect(screen.getByRole('link', { name: 'Create account' })).toHaveAttribute(
    'href',
    '/sign-up'
  )
})

test.each([
  ['/claude-api', '395160190e0'],
  ['/gpt-api', '395160172e0'],
  ['/gemini-api', '395160191e0'],
] as const)(
  'links %s and both CLI guides to the corresponding Apifox pages',
  async (path, doc) => {
    showFamily(path, [])
    const nav = within(await screen.findByRole('navigation'))
    expect(nav.getByRole('link', { name: 'Claude Code' })).toHaveAttribute(
      'href',
      'https://docs.llmhub.com.cn/9794509m0'
    )
    expect(nav.getByRole('link', { name: 'Codex' })).toHaveAttribute(
      'href',
      'https://docs.llmhub.com.cn/9794513m0'
    )
    expect(
      screen.getAllByRole('link').map((link) => link.getAttribute('href'))
    ).toContain(`https://docs.llmhub.com.cn/${doc}`)
    expect(screen.getByText('No models available')).toBeInTheDocument()
  }
)

test.each([
  { enabled: true, requireAuth: true },
  { enabled: false, requireAuth: false },
])('hides cached prices when access is restricted by %o', async (pricing) => {
  showFamily('/gpt-api', [{ model_name: 'gpt-private' }], {
    HeaderNavModules: JSON.stringify({ pricing, docs: false }),
    register_enabled: false,
  })
  await screen.findByRole('heading', { name: 'GPT API' })
  expect(screen.queryByText('gpt-private')).toBeNull()
  expect(screen.queryByText('See full pricing')).toBeNull()
  expect(screen.queryByText('Create account')).toBeNull()
  expect(screen.queryByText('Codex')).toBeNull()
  expect(
    screen
      .getAllByRole('link')
      .every((link) => link.getAttribute('href')?.startsWith('/'))
  ).toBe(true)
  expect(getPricing).not.toHaveBeenCalled()
})

test('keeps custom documentation links and retries a failed catalog request', async () => {
  const user = userEvent.setup()
  const name = `gemini-${'long-version-'.repeat(8)}preview`
  vi.mocked(getPricing)
    .mockRejectedValueOnce(new Error('offline'))
    .mockResolvedValueOnce(catalog([{ model_name: name }]))
  showFamily('/gemini-api', undefined, {
    docs_link: 'https://example.org/help',
  })
  await user.click(await screen.findByRole('button', { name: 'Retry' }))
  expect(await screen.findByText(name)).toBeInTheDocument()
  expect(screen.queryByText('Claude Code')).toBeNull()
  expect(
    screen.getAllByRole('link').map((link) => link.getAttribute('href'))
  ).toContain('https://example.org/help')
})
