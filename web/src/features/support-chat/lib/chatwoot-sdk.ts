/**
 * Thin wrapper around the Chatwoot website SDK (`<base>/packs/js/sdk.js`).
 *
 * The SDK keeps the visitor session in two cookies on this site's domain:
 * `cw_conversation` (the widget auth token) and `cw_user_<websiteToken>` (a
 * digest of the last `setUser` call). `reset()` reloads the widget iframe but
 * keeps the last user in memory and re-sends it once the iframe is back, so a
 * sign-out has to clear that too.
 */

export type ChatwootIdentity = {
  identifier: string
  identifier_hash: string
  name: string
}

type ChatwootUser = { name: string; identifier_hash: string }

export interface ChatwootWidget {
  hasLoaded: boolean
  user?: ChatwootUser
  identifier?: string
  setUser(identifier: string, user: ChatwootUser): void
  reset(): void
  setLocale(locale: string): void
  toggle(state?: 'open' | 'close'): void
  toggleBubbleVisibility(visibility: 'show' | 'hide'): void
}

declare global {
  interface Window {
    $chatwoot?: ChatwootWidget
    chatwootSettings?: Record<string, unknown>
    chatwootSDK?: {
      run(config: { websiteToken: string; baseUrl: string }): void
    }
  }
}

const SCRIPT_ID = 'chatwoot-sdk'
const SIGNED_IN_USER_KEY = 'support-chat-user'

export function getChatwootWidget(): ChatwootWidget | undefined {
  return window.$chatwoot?.hasLoaded ? window.$chatwoot : undefined
}

/**
 * Inject the SDK once per page. When the browser still carries the session of
 * a user other than `signedInUserId` (null for a signed-out visitor), that
 * session is dropped first so the widget opens a fresh conversation.
 */
export function loadChatwootSdk(config: {
  baseUrl: string
  websiteToken: string
  locale: string
  hideMessageBubble: boolean
  signedInUserId: string | null
}): void {
  if (document.querySelector(`#${SCRIPT_ID}`)) return
  const rememberedUser = readSignedInChatUser(config.websiteToken)
  if (rememberedUser !== null && rememberedUser !== config.signedInUserId) {
    clearChatwootSessionCookies(config.websiteToken)
    writeSignedInChatUser(config.websiteToken, null)
  }
  window.chatwootSettings = {
    locale: config.locale,
    position: 'right',
    type: 'standard',
    darkMode: 'auto',
    hideMessageBubble: config.hideMessageBubble,
  }
  const script = document.createElement('script')
  script.id = SCRIPT_ID
  script.async = true
  script.src = `${config.baseUrl}/packs/js/sdk.js`
  script.addEventListener('load', () => {
    window.chatwootSDK?.run({
      websiteToken: config.websiteToken,
      baseUrl: config.baseUrl,
    })
  })
  document.body.appendChild(script)
}

/** Open the chat window; returns false while the widget is unavailable. */
export function openSupportChat(): boolean {
  const widget = getChatwootWidget()
  if (!widget) return false
  widget.toggle('open')
  return true
}

/**
 * The user this browser last identified to Chatwoot, kept so a later visit
 * by someone else (or a signed-out visitor) never inherits that conversation.
 */
export function readSignedInChatUser(websiteToken: string): string | null {
  try {
    return localStorage.getItem(`${SIGNED_IN_USER_KEY}:${websiteToken}`)
  } catch {
    return null
  }
}

export function writeSignedInChatUser(
  websiteToken: string,
  userId: string | null
): void {
  const key = `${SIGNED_IN_USER_KEY}:${websiteToken}`
  try {
    if (userId === null) localStorage.removeItem(key)
    else localStorage.setItem(key, userId)
  } catch {
    // Storage can be unavailable (private mode); identity still works per page.
  }
}

/** Drop the visitor session before the SDK loads, so it starts anonymous. */
export function clearChatwootSessionCookies(websiteToken: string): void {
  for (const name of ['cw_conversation', `cw_user_${websiteToken}`]) {
    document.cookie = `${name}=; path=/; max-age=0; samesite=lax`
  }
}

/**
 * Bind the widget session to a signed-in user. The SDK skips `setUser` while
 * its user cookie already records the same identity, yet the contact behind
 * that cookie may since have been deleted or merged in Chatwoot, which would
 * leave the user chatting anonymously. Dropping only that cookie makes each
 * page load identify again and keeps the conversation token.
 */
export function identifyChatwootUser(
  widget: ChatwootWidget,
  websiteToken: string,
  identity: ChatwootIdentity
): void {
  document.cookie = `cw_user_${websiteToken}=; path=/; max-age=0; samesite=lax`
  widget.setUser(identity.identifier, {
    name: identity.name,
    identifier_hash: identity.identifier_hash,
  })
}

/** End the identified session in a widget that is already running. */
export function resetChatwootWidget(widget: ChatwootWidget): void {
  widget.reset()
  delete widget.user
  delete widget.identifier
}
