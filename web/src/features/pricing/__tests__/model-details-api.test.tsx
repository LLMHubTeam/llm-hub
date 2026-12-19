import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { render, screen, within } from '@testing-library/react'
import type { ReactNode } from 'react'
import { describe, expect, it } from 'vitest'

import { ModelDetailsApi } from '../components/model-details-api'
import { buildSample, resolveEndpoints } from '../lib/endpoint-samples'
import { buildSupportedParameters } from '../lib/mock-stats'
import type { PricingModel, PricingRateLimit } from '../types'

function mockModel(overrides: Partial<PricingModel> = {}): PricingModel {
  return {
    id: 1,
    model_name: 'test-model',
    quota_type: 0,
    model_ratio: 1,
    completion_ratio: 1,
    enable_groups: ['default'],
    group_ratio: { default: 1 },
    ...overrides,
  }
}

function renderWithClient(ui: ReactNode) {
  const queryClient = new QueryClient({
    defaultOptions: { queries: { retry: false, gcTime: 0 } },
  })
  return render(
    <QueryClientProvider client={queryClient}>{ui}</QueryClientProvider>
  )
}

describe('resolveEndpoints', () => {
  it('resolves standard and custom endpoints, substituting model in path', () => {
    const model = mockModel({
      model_name: 'gpt-image-2',
      supported_endpoint_types: ['image-generation', 'image-edit', 'gemini'],
      custom_endpoints: {
        'image-generation': { path: '/v1/images/generations', method: 'POST' },
        'image-edit': { path: '/v1/images/edits', method: 'POST' },
      },
    })

    const endpointMap = {
      gemini: {
        path: '/v1beta/models/{model}:generateContent',
        method: 'POST',
      },
    }

    const endpoints = resolveEndpoints(model, endpointMap)
    expect(endpoints).toEqual([
      {
        type: 'image-generation',
        path: '/v1/images/generations',
        method: 'POST',
      },
      {
        type: 'image-edit',
        path: '/v1/images/edits',
        method: 'POST',
      },
      {
        type: 'gemini',
        path: '/v1beta/models/gpt-image-2:generateContent',
        method: 'POST',
      },
    ])
  })
})

describe('buildSample endpoint dispatch', () => {
  const baseCtx = {
    baseUrl: 'https://api.example.com',
    apiKeyEnv: 'LLM_HUB_API_KEY',
    modelName: 'gpt-image-2',
  }

  it('builds multipart/form-data for image-edit in curl', () => {
    const sample = buildSample('curl', 'image-edit', {
      ...baseCtx,
      endpointType: 'image-edit',
      endpointPath: '/v1/images/edits',
    })

    expect(sample).toContain('curl "https://api.example.com/v1/images/edits"')
    expect(sample).toContain('-F image="@input.png"')
    expect(sample).toContain('-F prompt=')
    expect(sample).not.toContain('messages')
    expect(sample).not.toContain('temperature')
  })

  it('builds client.images.edit for image-edit in python and typescript', () => {
    const pySample = buildSample('python', 'image-edit', {
      ...baseCtx,
      endpointType: 'image-edit',
      endpointPath: '/v1/images/edits',
    })
    expect(pySample).toContain('client.images.edit(')
    expect(pySample).toContain('open("input.png", "rb")')
    expect(pySample).not.toContain('chat.completions')

    const tsSample = buildSample('typescript', 'image-edit', {
      ...baseCtx,
      endpointType: 'image-edit',
      endpointPath: '/v1/images/edits',
    })
    expect(tsSample).toContain('client.images.edit(')
    expect(tsSample).toContain("fs.createReadStream('input.png')")
    expect(tsSample).not.toContain('chat.completions')
  })

  it('correctly matches custom endpoint with /v1/images/edits path via fallback', () => {
    const sample = buildSample('curl', 'custom-edit-type', {
      ...baseCtx,
      endpointType: 'custom-edit-type',
      endpointPath: '/v1/images/edits',
    })
    expect(sample).toContain('-F image="@input.png"')
    expect(sample).not.toContain('messages')
  })

  it('handles custom endpoint paths with trailing slashes or query strings', () => {
    const trailingSlashSample = buildSample('curl', 'custom-edit', {
      ...baseCtx,
      endpointType: 'custom-edit',
      endpointPath: '/v1/images/edits/',
    })
    expect(trailingSlashSample).toContain('-F image="@input.png"')

    const queryParamSample = buildSample('curl', 'custom-edit', {
      ...baseCtx,
      endpointType: 'custom-edit',
      endpointPath: '/v1/images/edits?v=1',
    })
    expect(queryParamSample).toContain('-F image="@input.png"')
  })

  it('builds image-generation sample for /v1/images/generations', () => {
    const sample = buildSample('curl', 'image-generation', {
      ...baseCtx,
      endpointType: 'image-generation',
      endpointPath: '/v1/images/generations',
    })
    expect(sample).toContain('/v1/images/generations')
    expect(sample).toContain('"prompt":')
    expect(sample).not.toContain('messages')
  })

  it('builds video generation sample for openai-video / /v1/videos', () => {
    const sample = buildSample('curl', 'openai-video', {
      ...baseCtx,
      modelName: 'doubao-seedance-2.5',
      endpointType: 'openai-video',
      endpointPath: '/v1/videos',
    })
    expect(sample).toContain('curl https://api.example.com/v1/videos')
    expect(sample).toContain('"prompt":')
    expect(sample).toContain('"model": "doubao-seedance-2.5"')
    expect(sample).not.toContain('TASK_ID=')
    expect(sample).not.toContain('messages')
  })

  it('handles case-insensitive gemini :generateContent path', () => {
    const sample = buildSample('curl', 'gemini-custom', {
      ...baseCtx,
      modelName: 'gemini-2.5-flash',
      endpointType: 'gemini-custom',
      endpointPath: '/v1beta/models/gemini-2.5-flash:generateContent',
    })
    expect(sample).toContain(':generateContent')
    expect(sample).toContain('"contents":')
    expect(sample).not.toContain('"messages":')
  })
})

describe('buildSupportedParameters', () => {
  it('returns video parameters for doubao-seedance-2.5 model', () => {
    const model = mockModel({
      model_name: 'doubao-seedance-2.5',
      supported_endpoint_types: ['openai-video'],
    })

    const params = buildSupportedParameters(model)
    const paramNames = params.map((p) => p.name)

    expect(paramNames).toContain('prompt')
    expect(paramNames).toContain('seconds')
    expect(paramNames).toContain('size')
    expect(paramNames).toContain('fps')
    expect(paramNames).toContain('aspect_ratio')
    expect(paramNames).not.toContain('temperature')
    expect(paramNames).not.toContain('max_tokens')
  })

  it('returns image edit parameters when active endpoint is image-edit', () => {
    const model = mockModel({
      model_name: 'gpt-image-2',
      supported_endpoint_types: ['image-generation', 'image-edit'],
    })

    const params = buildSupportedParameters(
      model,
      'image-edit',
      '/v1/images/edits'
    )
    const paramNames = params.map((p) => p.name)

    expect(paramNames).toContain('image')
    expect(paramNames).toContain('prompt')
    expect(paramNames).toContain('mask')
    expect(paramNames).toContain('size')
    expect(paramNames).toContain('n')
    expect(paramNames).toContain('response_format')
    expect(paramNames).not.toContain('temperature')
    expect(paramNames).not.toContain('max_tokens')
  })

  it('switches parameters when active endpoint changes to image-generation', () => {
    const model = mockModel({
      model_name: 'gpt-image-2',
      supported_endpoint_types: ['image-generation', 'image-edit'],
    })

    const params = buildSupportedParameters(
      model,
      'image-generation',
      '/v1/images/generations'
    )
    const paramNames = params.map((p) => p.name)

    expect(paramNames).toContain('prompt')
    expect(paramNames).toContain('size')
    expect(paramNames).toContain('quality')
    expect(paramNames).not.toContain('image')
  })

  it('infers video parameters for names matching seedance, vidu, hailuo, cogvideo', () => {
    for (const name of [
      'doubao-seedance-2.5',
      'vidu-v2',
      'minimax-hailuo-01',
      'cogvideox-5b',
      'wan-2.1-t2v-14b',
    ]) {
      const model = mockModel({ model_name: name })
      const params = buildSupportedParameters(model)
      const paramNames = params.map((p) => p.name)
      expect(paramNames).toContain('prompt')
      expect(paramNames).toContain('seconds')
      expect(paramNames).not.toContain('temperature')
    }
  })

  it('infers image generation parameters for seedream, dall-e, flux', () => {
    for (const name of [
      'doubao-seedream-1.0',
      'dall-e-3',
      'flux-dev',
      'midjourney-v6',
    ]) {
      const model = mockModel({ model_name: name })
      const params = buildSupportedParameters(model)
      const paramNames = params.map((p) => p.name)
      expect(paramNames).toContain('prompt')
      expect(paramNames).toContain('size')
      expect(paramNames).toContain('quality')
      expect(paramNames).not.toContain('temperature')
      expect(paramNames).not.toContain('seconds')
    }
  })
})

describe('ModelDetailsApi component integration', () => {
  it('renders image-edit code sample and parameters when active endpoint is image-edit with trailing slash', () => {
    const model = mockModel({
      model_name: 'gpt-image-2',
      supported_endpoint_types: ['image-edit'],
      custom_endpoints: {
        'image-edit': { path: '/v1/images/edits/', method: 'POST' },
      },
    })

    const { container } = renderWithClient(
      <ModelDetailsApi model={model} endpointMap={{}} />
    )

    // Verify code block contains image edit payload
    expect(container.textContent).toContain('-F image="@input.png"')
    expect(container.textContent).not.toContain('messages')
    expect(container.textContent).not.toContain('temperature')

    // Verify parameters table shows image and prompt, not temperature
    expect(screen.getByText('image')).toBeInTheDocument()
    expect(screen.queryByText('temperature')).not.toBeInTheDocument()
  })
})

describe('ModelDetailsApi rate limits', () => {
  const rateLimit: PricingRateLimit = {
    enabled: true,
    duration_minutes: 1,
    groups: {
      default: { total: 0, success: 1000 },
      Flex: { total: 60, success: 30 },
      edu_8: { total: 120, success: 120 },
      auto: { total: 0, success: 1000 },
    },
  }

  function rateLimitRows() {
    const section = screen.getByText('Rate limits').closest('section')
    if (!section) throw new Error('rate limits section not rendered')
    return within(section).getAllByRole('row').slice(1)
  }

  it('shows the max requests per period of the model groups when rate limiting is enabled', () => {
    const model = mockModel({ enable_groups: ['Flex', 'default'] })

    renderWithClient(
      <ModelDetailsApi model={model} endpointMap={{}} rateLimit={rateLimit} />
    )

    expect(rateLimitRows().map((row) => row.textContent)).toEqual([
      'defaultUnlimited',
      'Flex60',
    ])
  })

  it('hides the rate limits section when rate limiting is disabled', () => {
    const model = mockModel({ enable_groups: ['Flex'] })

    renderWithClient(
      <ModelDetailsApi
        model={model}
        endpointMap={{}}
        rateLimit={{ ...rateLimit, enabled: false }}
      />
    )

    expect(screen.queryByText('Rate limits')).not.toBeInTheDocument()
  })

  it('lists every limited group except auto for a model open to all groups', () => {
    const model = mockModel({ enable_groups: ['all'] })

    renderWithClient(
      <ModelDetailsApi model={model} endpointMap={{}} rateLimit={rateLimit} />
    )

    const groups = rateLimitRows().map((row) => row.firstChild?.textContent)
    expect(groups).toEqual(['default', 'edu_8', 'Flex'])
  })
})
