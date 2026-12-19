import { Link } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { useStatus } from '@/hooks/use-status'

import { AuthLayout } from '../auth-layout'
// [LLM Hub BEGIN: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
import { OidcEntryGate } from '../components/oidc-entry-gate'
import { getOidcEntry } from '../lib/oidc-entry'
// [LLM Hub END: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
import { ForgotPasswordForm } from './components/forgot-password-form'

export function ForgotPassword() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const passwordLoginEnabled =
    status?.password_login_enabled ??
    status?.data?.password_login_enabled ??
    true
  const showSignUp =
    passwordLoginEnabled &&
    !status?.self_use_mode_enabled &&
    (status?.register_enabled ?? status?.data?.register_enabled ?? true)
  // [LLM Hub BEGIN: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
  // When OIDC is the only method, accounts reset their password on the
  // provider's sign-in page, so this page goes there like the sign-in page.
  // A redirect that fails to start leaves the OIDC button, not the reset form.
  const oidcEntry = getOidcEntry(
    status,
    'forgot-password',
    window.location.search
  )
  if (oidcEntry.oidcOnly) {
    return (
      <AuthLayout>
        <div className='w-full space-y-8'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Forgot password')}
          </h2>
          <OidcEntryGate status={status} entry={oidcEntry}>
            {null}
          </OidcEntryGate>
        </div>
      </AuthLayout>
    )
  }
  // [LLM Hub END: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
  return (
    <AuthLayout>
      <div className='w-full space-y-8'>
        <div className='space-y-3'>
          <h2 className='text-center text-2xl font-semibold tracking-tight sm:text-left'>
            {t('Forgot password')}
          </h2>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {passwordLoginEnabled
              ? t(
                  'Enter your registered email and we will send you a link to reset your password.'
                )
              : t('Password login has been disabled by administrator')}
          </p>
          <p className='text-muted-foreground text-left text-sm sm:text-base'>
            {showSignUp && t("Don't have an account?")}{' '}
            <Link
              to={showSignUp ? '/sign-up' : '/sign-in'}
              className='hover:text-primary font-medium underline underline-offset-4'
            >
              {showSignUp ? t('Sign up') : t('Sign in')}
            </Link>
            .
          </p>
        </div>

        {passwordLoginEnabled && <ForgotPasswordForm className='space-y-0' />}
      </div>
    </AuthLayout>
  )
}
