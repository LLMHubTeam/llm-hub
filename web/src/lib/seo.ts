import config from '../../seo/config.json'

type SiteKey = keyof typeof config.sites
type PageCopy = { title: string; description: string }

let systemName = ''

export function getSEOSite(hostname: string) {
  const host = hostname.toLowerCase().replace(/\.$/, '')
  const key = (Object.keys(config.sites) as SiteKey[]).find((candidate) =>
    config.sites[candidate].hosts.includes(host)
  )
  return {
    ...config.sites[key ?? 'zh'],
    key: key ?? 'zh',
    recognised: key !== undefined,
  }
}

/**
 * Public pages the server found open to anonymous visitors, read from the list
 * it renders into the page. Null outside a server-rendered page, where every
 * configured page counts as open.
 */
function getOpenPages(): string[] | null {
  if (typeof document === 'undefined') return null
  const text = document.querySelector('#seo-pages')?.textContent
  if (!text) return null
  try {
    const parsed: unknown = JSON.parse(text)
    return Array.isArray(parsed)
      ? parsed.filter((item): item is string => typeof item === 'string')
      : null
  } catch {
    return null
  }
}

export function getPageSEO(hostname: string, pathname: string) {
  const site = getSEOSite(hostname)
  let path = pathname.replace(/\/+$/, '') || '/'
  if (path === '/index.html') path = '/'
  const openPages = getOpenPages()
  const isOpen = (candidate: string) =>
    !openPages || openPages.includes(candidate)
  const page = config.pages.find((candidate) => candidate.path === path)
  let copy: PageCopy | undefined =
    page && isOpen(path) ? page[site.key] : undefined
  // The two sites are separate deployments with their own model catalogs, so
  // only the shared static pages name the other site.
  const isModelPage = path.startsWith('/pricing/')

  // Model pages close together with the pricing page.
  if (!copy && isModelPage && isOpen('/pricing')) {
    const segment = path.slice('/pricing/'.length)
    try {
      const model = decodeURIComponent(segment)
      if (
        model &&
        !segment.includes('/') &&
        ![...model].some((character) => {
          const code = character.charCodeAt(0)
          return code < 32 || code === 127
        }) &&
        model !== '.' &&
        model !== '..'
      ) {
        const template = config.model[site.key]
        copy = {
          title: template.title.replace('{model}', model),
          description: template.description.replace('{model}', model),
        }
        path = `/pricing/${encodeURIComponent(model).replaceAll(
          /[!'()*]/g,
          (character) =>
            `%${character.charCodeAt(0).toString(16).toUpperCase()}`
        )}`
      }
    } catch {
      // Malformed URL escapes must not break navigation or become indexable.
    }
  }

  return {
    site,
    title: copy ? `${copy.title} | ${site.name}` : site.name,
    description: copy?.description ?? '',
    canonical: copy ? `${site.origin}${path}` : undefined,
    alternates:
      copy && site.recognised && !isModelPage
        ? [
            { language: 'zh-CN', href: `${config.sites.zh.origin}${path}` },
            { language: 'en', href: `${config.sites.en.origin}${path}` },
            { language: 'x-default', href: `${config.sites.en.origin}${path}` },
          ]
        : [],
    indexable: !!copy && site.recognised,
  }
}

/** Apply one page's complete metadata, removing tags from the previous route. */
export function applyPageSEO(pathname: string) {
  const page = getPageSEO(window.location.hostname, pathname)
  const title = page.canonical ? page.title : systemName || page.site.name
  // A site without its own share image omits it rather than show another brand.
  const image = page.site.image ? `${page.site.origin}${page.site.image}` : ''
  document.title = title

  document.head
    .querySelectorAll(
      'meta[name="title"], meta[name="description"], meta[name="keywords"], meta[name="robots"], meta[property^="og:"], meta[name^="twitter:"], link[rel="canonical"], link[hreflang], #site-structured-data'
    )
    .forEach((element) => element.remove())

  const tags: [string, string, string][] = [
    ['name', 'description', page.description],
    ['name', 'robots', page.indexable ? 'index, follow' : 'noindex, follow'],
  ]
  if (page.canonical) {
    tags.push(
      ['property', 'og:type', 'website'],
      ['property', 'og:locale', page.site.ogLocale],
      ['property', 'og:site_name', page.site.name],
      ['property', 'og:title', title],
      ['property', 'og:description', page.description],
      ['property', 'og:url', page.canonical],
      ['name', 'twitter:card', 'summary'],
      ['name', 'twitter:title', title],
      ['name', 'twitter:description', page.description]
    )
    if (image) {
      tags.push(
        ['property', 'og:image', image],
        ['name', 'twitter:image', image]
      )
    }
    const canonical = document.createElement('link')
    canonical.rel = 'canonical'
    canonical.href = page.canonical
    document.head.append(canonical)
    for (const alternate of page.alternates) {
      const link = document.createElement('link')
      link.rel = 'alternate'
      link.hreflang = alternate.language
      link.href = alternate.href
      document.head.append(link)
    }
    const script = document.createElement('script')
    script.id = 'site-structured-data'
    script.type = 'application/ld+json'
    script.textContent = JSON.stringify({
      '@context': 'https://schema.org',
      '@graph': [
        {
          '@type': 'Organization',
          '@id': `${page.site.origin}/#organization`,
          name: page.site.name,
          url: `${page.site.origin}/`,
          ...(image ? { logo: image } : {}),
        },
        {
          '@type': 'WebSite',
          '@id': `${page.site.origin}/#website`,
          name: page.site.name,
          url: `${page.site.origin}/`,
          inLanguage: page.site.language,
          publisher: { '@id': `${page.site.origin}/#organization` },
        },
        {
          '@type': 'WebPage',
          '@id': `${page.canonical}#webpage`,
          url: page.canonical,
          name: title,
          description: page.description,
          inLanguage: page.site.language,
          isPartOf: { '@id': `${page.site.origin}/#website` },
        },
      ],
    })
    document.head.append(script)
  }
  for (const [attribute, name, content] of tags) {
    const meta = document.createElement('meta')
    meta.setAttribute(attribute, name)
    meta.content = content
    document.head.append(meta)
  }
}

/** Branding refreshes may update private-page titles, never public SEO titles. */
export function setSEOSystemName(name: string) {
  const site = getSEOSite(window.location.hostname)
  systemName =
    site.key === 'en' && (!name || name === 'LLM Hub' || name === 'New API')
      ? site.name
      : name || site.name
  applyPageSEO(window.location.pathname)
}
