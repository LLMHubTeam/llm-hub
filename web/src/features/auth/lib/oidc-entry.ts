// [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
import type { SystemStatus } from '../types'

export type OidcEntry = {
  /** OIDC is the only way to register and sign in on this site. */
  oidcOnly: boolean
  /** Start the OIDC redirect as soon as the page opens. */
  autoStart: boolean
}

function isOidcConfigured(status: SystemStatus | null): boolean {
  return Boolean(
    status?.oidc_enabled &&
    status.oidc_authorization_endpoint &&
    status.oidc_client_id
  )
}

function hasOtherSignInMethod(status: SystemStatus): boolean {
  return Boolean(
    status.github_oauth ||
    status.discord_oauth ||
    status.wechat_login ||
    status.linuxdo_oauth ||
    status.telegram_oauth ||
    (status.custom_oauth_providers?.length ?? 0) > 0 ||
    (status.passkey_login ?? status.data?.passkey_login)
  )
}

/**
 * Decides how a sign-in or sign-up page offers OIDC.
 *
 * The site is OIDC only when password registration is off and OIDC is the
 * only third-party or passkey sign-in. Then both pages show just the OIDC
 * button, and the identity provider handles registration and its terms.
 * `?password_login=true` on the sign-in page brings back the full form, so an
 * administrator with a local password can still sign in while password login
 * stays enabled on the server.
 *
 * The redirect never starts on its own, because logout and failed OAuth
 * callbacks land on the sign-in page: an automatic redirect would sign the
 * user back in through the provider session, or loop on a failing callback.
 * `?auto_oidc=true` (and, on the sign-in page, the `auto_oidc_redirect`
 * localStorage flag) still opt in to it.
 */
export function getOidcEntry(
  status: SystemStatus | null,
  page: 'sign-in' | 'sign-up',
  search: string
): OidcEntry {
  if (!status || !isOidcConfigured(status)) {
    return { oidcOnly: false, autoStart: false }
  }

  const params = new URLSearchParams(search)
  const passwordRegisterEnabled =
    (status.password_register_enabled ??
      status.data?.password_register_enabled ??
      true) !== false
  const passwordLoginRequested =
    page === 'sign-in' && params.get('password_login') === 'true'
  let autoStart = params.get('auto_oidc') === 'true'
  if (!autoStart && page === 'sign-in') {
    try {
      autoStart = window.localStorage.getItem('auto_oidc_redirect') === 'true'
    } catch {
      // Storage can be blocked; the button still starts the redirect.
    }
  }

  return {
    oidcOnly:
      !passwordRegisterEnabled &&
      !hasOtherSignInMethod(status) &&
      !passwordLoginRequested,
    autoStart,
  }
}
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
