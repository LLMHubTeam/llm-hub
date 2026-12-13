// [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
import { Loader2 } from 'lucide-react'
import { useEffect, useRef, useState, type ReactNode } from 'react'
import { useTranslation } from 'react-i18next'

import { useOAuthLogin } from '../hooks/use-oauth-login'
import type { OidcEntry } from '../lib/oidc-entry'
import type { SystemStatus } from '../types'
import { OAuthProviders } from './oauth-providers'

type OidcEntryGateProps = {
  status: SystemStatus | null
  entry: OidcEntry
  /** Open the provider's registration page instead of its login page. */
  signup?: boolean
  redirectTo?: string
  /** The page's own form, shown when the site is not OIDC only. */
  children: ReactNode
}

/**
 * Starts the OIDC redirect when the entry asks for it and shows its progress.
 * Otherwise shows the single OIDC button when OIDC is the only sign-in
 * method, or the page's form. A redirect that fails to start falls back to
 * the button or the form, and a failed sign-in shows a notice above the
 * button, which retries.
 */
export function OidcEntryGate(props: OidcEntryGateProps) {
  const { t } = useTranslation()
  const { handleOIDCLogin, handleOIDCSignup } = useOAuthLogin(
    props.status,
    props.redirectTo
  )
  const startOIDC = props.signup ? handleOIDCSignup : handleOIDCLogin
  const [autoStartFailed, setAutoStartFailed] = useState(false)
  const autoStarted = useRef(false)

  useEffect(() => {
    if (!props.entry.autoStart || autoStarted.current) return
    autoStarted.current = true
    void startOIDC().then((redirected) => {
      if (!redirected) setAutoStartFailed(true)
    })
  }, [props.entry.autoStart, startOIDC])

  if (props.entry.autoStart && !autoStartFailed) {
    return (
      <div
        role='status'
        className='flex flex-col items-center gap-3 py-4 text-center'
      >
        <Loader2
          aria-hidden='true'
          className='text-muted-foreground h-6 w-6 animate-spin'
        />
        <p className='text-muted-foreground text-sm'>
          {t('Redirecting to OIDC login...')}
        </p>
      </div>
    )
  }

  if (props.entry.oidcOnly) {
    return (
      <div className='space-y-4'>
        {props.entry.loginFailed && (
          <p role='alert' className='text-destructive text-sm'>
            {t('Sign-in did not complete. Please try again.')}
          </p>
        )}
        <OAuthProviders
          status={props.status}
          redirectTo={props.redirectTo}
          showDivider={false}
        />
      </div>
    )
  }

  return props.children
}
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
