import { Link } from '@tanstack/react-router'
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
import { SignUpForm } from './components/sign-up-form'

export function SignUp() {
  const { t } = useTranslation()
  const { status } = useStatus()
  // [LLM Hub BEGIN: 注册页保留登录后跳转地址] -- LLM Hub
  const search =
    typeof window !== 'undefined'
      ? new URLSearchParams(window.location.search)
      : null
  const redirect = search?.get('redirect') ?? undefined
  // [LLM Hub END: 注册页保留登录后跳转地址] -- LLM Hub
  // [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub
  // When OIDC is the only method, the page goes straight to the provider's
  // registration page, which also shows its terms.
  const oidcEntry = getOidcEntry(status, 'sign-up', window.location.search)
  // [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub

  return (
    <AuthLayout>
      <div className='w-full space-y-8'>
        <div className='space-y-2'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Create an account')}
          </h2>
          {/* [LLM Hub BEGIN: 仅 OIDC 注册与登录] -- LLM Hub */}
          {!oidcEntry.oidcOnly && (
            <p className='text-muted-foreground text-left text-sm sm:text-base'>
              {t('Already have an account?')}{' '}
              <Link
                to='/sign-in'
                className='hover:text-primary font-medium underline underline-offset-4'
              >
                {t('Sign in')}
              </Link>
              .
            </p>
          )}
        </div>

        {/* 原上游代码: <SignUpForm redirectTo={redirect} /> 与无条件的 TermsFooter */}
        <OidcEntryGate
          status={status}
          entry={oidcEntry}
          signup
          redirectTo={redirect}
        >
          <SignUpForm redirectTo={redirect} />
        </OidcEntryGate>

        {!oidcEntry.oidcOnly && (
          <TermsFooter
            variant='sign-up'
            status={status}
            className='text-center'
          />
        )}
        {/* [LLM Hub END: 仅 OIDC 注册与登录] -- LLM Hub */}
      </div>
    </AuthLayout>
  )
}
