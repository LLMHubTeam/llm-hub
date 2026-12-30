import { afterEach, expect, it } from 'vitest'

import { api } from '@/lib/api'

import { deleteInvoiceTitle } from '../api'

const originalAdapter = api.defaults.adapter

afterEach(() => {
  api.defaults.adapter = originalAdapter
})

it('deletes a title with POST so CDNs that reject DELETE still forward it', async () => {
  const requests: unknown[] = []
  api.defaults.adapter = async (config) => {
    requests.push([config.method, config.url])
    return {
      config,
      data: { success: true },
      headers: {},
      status: 200,
      statusText: 'OK',
    }
  }

  await deleteInvoiceTitle(7)

  expect(requests).toEqual([['post', '/api/invoice/titles/7/delete']])
})
