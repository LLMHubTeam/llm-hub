import { QueryClientProvider } from '@tanstack/react-query'
import { RouterProvider, createRouter } from '@tanstack/react-router'
import { StrictMode } from 'react'
import ReactDOM from 'react-dom/client'

import { installBuildMetadata } from '@/lib/build-metadata'
import { applyFaviconToDom } from '@/lib/dom-utils'
import '@/lib/dayjs'
import { initializeFrontendCache } from '@/lib/frontend-cache'
import { createAppQueryClient } from '@/lib/query-client'
import { applyPageSEO, getSEOSite, setSEOSystemName } from '@/lib/seo' // -- LLM Hub
import { readCachedStatus, statusQueryOptions } from '@/lib/status-query'

import { DirectionProvider } from './context/direction-provider'
import { FontProvider } from './context/font-provider'
import { ThemeProvider } from './context/theme-provider'
import './i18n/config'
// Generated Routes
import { routeTree } from './routeTree.gen'

// Styles
import './styles/index.css'

// Ensure VChart theme is initialized before any chart mounts (prevents white default theme flash)
// VChart theme is driven by our ThemeProvider (html.light/html.dark) via per-chart `theme` prop.
initializeFrontendCache()
installBuildMetadata()

const queryClient = createAppQueryClient(() => {
  void router.navigate({ to: '/500' })
})

// Create a new router instance
const router = createRouter({
  routeTree,
  context: { queryClient },
  defaultPreload: 'intent',
  defaultPreloadStaleTime: 0,
})

// [LLM Hub BEGIN: 页面 SEO 元数据随路由更新] -- LLM Hub
// Keep metadata in sync after client-side navigation, including redirects.
router.subscribe('onResolved', (event) => {
  applyPageSEO(event.toLocation.pathname)
})
applyPageSEO(window.location.pathname)
// [LLM Hub END: 页面 SEO 元数据随路由更新] -- LLM Hub

// Register the router instance for type safety
declare module '@tanstack/react-router' {
  interface Register {
    router: typeof router
  }
}

// Render the app
const rootElement = document.querySelector<HTMLElement>('#root')
if (!rootElement) {
  throw new Error('Root element not found')
}
// Set document.title and favicon from cached status, then refresh from network
;(function initSystemBranding() {
  try {
    if (typeof window === 'undefined' || typeof document === 'undefined') return
    // [LLM Hub BEGIN: 站点名称按域名兜底并写入 SEO 元数据] -- LLM Hub
    // 原上游代码:
    // const apply = (name: string) => {
    //   document.title = name
    //   const metaTitle = document.querySelector(
    //     'meta[name="title"]'
    //   ) as HTMLMetaElement | null
    //   if (metaTitle) metaTitle.setAttribute('content', name)
    // }
    // ...
    // if (cached?.system_name) apply(cached.system_name as string)
    const fallbackName = getSEOSite(window.location.hostname).name
    const apply = setSEOSystemName
    // Cache-first
    const cached = readCachedStatus()
    if (cached?.system_name) {
      apply(cached.system_name as string)
    } else {
      apply(fallbackName)
    }
    // [LLM Hub END: 站点名称按域名兜底并写入 SEO 元数据] -- LLM Hub
    if (cached?.logo) applyFaviconToDom(cached.logo as string)

    // Background refresh through the shared cache. This primes ['status']
    // before React mounts, so the root guard and every status consumer reuse
    // this one request instead of firing their own. `fetchStatus` owns the
    // localStorage write and the system-config store sync.
    queryClient
      .ensureQueryData(statusQueryOptions)
      .then((s) => {
        // [LLM Hub BEGIN: 站点名称按域名兜底并写入 SEO 元数据] -- LLM Hub
        // 原上游代码: if (s?.system_name) apply(s.system_name as string)
        if (s?.system_name) {
          apply(s.system_name as string)
        } else {
          apply(fallbackName)
        }
        // [LLM Hub END: 站点名称按域名兜底并写入 SEO 元数据] -- LLM Hub
        if (s?.logo) applyFaviconToDom(s.logo as string)
      })
      .catch(() => {
        /* empty */
      })
  } catch {
    /* empty */
  }
})()
// 原上游代码: if (!rootElement.innerHTML) { ... } -- LLM Hub（去掉此判断，始终挂载 React 根节点）
const root = ReactDOM.createRoot(rootElement)
root.render(
  <StrictMode>
    <QueryClientProvider client={queryClient}>
      <ThemeProvider>
        <FontProvider>
          <DirectionProvider>
            <RouterProvider router={router} />
          </DirectionProvider>
        </FontProvider>
      </ThemeProvider>
    </QueryClientProvider>
  </StrictMode>
)
