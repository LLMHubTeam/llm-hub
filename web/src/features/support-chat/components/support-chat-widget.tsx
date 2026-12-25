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
  identifyChatwootUser,
  loadChatwootSdk,
  readSignedInChatUser,
  resetChatwootWidget,
  writeSignedInChatUser,
} from '../lib/chatwoot-sdk'

/**
 * Console pages (everything under the `_authenticated` layout) keep table
 * pagination, side-sheet buttons and chat inputs in the bottom-right corner,
 * so the launcher bubble stays hidden there; the console header button and
 * the profile menu open the chat, and agent replies still pop up. Public
 * pages show the bubble.
 */
function hidesLauncherBubble(matches: ReadonlyArray<{ routeId: string }>) {
  return matches.some((match) => match.routeId.startsWith('/_authenticated'))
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
  const hideBubble = useRouterState({
    select: (state) => hidesLauncherBubble(state.matches),
  })
  const baseUrl = status?.chatwoot_base_url
  const websiteToken = status?.chatwoot_website_token
  const identityEnabled = status?.chatwoot_identity_enabled === true
  const locale = toChatwootLocale(i18n.resolvedLanguage || i18n.language)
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
        hideMessageBubble: hidesLauncherBubble(router.state.matches),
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
    identifyChatwootUser(widget, websiteToken, identity)
    writeSignedInChatUser(websiteToken, String(userId))
  }, [loaded, websiteToken, userId, identity])

  return null
}
