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
  redirectTo?: string
  /** The page's own form, shown when the site is not OIDC only. */
  children: ReactNode
}

/**
 * Shows the OIDC redirect progress when it was requested, the single OIDC
 * button when OIDC is the only sign-in method, and the page's form otherwise.
 * A failed redirect falls back to the button or the form.
 */
export function OidcEntryGate(props: OidcEntryGateProps) {
  const { t } = useTranslation()
  const { handleOIDCLogin } = useOAuthLogin(props.status, props.redirectTo)
  const [autoStartFailed, setAutoStartFailed] = useState(false)
  const autoStarted = useRef(false)

  useEffect(() => {
    if (!props.entry.autoStart || autoStarted.current) return
    autoStarted.current = true
    void handleOIDCLogin().then((redirected) => {
      if (!redirected) setAutoStartFailed(true)
    })
  }, [props.entry.autoStart, handleOIDCLogin])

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
      <OAuthProviders
        status={props.status}
        redirectTo={props.redirectTo}
        showDivider={false}
      />
    )
  }

  return props.children
}
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
