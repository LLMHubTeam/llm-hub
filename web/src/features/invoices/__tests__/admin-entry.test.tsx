import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { cleanup, renderHook } from '@testing-library/react'
import type { ReactNode } from 'react'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'

import { useSidebarData } from '@/hooks/use-sidebar-data'
import { ROLE } from '@/lib/roles'
import { useAuthStore } from '@/stores/auth-store'

beforeEach(() => {
  vi.stubGlobal('localStorage', {
    getItem: () => null,
    setItem: () => undefined,
    removeItem: () => undefined,
  })
})

afterEach(() => {
  cleanup()
  vi.unstubAllGlobals()
  useAuthStore.getState().auth.reset()
})

function groupItemUrls(
  groupId: string,
  options: {
    invoiceEnabled: boolean
    /** Invoicing has been turned on at some point. */
    invoiceReviewEnabled?: boolean
    role: number
    canReadInvoices: boolean
  }
): string[] {
  const client = new QueryClient({
    defaultOptions: { queries: { retry: false } },
  })
  client.setQueryData(['status'], {
    invoice_enabled: options.invoiceEnabled,
    invoice_review_enabled:
      options.invoiceReviewEnabled ?? options.invoiceEnabled,
  })
  useAuthStore.getState().auth.setUser({
    id: 1,
    username: 'admin',
    role: options.role,
    permissions: {
      admin_permissions: { invoice: { read: options.canReadInvoices } },
    },
  })
  function Wrapper(props: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        {props.children}
      </QueryClientProvider>
    )
  }
  const result = renderHook(() => useSidebarData(), { wrapper: Wrapper })
  const group = result.result.current.navGroups.find(
    (navGroup) => navGroup.id === groupId
  )
  return (group?.items ?? []).map((item) => String(item.url ?? ''))
}

function adminItemUrls(options: Parameters<typeof groupItemUrls>[1]) {
  return groupItemUrls('admin', options)
}

function itemTitle(groupId: string, url: string): string | undefined {
  const client = new QueryClient()
  client.setQueryData(['status'], {
    invoice_enabled: true,
    invoice_review_enabled: true,
  })
  useAuthStore.getState().auth.setUser({
    id: 1,
    username: 'root',
    role: ROLE.SUPER_ADMIN,
  })
  function Wrapper(props: { children: ReactNode }) {
    return (
      <QueryClientProvider client={client}>
        {props.children}
      </QueryClientProvider>
    )
  }
  const result = renderHook(() => useSidebarData(), { wrapper: Wrapper })
  const group = result.result.current.navGroups.find(
    (navGroup) => navGroup.id === groupId
  )
  return group?.items.find((item) => item.url === url)?.title
}

describe('invoice sidebar labels', () => {
  it('tells the personal entry and the admin entry apart', () => {
    expect(itemTitle('personal', '/wallet/invoices')).toBe('Invoices')
    expect(itemTitle('admin', '/invoices')).toBe('Invoice management')
  })
})

describe('invoice sidebar entry for users', () => {
  it('sits right below Wallet while invoicing is on', () => {
    expect(
      groupItemUrls('personal', {
        invoiceEnabled: true,
        role: ROLE.USER,
        canReadInvoices: false,
      })
    ).toEqual(['/wallet', '/wallet/invoices', '/profile', '/security'])
  })

  it('hides while invoicing is off', () => {
    expect(
      groupItemUrls('personal', {
        invoiceEnabled: false,
        invoiceReviewEnabled: true,
        role: ROLE.USER,
        canReadInvoices: false,
      })
    ).not.toContain('/wallet/invoices')
  })
})

describe('invoice review sidebar entry', () => {
  it('shows for an administrator allowed to read invoices', () => {
    expect(
      adminItemUrls({
        invoiceEnabled: true,
        role: ROLE.ADMIN,
        canReadInvoices: true,
      })
    ).toContain('/invoices')
  })

  it('shows for root without an explicit grant', () => {
    expect(
      adminItemUrls({
        invoiceEnabled: true,
        role: ROLE.SUPER_ADMIN,
        canReadInvoices: false,
      })
    ).toContain('/invoices')
  })

  it('hides for an administrator without the invoice read permission', () => {
    expect(
      adminItemUrls({
        invoiceEnabled: true,
        role: ROLE.ADMIN,
        canReadInvoices: false,
      })
    ).not.toContain('/invoices')
  })

  it('stays while invoicing is turned off, so pending requests can be handled', () => {
    expect(
      adminItemUrls({
        invoiceEnabled: false,
        invoiceReviewEnabled: true,
        role: ROLE.ADMIN,
        canReadInvoices: true,
      })
    ).toContain('/invoices')
  })

  it('hides on a site that has never turned invoicing on', () => {
    expect(
      adminItemUrls({
        invoiceEnabled: false,
        role: ROLE.ADMIN,
        canReadInvoices: true,
      })
    ).not.toContain('/invoices')
  })
})
