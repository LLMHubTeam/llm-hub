// [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
import type { SystemStatus } from '../types'

export type OidcEntry = {
  /** OIDC is the only way to register and sign in on this site. */
  oidcOnly: boolean
  /** Start the OIDC redirect as soon as the page opens. */
  autoStart: boolean
  /** The page was reached after an OAuth sign-in failed. */
  loginFailed: boolean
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
 * only third-party or passkey sign-in. Then both pages go straight to the
 * identity provider, which handles registration and its terms.
 * `?password_login=true` on the sign-in page brings back the full form, so an
 * administrator with a local password can still sign in while password login
 * stays enabled on the server.
 *
 * Failed OAuth callbacks return to `/sign-in?login_failed=true`. That page
 * does not redirect again, so a failing callback cannot loop and the user
 * sees why; the OIDC button retries. Logout also lands on the sign-in page and
 * redirects, which is safe while Casdoor asks the user to pick the account
 * instead of signing in automatically.
 *
 * Outside OIDC-only mode, `?auto_oidc=true` (and, on the sign-in page, the
 * `auto_oidc_redirect` localStorage flag) still opt in to the redirect.
 *
 * The forgot-password page redirects only in OIDC-only mode, where accounts
 * reset their password at the identity provider's sign-in page. The decision
 * depends on site settings alone, never on an entered email, so every visitor
 * sees the same page. `?password_login=true` brings back the reset form for
 * local accounts, and the server still refuses resets of provider-managed
 * accounts.
 */
export function getOidcEntry(
  status: SystemStatus | null,
  page: 'sign-in' | 'sign-up' | 'forgot-password',
  search: string
): OidcEntry {
  if (!status || !isOidcConfigured(status)) {
    return { oidcOnly: false, autoStart: false, loginFailed: false }
  }

  const params = new URLSearchParams(search)
  const passwordRegisterEnabled =
    (status.password_register_enabled ??
      status.data?.password_register_enabled ??
      true) !== false
  const passwordLoginRequested =
    page !== 'sign-up' && params.get('password_login') === 'true'
  const loginFailed =
    page === 'sign-in' && params.get('login_failed') === 'true'
  const oidcOnly =
    !passwordRegisterEnabled &&
    !hasOtherSignInMethod(status) &&
    !passwordLoginRequested

  if (page === 'forgot-password') {
    return { oidcOnly, autoStart: oidcOnly, loginFailed: false }
  }

  let autoStart = oidcOnly || params.get('auto_oidc') === 'true'
  if (!autoStart && page === 'sign-in') {
    try {
      autoStart = window.localStorage.getItem('auto_oidc_redirect') === 'true'
    } catch {
      // Storage can be blocked; the button still starts the redirect.
    }
  }

  return { oidcOnly, autoStart: autoStart && !loginFailed, loginFailed }
}
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
