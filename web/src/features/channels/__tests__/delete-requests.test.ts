import { afterEach, expect, it } from 'vitest'

import { api } from '@/lib/api'

import {
  deleteChannel,
  deleteDisabledChannels,
  deleteOllamaModel,
} from '../api'

const originalAdapter = api.defaults.adapter

afterEach(() => {
  api.defaults.adapter = originalAdapter
})

it('uses distinct POST actions and sends only the Ollama parameters as JSON', async () => {
  const requests: unknown[] = []
  api.defaults.adapter = async (config) => {
    requests.push([config.method, config.url, config.data])
    return {
      config,
      data: { success: true },
      headers: {},
      status: 200,
      statusText: 'OK',
    }
  }

  const params = { channel_id: 42, model_name: 'example' }
  await deleteChannel(42)
  await deleteDisabledChannels()
  await deleteOllamaModel(params)

  expect(requests).toEqual([
    ['post', '/api/channel/42/actions/delete', undefined],
    ['post', '/api/channel/disabled/clear', undefined],
    ['post', '/api/channel/ollama/delete', JSON.stringify(params)],
  ])
})
