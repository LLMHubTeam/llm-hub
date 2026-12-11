// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）SDK 调用示例测试] -- LLM Hub
import { describe, expect, test } from 'vitest'

import { buildSdkSample } from '../sdk-samples'

const ctx = {
  baseUrl: 'https://api.example.com/',
  model: 'claude-fable-5-2',
  greeting: 'Say "hi"',
}

describe('buildSdkSample', () => {
  test('OpenAI samples target the /v1 base URL without a doubled slash', () => {
    const code = buildSdkSample('openai', 'python', ctx)

    expect(code).toContain('base_url="https://api.example.com/v1",')
  })

  test('Anthropic and Gemini samples target the gateway root', () => {
    expect(buildSdkSample('anthropic', 'javascript', ctx)).toContain(
      'baseURL: "https://api.example.com",'
    )
    expect(buildSdkSample('gemini', 'python', ctx)).toContain(
      'base_url="https://api.example.com", api_version="v1beta",'
    )
  })

  test('model and greeting are emitted as escaped string literals', () => {
    const code = buildSdkSample('gemini', 'javascript', ctx)

    expect(code).toContain('model: "claude-fable-5-2",')
    expect(code).toContain('contents: "Say \\"hi\\"",')
  })
})
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）SDK 调用示例测试] -- LLM Hub
