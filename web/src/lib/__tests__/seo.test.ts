import { beforeEach, describe, expect, it } from 'vitest'

import { applyPageSEO, getPageSEO, getSEOSite, setSEOSystemName } from '../seo'

describe('public website SEO', () => {
  beforeEach(() => {
    document.head.innerHTML = '<title>Old title</title>'
    window.history.replaceState({}, '', '/')
  })

  it('maps only the two intended sites to their canonical origins and languages', () => {
    expect(getSEOSite('api.omninodetech.com')).toMatchObject({
      origin: 'https://api.omninodetech.com',
      interfaceLanguage: 'en',
      recognised: true,
    })
    expect(getSEOSite('llmhub.com.cn')).toMatchObject({
      origin: 'https://www.llmhub.com.cn',
      interfaceLanguage: 'zhCN',
    })
    expect(getSEOSite('www.omninodetech.com').recognised).toBe(false)
    expect(getSEOSite('api.omninodetech.com.attacker.invalid').recognised).toBe(
      false
    )
  })

  it.each([
    [
      'www.llmhub.com.cn',
      '/pricing/',
      'Claude、GPT API 价格表',
      'https://www.llmhub.com.cn/pricing',
    ],
    [
      'api.omninodetech.com',
      '/pricing',
      'AI Model API Pricing',
      'https://api.omninodetech.com/pricing',
    ],
    [
      'api.omninodetech.com',
      '/pricing/openai%2Fgpt-4o',
      'openai/gpt-4o API',
      'https://api.omninodetech.com/pricing/openai%2Fgpt-4o',
    ],
  ])(
    'creates route-specific metadata for %s%s',
    (host, path, title, canonical) => {
      const page = getPageSEO(host, path)
      expect(page.title).toContain(title)
      expect(page.canonical).toBe(canonical)
      expect(page.indexable).toBe(true)
      expect(page.alternates.map((alternate) => alternate.language)).toEqual([
        'zh-CN',
        'en',
        'x-default',
      ])
    }
  )

  it('preserves public titles when asynchronous branding finishes after navigation', () => {
    window.history.replaceState({}, '', '/pricing')
    applyPageSEO('/pricing')
    const pricingTitle = document.title
    setSEOSystemName('LLM Hub')
    expect(document.title).toBe(pricingTitle)
    expect(document.title).toContain('Claude、GPT API 价格表')
    expect(document.querySelectorAll('meta[name="description"]')).toHaveLength(
      1
    )
    expect(document.querySelectorAll('link[rel="canonical"]')).toHaveLength(1)
  })

  it('removes public canonical and structured data when navigating to a private page', () => {
    applyPageSEO('/pricing')
    expect(document.querySelector('#site-structured-data')).not.toBeNull()
    window.history.replaceState({}, '', '/dashboard')
    setSEOSystemName('My dashboard')
    expect(document.title).toBe('My dashboard')
    expect(document.querySelector('link[rel="canonical"]')).toBeNull()
    expect(document.querySelector('#site-structured-data')).toBeNull()
    expect(
      document.querySelector('meta[name="robots"]')?.getAttribute('content')
    ).toBe('noindex, follow')
  })

  it('treats model identifiers as text, including HTML and malformed URL input', () => {
    applyPageSEO('/pricing/%3C%2Fscript%3E%3Cscript%3Ealert(1)%3C%2Fscript%3E')
    expect(document.title).toContain('</script><script>alert(1)</script>')
    expect(document.querySelectorAll('script')).toHaveLength(1)
    const structured = document.querySelector(
      '#site-structured-data'
    )?.textContent
    expect(() => JSON.parse(structured ?? '')).not.toThrow()
    expect(getPageSEO('www.llmhub.com.cn', '/pricing/%ZZ').indexable).toBe(
      false
    )
  })
})
