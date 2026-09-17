import type { BundledLanguage } from 'shiki/bundle/web'

import type { EndpointItem, PricingModel } from '../types'
import { replaceModelInPath } from './model-helpers'

export type Lang = 'curl' | 'python' | 'typescript' | 'javascript'

export const LANG_LABELS: Record<Lang, string> = {
  curl: 'cURL',
  python: 'Python',
  typescript: 'TypeScript',
  javascript: 'JavaScript',
}

export const LANG_HIGHLIGHT: Record<Lang, BundledLanguage> = {
  curl: 'bash',
  python: 'python',
  typescript: 'typescript',
  javascript: 'javascript',
}

export type SampleContext = {
  baseUrl: string
  apiKeyEnv: string
  modelName: string
  endpointType: string
  endpointPath: string
}

export type EndpointOption = {
  type: string
  path: string
  method: string
}

export function resolveEndpoints(
  model: PricingModel,
  endpointMap: Record<string, EndpointItem>
): EndpointOption[] {
  const types = model.supported_endpoint_types || []
  return types
    .map((type) => {
      const info = model.custom_endpoints?.[type] ?? endpointMap[type] ?? {}
      let path = info.path || ''
      if (path && path.includes('{model}')) {
        path = replaceModelInPath(path, model.model_name || '')
      }
      return { type, path, method: info.method || 'POST' }
    })
    .filter((e) => Boolean(e.path))
}

function buildChatSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const isResponses = ctx.endpointType === 'openai-response'
  const isReasoning = /^o[1-4]|reasoning|thinking|deepseek-r/i.test(
    ctx.modelName
  )
  const userMessage = 'Explain quantum entanglement in one paragraph.'

  const bodyJson = isResponses
    ? JSON.stringify(
        {
          model: ctx.modelName,
          input: userMessage,
          ...(isReasoning ? { reasoning: { effort: 'medium' } } : {}),
        },
        null,
        2
      )
    : JSON.stringify(
        {
          model: ctx.modelName,
          messages: [{ role: 'user', content: userMessage }],
          ...(isReasoning ? { reasoning_effort: 'medium' } : { temperature: 0.7 }),
        },
        null,
        2
      )

  if (lang === 'curl') {
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${bodyJson.replaceAll('\n', '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    if (isResponses) {
      return [
        'from openai import OpenAI',
        '',
        `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
        '',
        'response = client.responses.create(',
        `    model="${ctx.modelName}",`,
        `    input="${userMessage}",`,
        ...(isReasoning ? ["    reasoning={'effort': 'medium'},"] : []),
        ')',
        'print(response.output_text)',
      ].join('\n')
    }

    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.chat.completions.create(',
      `    model="${ctx.modelName}",`,
      '    messages=[',
      `        {"role": "user", "content": "${userMessage}"}`,
      '    ],',
      ...(isReasoning
        ? ["    reasoning_effort='medium',"]
        : ['    temperature=0.7,']),
      ')',
      'print(response.choices[0].message.content)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    if (isResponses) {
      return [
        `import OpenAI from 'openai'`,
        '',
        `const client = new OpenAI({`,
        `  baseURL: '${ctx.baseUrl}/v1',`,
        `  apiKey: process.env.${ctx.apiKeyEnv},`,
        `})`,
        '',
        `const response = await client.responses.create({`,
        `  model: '${ctx.modelName}',`,
        `  input: '${userMessage}',`,
        ...(isReasoning ? [`  reasoning: { effort: 'medium' },`] : []),
        `})`,
        `console.log(response.output_text)`,
      ].join('\n')
    }

    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.chat.completions.create({`,
      `  model: '${ctx.modelName}',`,
      `  messages: [{ role: 'user', content: '${userMessage}' }],`,
      ...(isReasoning
        ? [`  reasoning_effort: 'medium',`]
        : [`  temperature: 0.7,`]),
      `})`,
      `console.log(response.choices[0].message.content)`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    'Content-Type': 'application/json',`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `  },`,
    `  body: JSON.stringify(${bodyJson.replaceAll('\n', '\n  ')}),`,
    `})`,
    `const data = await response.json()`,
    isResponses
      ? `console.log(data.output_text)`
      : `console.log(data.choices?.[0]?.message?.content)`,
  ].join('\n')
}

function buildAnthropicSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const userMessage = 'Explain quantum entanglement in one paragraph.'
  const body = JSON.stringify(
    {
      model: ctx.modelName,
      max_tokens: 1024,
      messages: [{ role: 'user', content: userMessage }],
    },
    null,
    2
  )

  if (lang === 'curl') {
    return [
      `curl ${url} \\`,
      `  -H "x-api-key: $${ctx.apiKeyEnv}" \\`,
      `  -H "anthropic-version: 2023-06-01" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replaceAll('\n', '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'import anthropic',
      '',
      `client = anthropic.Anthropic(base_url="${ctx.baseUrl}", api_key="<YOUR_API_KEY>")`,
      '',
      'message = client.messages.create(',
      `    model="${ctx.modelName}",`,
      '    max_tokens=1024,',
      '    messages=[',
      `        {"role": "user", "content": "${userMessage}"}`,
      '    ],',
      ')',
      'print(message.content[0].text)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import Anthropic from '@anthropic-ai/sdk'`,
      '',
      `const client = new Anthropic({`,
      `  baseURL: '${ctx.baseUrl}',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const message = await client.messages.create({`,
      `  model: '${ctx.modelName}',`,
      `  max_tokens: 1024,`,
      `  messages: [{ role: 'user', content: '${userMessage}' }],`,
      `})`,
      `console.log(message.content[0].text)`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    'Content-Type': 'application/json',`,
    `    'x-api-key': process.env.${ctx.apiKeyEnv},`,
    `    'anthropic-version': '2023-06-01',`,
    `  },`,
    `  body: JSON.stringify(${body.replaceAll('\n', '\n  ')}),`,
    `})`,
    `const data = await response.json()`,
    `console.log(data.content?.[0]?.text)`,
  ].join('\n')
}

function buildGeminiSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}?key=$${ctx.apiKeyEnv}`
  const userMessage = 'Explain quantum entanglement in one paragraph.'
  const body = JSON.stringify(
    {
      contents: [{ parts: [{ text: userMessage }] }],
    },
    null,
    2
  )

  if (lang === 'curl') {
    return [
      `curl '${url}' \\`,
      `  -H 'Content-Type: application/json' \\`,
      `  -d '${body.replaceAll('\n', '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'from google import genai',
      '',
      `client = genai.Client(api_key="<YOUR_API_KEY>", http_options={"api_version": "v1beta", "base_url": "${ctx.baseUrl}"})`,
      '',
      `response = client.models.generate_content(`,
      `    model="${ctx.modelName}",`,
      `    contents="${userMessage}",`,
      ')',
      'print(response.text)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import { GoogleGenAI } from '@google/genai'`,
      '',
      `const ai = new GoogleGenAI({ apiKey: process.env.${ctx.apiKeyEnv} })`,
      `const response = await ai.models.generateContent({`,
      `  model: '${ctx.modelName}',`,
      `  contents: '${userMessage}',`,
      `})`,
      `console.log(response.text)`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: { 'Content-Type': 'application/json' },`,
    `  body: JSON.stringify(${body.replaceAll('\n', '\n  ')}),`,
    `})`,
    `const data = await response.json()`,
    `console.log(data.candidates?.[0]?.content?.parts?.[0]?.text)`,
  ].join('\n')
}

function buildEmbeddingSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const body = JSON.stringify(
    {
      model: ctx.modelName,
      input: 'Your text string goes here',
    },
    null,
    2
  )

  if (lang === 'curl') {
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replaceAll('\n', '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.embeddings.create(',
      `    model="${ctx.modelName}",`,
      '    input="Your text string goes here",',
      ')',
      'print(response.data[0].embedding[:5])',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.embeddings.create({`,
      `  model: '${ctx.modelName}',`,
      `  input: 'Your text string goes here',`,
      `})`,
      `console.log(response.data[0].embedding.slice(0, 5))`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    'Content-Type': 'application/json',`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `  },`,
    `  body: JSON.stringify(${body.replaceAll('\n', '\n  ')}),`,
    `})`,
    `const data = await response.json()`,
    `console.log(data.data?.[0]?.embedding?.slice(0, 5))`,
  ].join('\n')
}

function buildImageSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const prompt = 'A serene koi pond with cherry blossoms in sunset'
  const body = JSON.stringify(
    {
      model: ctx.modelName,
      prompt,
      size: '1024x1024',
      n: 1,
    },
    null,
    2
  )

  if (lang === 'curl') {
    return [
      `curl ${url} \\`,
      `  -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '${body.replaceAll('\n', '\n     ')}'`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.images.generate(',
      `    model="${ctx.modelName}",`,
      `    prompt="${prompt}",`,
      '    size="1024x1024",',
      '    n=1,',
      ')',
      'print(response.data[0].url)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.images.generate({`,
      `  model: '${ctx.modelName}',`,
      `  prompt: '${prompt}',`,
      `  size: '1024x1024',`,
      `  n: 1,`,
      `})`,
      `console.log(response.data[0].url)`,
    ].join('\n')
  }

  return [
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    'Content-Type': 'application/json',`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `  },`,
    `  body: JSON.stringify(${body.replaceAll('\n', '\n  ')}),`,
    `})`,
    `const data = await response.json()`,
    `console.log(data.data?.[0]?.url)`,
  ].join('\n')
}

function buildVideoSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const prompt =
    'Drone shot of dramatic coastal cliffs at golden hour with crashing waves'

  if (lang === 'curl') {
    return [
      `# 1. Submit video generation task`,
      `TASK=$(curl -s ${url} \\`,
      `  -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `  -H "Content-Type: application/json" \\`,
      `  -d '{`,
      `       "model": "${ctx.modelName}",`,
      `       "prompt": "${prompt}",`,
      `       "seconds": 5,`,
      `       "size": "1280x720"`,
      `     }')`,
      '',
      `TASK_ID=$(echo "$TASK" | jq -r '.id // empty')`,
      `if [ -z "$TASK_ID" ]; then`,
      `  echo "Task creation failed: $TASK"`,
      `  exit 1`,
      `fi`,
      '',
      `echo "Task created: $TASK_ID"`,
      '',
      `# 2. Poll task status until completed`,
      `while true; do`,
      `  STATUS=$(curl -s ${url}/$TASK_ID \\`,
      `    -H "Authorization: Bearer $${ctx.apiKeyEnv}")`,
      `  STATE=$(echo "$STATUS" | jq -r '.status // empty')`,
      `  PROGRESS=$(echo "$STATUS" | jq -r '.progress // 0')`,
      `  echo "Status: $STATE ($PROGRESS%)"`,
      '',
      `  if [ "$STATE" = "completed" ]; then`,
      `    echo "Video generation succeeded!"`,
      `    # 3. Download the generated video`,
      `    curl -s -L ${url}/$TASK_ID/content \\`,
      `      -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `      -o output.mp4`,
      `    echo "Downloaded video to output.mp4"`,
      `    break`,
      `  elif [ "$STATE" = "failed" ]; then`,
      `    echo "Task failed:" $(echo "$STATUS" | jq -r '.error.message // "Unknown error"')`,
      `    exit 1`,
      `  elif [ "$STATE" != "in_progress" ] && [ "$STATE" != "queued" ]; then`,
      `    echo "Unexpected status or error:" $(echo "$STATUS" | jq -r '.error.message // .')`,
      `    exit 1`,
      `  fi`,
      `  sleep 5`,
      `done`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'import time',
      'import requests',
      '',
      `base_url = "${ctx.baseUrl}"`,
      `api_key = "<YOUR_API_KEY>"`,
      'headers = {',
      '    "Authorization": f"Bearer {api_key}",',
      '    "Content-Type": "application/json",',
      '}',
      '',
      '# 1. Submit video generation task',
      'payload = {',
      `    "model": "${ctx.modelName}",`,
      `    "prompt": "${prompt}",`,
      '    "seconds": 5,',
      '    "size": "1280x720",',
      '}',
      '',
      `resp = requests.post(f"{base_url}${ctx.endpointPath}", headers=headers, json=payload)`,
      'resp.raise_for_status()',
      'task_id = resp.json().get("id")',
      'if not task_id:',
      '    raise RuntimeError(f"Task creation failed: {resp.text}")',
      'print(f"Task created: {task_id}")',
      '',
      '# 2. Poll task status until completed',
      'while True:',
      `    status_resp = requests.get(f"{base_url}${ctx.endpointPath}/{task_id}", headers=headers)`,
      '    status_resp.raise_for_status()',
      '    task_data = status_resp.json()',
      '    status = task_data.get("status")',
      '    progress = task_data.get("progress", 0)',
      '    print(f"Status: {status} ({progress}%)")',
      '',
      '    if status == "completed":',
      '        print("Video generation succeeded!")',
      '        # 3. Download the generated video',
      `        content_resp = requests.get(f"{base_url}${ctx.endpointPath}/{task_id}/content", headers=headers)`,
      '        content_resp.raise_for_status()',
      '        with open("output.mp4", "wb") as f:',
      '            f.write(content_resp.content)',
      '        print("Downloaded video to output.mp4")',
      '        break',
      '    elif status == "failed":',
      '        error_msg = task_data.get("error", {}).get("message", "Unknown error")',
      '        raise RuntimeError(f"Task failed: {error_msg}")',
      '    elif status not in ("in_progress", "queued"):',
      '        raise RuntimeError(f"Unexpected status \'{status}\': {task_data}")',
      '',
      '    time.sleep(5)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `const baseUrl = '${ctx.baseUrl}'`,
      `const apiKey = process.env.${ctx.apiKeyEnv} || ''`,
      `const headers = {`,
      `  Authorization: \`Bearer \${apiKey}\`,`,
      `  'Content-Type': 'application/json',`,
      `}`,
      '',
      `// 1. Submit video generation task`,
      `const submitRes = await fetch(\`\${baseUrl}${ctx.endpointPath}\`, {`,
      `  method: 'POST',`,
      `  headers,`,
      `  body: JSON.stringify({`,
      `    model: '${ctx.modelName}',`,
      `    prompt: '${prompt}',`,
      `    seconds: 5,`,
      `    size: '1280x720',`,
      `  }),`,
      `})`,
      '',
      `const submitData = await submitRes.json()`,
      `const taskId = submitData.id`,
      `if (!taskId) {`,
      `  throw new Error(\`Task creation failed: \${submitData.error?.message || JSON.stringify(submitData)}\`)`,
      `}`,
      '',
      `console.log(\`Task created: \${taskId}\`)`,
      '',
      `// 2. Poll task status until completed`,
      `while (true) {`,
      `  const statusRes = await fetch(\`\${baseUrl}${ctx.endpointPath}/\${taskId}\`, {`,
      `    headers: { Authorization: \`Bearer \${apiKey}\` },`,
      `  })`,
      `  const statusData = await statusRes.json()`,
      `  const { status, progress = 0 } = statusData`,
      `  console.log(\`Status: \${status} (\${progress}%)\`)`,
      '',
      `  if (status === 'completed') {`,
      `    console.log('Video generation succeeded!')`,
      `    // 3. Download the generated video`,
      `    const contentRes = await fetch(\`\${baseUrl}${ctx.endpointPath}/\${taskId}/content\`, {`,
      `      headers: { Authorization: \`Bearer \${apiKey}\` },`,
      `    })`,
      `    const arrayBuffer = await contentRes.arrayBuffer()`,
      `    const fs = await import('node:fs/promises')`,
      `    await fs.writeFile('output.mp4', Buffer.from(arrayBuffer))`,
      `    console.log('Downloaded video to output.mp4')`,
      `    break`,
      `  }`,
      '',
      `  if (status === 'failed') {`,
      `    throw new Error(\`Task failed: \${statusData.error?.message || 'Unknown error'}\`)`,
      `  }`,
      '',
      `  if (status !== 'in_progress' && status !== 'queued') {`,
      `    throw new Error(\`Unexpected status '\${status}': \${statusData.error?.message || JSON.stringify(statusData)}\`)`,
      `  }`,
      '',
      `  await new Promise((resolve) => setTimeout(resolve, 5000))`,
      `}`,
    ].join('\n')
  }

  return [
    `const baseUrl = '${ctx.baseUrl}'`,
    `const apiKey = process.env.${ctx.apiKeyEnv} || ''`,
    `const headers = {`,
    `  Authorization: \`Bearer \${apiKey}\`,`,
    `  'Content-Type': 'application/json',`,
    `}`,
    '',
    `// 1. Submit video generation task`,
    `const submitRes = await fetch(\`\${baseUrl}${ctx.endpointPath}\`, {`,
    `  method: 'POST',`,
    `  headers,`,
    `  body: JSON.stringify({`,
    `    model: '${ctx.modelName}',`,
    `    prompt: '${prompt}',`,
    `    seconds: 5,`,
    `    size: '1280x720',`,
    `  }),`,
    `})`,
    '',
    `const submitData = await submitRes.json()`,
    `const taskId = submitData.id`,
    `if (!taskId) {`,
    `  throw new Error(\`Task creation failed: \${submitData.error?.message || JSON.stringify(submitData)}\`)`,
    `}`,
    '',
    `console.log(\`Task created: \${taskId}\`)`,
    '',
    `// 2. Poll task status until completed`,
    `while (true) {`,
    `  const statusRes = await fetch(\`\${baseUrl}${ctx.endpointPath}/\${taskId}\`, {`,
    `    headers: { Authorization: \`Bearer \${apiKey}\` },`,
    `  })`,
    `  const statusData = await statusRes.json()`,
    `  const { status, progress = 0 } = statusData`,
    `  console.log(\`Status: \${status} (\${progress}%)\`)`,
    '',
    `  if (status === 'completed') {`,
    `    console.log('Video generation succeeded!')`,
    `    // 3. Download the generated video`,
    `    const contentRes = await fetch(\`\${baseUrl}${ctx.endpointPath}/\${taskId}/content\`, {`,
    `      headers: { Authorization: \`Bearer \${apiKey}\` },`,
    `    })`,
    `    const arrayBuffer = await contentRes.arrayBuffer()`,
    `    const fs = await import('node:fs/promises')`,
    `    await fs.writeFile('output.mp4', Buffer.from(arrayBuffer))`,
    `    console.log('Downloaded video to output.mp4')`,
    `    break`,
    `  }`,
    '',
    `  if (status === 'failed') {`,
    `    throw new Error(\`Task failed: \${statusData.error?.message || 'Unknown error'}\`)`,
    `  }`,
    '',
    `  if (status !== 'in_progress' && status !== 'queued') {`,
    `    throw new Error(\`Unexpected status '\${status}': \${statusData.error?.message || JSON.stringify(statusData)}\`)`,
    `  }`,
    '',
    `  await new Promise((resolve) => setTimeout(resolve, 5000))`,
    `}`,
  ].join('\n')
}

function buildImageEditSample(lang: Lang, ctx: SampleContext): string {
  const url = `${ctx.baseUrl}${ctx.endpointPath}`
  const prompt = 'A serene koi pond with cherry blossoms in sunset'

  if (lang === 'curl') {
    return [
      `curl "${url}" \\`,
      `  -H "Authorization: Bearer $${ctx.apiKeyEnv}" \\`,
      `  -F model="${ctx.modelName}" \\`,
      `  -F image="@input.png" \\`,
      `  -F prompt="${prompt}" \\`,
      `  -F size="1024x1024"`,
    ].join('\n')
  }

  if (lang === 'python') {
    return [
      'from openai import OpenAI',
      '',
      `client = OpenAI(base_url="${ctx.baseUrl}/v1", api_key="<YOUR_API_KEY>")`,
      '',
      'response = client.images.edit(',
      `    model="${ctx.modelName}",`,
      '    image=open("input.png", "rb"),',
      `    prompt="${prompt}",`,
      '    size="1024x1024",',
      ')',
      '',
      'print(response.data[0].url)',
    ].join('\n')
  }

  if (lang === 'typescript') {
    return [
      `import fs from 'node:fs'`,
      `import OpenAI from 'openai'`,
      '',
      `const client = new OpenAI({`,
      `  baseURL: '${ctx.baseUrl}/v1',`,
      `  apiKey: process.env.${ctx.apiKeyEnv},`,
      `})`,
      '',
      `const response = await client.images.edit({`,
      `  model: '${ctx.modelName}',`,
      `  image: fs.createReadStream('input.png'),`,
      `  prompt: '${prompt}',`,
      `  size: '1024x1024',`,
      `})`,
      '',
      `console.log(response.data[0].url)`,
    ].join('\n')
  }

  return [
    `const formData = new FormData()`,
    `formData.append('model', '${ctx.modelName}')`,
    `formData.append('image', fileInput.files[0])`,
    `formData.append('prompt', '${prompt}')`,
    `formData.append('size', '1024x1024')`,
    '',
    `const response = await fetch('${url}', {`,
    `  method: 'POST',`,
    `  headers: {`,
    `    Authorization: \`Bearer \${process.env.${ctx.apiKeyEnv}}\`,`,
    `  },`,
    `  body: formData,`,
    `})`,
    '',
    `const data = await response.json()`,
    `console.log(data.data[0].url)`,
  ].join('\n')
}

export function buildSample(
  lang: Lang,
  endpointType: string,
  ctx: SampleContext
): string {
  const type = endpointType.toLowerCase().trim()
  const path = ctx.endpointPath.toLowerCase().split('?')[0].replace(/\/+$/, '')

  // 1. Image edit (must precede general image generation)
  if (type === 'image-edit' || path.endsWith('/images/edits')) {
    return buildImageEditSample(lang, ctx)
  }

  // 2. Image generation
  if (type === 'image-generation' || path.endsWith('/images/generations')) {
    return buildImageSample(lang, ctx)
  }

  // 3. Video generation
  if (type === 'openai-video' || path.endsWith('/videos')) {
    return buildVideoSample(lang, ctx)
  }

  // 4. Embeddings & Rerank
  if (type === 'embeddings' || path.endsWith('/embeddings')) {
    return buildEmbeddingSample(lang, ctx)
  }
  if (type === 'jina-rerank' || path.endsWith('/rerank')) {
    return buildEmbeddingSample(lang, ctx)
  }

  // 5. Native protocols
  if (type === 'anthropic' || path.endsWith('/messages')) {
    return buildAnthropicSample(lang, ctx)
  }
  if (type === 'gemini' || path.toLowerCase().includes(':generatecontent')) {
    return buildGeminiSample(lang, ctx)
  }

  // 6. Text / Chat fallback
  return buildChatSample(lang, ctx)
}

