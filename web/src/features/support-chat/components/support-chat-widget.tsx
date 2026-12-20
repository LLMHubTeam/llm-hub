import { useQuery } from '@tanstack/react-query'
import { useRouter, useRouterState } from '@tanstack/react-router'
import { useEffect, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useStatus } from '@/hooks/use-status'
import { toChatwootLocale } from '@/i18n/languages'
import { useAuthStore } from '@/stores/auth-store'

import { getChatwootIdentity } from '../api'
import {
  getChatwootWidget,
  loadChatwootSdk,
  readSignedInChatUser,
  resetChatwootWidget,
  writeSignedInChatUser,
} from '../lib/chatwoot-sdk'

/** Pages with a bottom input that the launcher bubble would cover. */
function hidesLauncherBubble(pathname: string): boolean {
  return pathname === '/playground' || pathname.startsWith('/chat/')
}

/**
 * Site-wide Chatwoot website widget. Visitors chat anonymously; once signed
 * in, the conversation is bound to the account through a server-signed
 * identity, and signing out starts a new anonymous session.
 */
export function SupportChatWidget() {
  const { i18n } = useTranslation()
  const { status } = useStatus()
  const userId = useAuthStore((state) => state.auth.user?.id)
  const router = useRouter()
  const pathname = useRouterState({
    select: (state) => state.location.pathname,
  })
  const baseUrl = status?.chatwoot_base_url
  const websiteToken = status?.chatwoot_website_token
  const identityEnabled = status?.chatwoot_identity_enabled === true
  const locale = toChatwootLocale(i18n.resolvedLanguage || i18n.language)
  const hideBubble = hidesLauncherBubble(pathname)
  const [loaded, setLoaded] = useState(() => Boolean(getChatwootWidget()))

  useEffect(() => {
    if (!baseUrl || !websiteToken) return
    const markLoaded = () => setLoaded(true)
    window.addEventListener('chatwoot:ready', markLoaded)
    // Load after first paint; the widget is never needed to render the page.
    const startWidget = () => {
      const user = useAuthStore.getState().auth.user
      loadChatwootSdk({
        baseUrl,
        websiteToken,
        locale: toChatwootLocale(i18n.resolvedLanguage || i18n.language),
        hideMessageBubble: hidesLauncherBubble(router.state.location.pathname),
        signedInUserId: user ? String(user.id) : null,
      })
    }
    const timer = window.setTimeout(startWidget, 1500)
    return () => {
      window.clearTimeout(timer)
      window.removeEventListener('chatwoot:ready', markLoaded)
    }
  }, [baseUrl, websiteToken, i18n, router])

  useEffect(() => {
    getChatwootWidget()?.setLocale(locale)
  }, [loaded, locale])

  useEffect(() => {
    getChatwootWidget()?.toggleBubbleVisibility(hideBubble ? 'hide' : 'show')
  }, [loaded, hideBubble])

  const identityQuery = useQuery({
    queryKey: ['support-chat', 'identity', userId],
    queryFn: getChatwootIdentity,
    enabled: loaded && identityEnabled && userId !== undefined,
    staleTime: Infinity,
    retry: false,
    meta: { errorToast: false },
  })
  const identity = identityQuery.data

  useEffect(() => {
    const widget = getChatwootWidget()
    if (!loaded || !widget || !websiteToken) return
    if (userId === undefined) {
      if (readSignedInChatUser(websiteToken) === null) return
      resetChatwootWidget(widget)
      writeSignedInChatUser(websiteToken, null)
      return
    }
    if (!identity) return
    widget.setUser(identity.identifier, {
      name: identity.name,
      identifier_hash: identity.identifier_hash,
    })
    writeSignedInChatUser(websiteToken, String(userId))
  }, [loaded, websiteToken, userId, identity])

  return null
}
