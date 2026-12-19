import { Link, useSearch } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useStatus } from '@/hooks/use-status'

import { AuthLayout } from '../auth-layout'
// [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
import { OidcEntryGate } from '../components/oidc-entry-gate'
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
import { TermsFooter } from '../components/terms-footer'
// [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
import { getOidcEntry } from '../lib/oidc-entry'
// [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub
import { UserAuthForm } from './components/user-auth-form'

export function SignIn() {
  const { t } = useTranslation()
  const { redirect } = useSearch({ from: '/(auth)/sign-in' })
  const { status } = useStatus()
  // [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
  // When OIDC is the only method, the page goes straight to the provider,
  // whose page owns registration and the legal terms, so the sign-up link
  // and the terms footer are not shown.
  const oidcEntry = getOidcEntry(status, 'sign-in', window.location.search)
  // [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub

  return (
    <AuthLayout>
      <div className='w-full space-y-8'>
        <div className='space-y-2'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Sign in')}
          </h2>
          {/* 原上游代码: {!status?.self_use_mode_enabled && status?.register_enabled !== false && ( -- LLM Hub */}
          {!oidcEntry.oidcOnly && // -- LLM Hub
            !status?.self_use_mode_enabled && // -- LLM Hub
            status?.register_enabled !== false && (
              <p className='text-muted-foreground text-left text-sm sm:text-base'>
                {t("Don't have an account?")}{' '}
                <Link
                  to='/sign-up'
                  search={redirect ? { redirect } : undefined} // -- LLM Hub
                  className='hover:text-primary font-medium underline underline-offset-4'
                >
                  {t('Sign up')}
                </Link>
                .
              </p>
            )}
        </div>

        {/* [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub */}
        {/* 原上游代码: <UserAuthForm redirectTo={redirect} /> */}
        <OidcEntryGate status={status} entry={oidcEntry} redirectTo={redirect}>
          <UserAuthForm redirectTo={redirect} />
        </OidcEntryGate>

        {!oidcEntry.oidcOnly && (
          <TermsFooter
            variant='sign-in'
            status={status}
            className='text-center'
          />
        )}
        {/* [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub */}
      </div>
    </AuthLayout>
  )
}
