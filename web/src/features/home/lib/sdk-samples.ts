// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）SDK 调用示例] -- LLM Hub
export type SdkKey = 'openai' | 'anthropic' | 'gemini'
export type SampleLanguage = 'python' | 'javascript'

export const SDK_KEYS: SdkKey[] = ['openai', 'anthropic', 'gemini']
export const SAMPLE_LANGUAGES: SampleLanguage[] = ['python', 'javascript']

export const SDK_LABELS: Record<SdkKey, string> = {
  openai: 'OpenAI SDK',
  anthropic: 'Anthropic SDK',
  gemini: 'Gemini SDK',
}

export const SAMPLE_LANGUAGE_LABELS: Record<SampleLanguage, string> = {
  python: 'Python',
  javascript: 'JavaScript',
}

// Model each SDK sample calls; it does not follow the routing demo.
export const SDK_SAMPLE_MODELS: Record<SdkKey, string> = {
  openai: 'gpt-6.2-sol',
  anthropic: 'claude-sonnet-5-5',
  gemini: 'gemini-4-neon',
}

export interface SampleContext {
  /** Gateway origin without a trailing slash */
  baseUrl: string
  model: string
  /** User message, already localized */
  greeting: string
}

export function buildSdkSample(
  sdk: SdkKey,
  language: SampleLanguage,
  ctx: SampleContext
): string {
  const model = JSON.stringify(ctx.model)
  const greeting = JSON.stringify(ctx.greeting)
  const root = ctx.baseUrl.replace(/\/+$/, '')

  if (sdk === 'openai' && language === 'python') {
    return [
      '# pip install -U openai',
      'import os',
      'from openai import OpenAI',
      '',
      'client = OpenAI(',
      '    api_key=os.environ["LLMHUB_API_KEY"],',
      `    base_url="${root}/v1",`,
      ')',
      '',
      'result = client.chat.completions.create(',
      `    model=${model},`,
      `    messages=[{"role": "user", "content": ${greeting}}],`,
      ')',
      'print(result.choices[0].message.content)',
    ].join('\n')
  }

  if (sdk === 'openai') {
    return [
      '// npm install openai',
      'import OpenAI from "openai";',
      '',
      'const client = new OpenAI({',
      '  apiKey: process.env.LLMHUB_API_KEY,',
      `  baseURL: "${root}/v1",`,
      '});',
      '',
      'const result = await client.chat.completions.create({',
      `  model: ${model},`,
      `  messages: [{ role: "user", content: ${greeting} }],`,
      '});',
      'console.log(result.choices[0].message.content);',
    ].join('\n')
  }

  if (sdk === 'anthropic' && language === 'python') {
    return [
      '# pip install -U anthropic',
      'import os',
      'from anthropic import Anthropic',
      '',
      'client = Anthropic(',
      '    api_key=os.environ["LLMHUB_API_KEY"],',
      `    base_url="${root}",`,
      ')',
      '',
      'reply = client.messages.create(',
      `    model=${model},`,
      '    max_tokens=1024,',
      `    messages=[{"role": "user", "content": ${greeting}}],`,
      ')',
      'for block in reply.content:',
      '    if block.type == "text":',
      '        print(block.text)',
    ].join('\n')
  }

  if (sdk === 'anthropic') {
    return [
      '// npm install @anthropic-ai/sdk',
      'import Anthropic from "@anthropic-ai/sdk";',
      '',
      'const client = new Anthropic({',
      '  apiKey: process.env.LLMHUB_API_KEY,',
      `  baseURL: "${root}",`,
      '});',
      '',
      'const reply = await client.messages.create({',
      `  model: ${model},`,
      '  max_tokens: 1024,',
      `  messages: [{ role: "user", content: ${greeting} }],`,
      '});',
      'for (const block of reply.content) {',
      '  if (block.type === "text") console.log(block.text);',
      '}',
    ].join('\n')
  }

  if (language === 'python') {
    return [
      '# pip install -U google-genai',
      'import os',
      'from google import genai',
      'from google.genai import types',
      '',
      'client = genai.Client(',
      '    api_key=os.environ["LLMHUB_API_KEY"],',
      '    http_options=types.HttpOptions(',
      `        base_url="${root}", api_version="v1beta",`,
      '    ),',
      ')',
      '',
      'reply = client.models.generate_content(',
      `    model=${model},`,
      `    contents=${greeting},`,
      ')',
      'print(reply.text)',
    ].join('\n')
  }

  return [
    '// npm install @google/genai',
    'import { GoogleGenAI } from "@google/genai";',
    '',
    'const client = new GoogleGenAI({',
    '  apiKey: process.env.LLMHUB_API_KEY,',
    `  httpOptions: { baseUrl: "${root}", apiVersion: "v1beta" },`,
    '});',
    '',
    'const reply = await client.models.generateContent({',
    `  model: ${model},`,
    `  contents: ${greeting},`,
    '});',
    'console.log(reply.text);',
  ].join('\n')
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）SDK 调用示例] -- LLM Hub
