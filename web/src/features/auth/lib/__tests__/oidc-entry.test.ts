import { afterEach, describe, expect, it } from 'vitest'

import type { SystemStatus } from '../../types'
import { getOidcEntry } from '../oidc-entry'

const oidcOnlyStatus = {
  password_register_enabled: false,
  password_login_enabled: true,
  oidc_enabled: true,
  oidc_authorization_endpoint: 'https://idp.example.com/login/oauth/authorize',
  oidc_client_id: 'client',
} as SystemStatus

describe('getOidcEntry', () => {
  afterEach(() => {
    window.localStorage.clear()
  })

  it('marks the site OIDC only and starts the redirect when password registration is off and OIDC is the only provider', () => {
    expect(getOidcEntry(oidcOnlyStatus, 'sign-in', '')).toEqual({
      oidcOnly: true,
      autoStart: true,
      loginFailed: false,
    })
  })

  it('does not redirect again after a failed sign-in', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'sign-in', '?login_failed=true')
    ).toEqual({ oidcOnly: true, autoStart: false, loginFailed: true })
  })

  it('reads password registration from the nested status data', () => {
    const status = {
      ...oidcOnlyStatus,
      password_register_enabled: undefined,
      data: { password_register_enabled: false },
    } as SystemStatus

    expect(getOidcEntry(status, 'sign-up', '').oidcOnly).toBe(true)
  })

  it.each([
    ['password registration is on', { password_register_enabled: true }],
    ['GitHub is enabled', { github_oauth: true }],
    ['Discord is enabled', { discord_oauth: true }],
    ['WeChat is enabled', { wechat_login: true }],
    ['LinuxDO is enabled', { linuxdo_oauth: true }],
    ['Telegram is enabled', { telegram_oauth: true }],
    ['passkey sign-in is enabled', { passkey_login: true }],
    [
      'a custom OAuth provider exists',
      { custom_oauth_providers: [{ slug: 'corp', name: 'Corp' }] },
    ],
    ['OIDC is disabled', { oidc_enabled: false }],
    ['the OIDC client id is missing', { oidc_client_id: '' }],
  ])('is not OIDC only when %s', (_name, override) => {
    const status = { ...oidcOnlyStatus, ...override } as SystemStatus

    expect(getOidcEntry(status, 'sign-in', '')).toEqual({
      oidcOnly: false,
      autoStart: false,
      loginFailed: false,
    })
  })

  it('returns no OIDC entry before the status loads', () => {
    expect(getOidcEntry(null, 'sign-in', '?auto_oidc=true')).toEqual({
      oidcOnly: false,
      autoStart: false,
      loginFailed: false,
    })
  })

  it('shows the full sign-in form without redirecting when password_login=true is requested', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'sign-in', '?password_login=true')
    ).toEqual({ oidcOnly: false, autoStart: false, loginFailed: false })
  })

  it('ignores password_login=true on the sign-up page', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'sign-up', '?password_login=true').oidcOnly
    ).toBe(true)
  })

  // [LLM Hub BEGIN: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub
  it('starts the redirect on the forgot-password page when the site is OIDC only', () => {
    expect(getOidcEntry(oidcOnlyStatus, 'forgot-password', '')).toEqual({
      oidcOnly: true,
      autoStart: true,
      loginFailed: false,
    })
  })

  it('shows the reset form on the forgot-password page when password_login=true is requested', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'forgot-password', '?password_login=true')
    ).toEqual({ oidcOnly: false, autoStart: false, loginFailed: false })
  })

  it('does not redirect the forgot-password page outside OIDC-only mode, even when auto_oidc=true or the stored preference asks for it', () => {
    const status = {
      ...oidcOnlyStatus,
      password_register_enabled: true,
    } as SystemStatus
    window.localStorage.setItem('auto_oidc_redirect', 'true')

    expect(getOidcEntry(status, 'forgot-password', '?auto_oidc=true')).toEqual({
      oidcOnly: false,
      autoStart: false,
      loginFailed: false,
    })
  })
  // [LLM Hub END: 仅 OIDC 模式下忘记密码页跳转 OIDC 登录] -- LLM Hub

  it('starts the redirect outside OIDC-only mode when auto_oidc=true is requested', () => {
    const status = {
      ...oidcOnlyStatus,
      password_register_enabled: true,
    } as SystemStatus

    expect(getOidcEntry(status, 'sign-up', '?auto_oidc=true')).toEqual({
      oidcOnly: false,
      autoStart: true,
      loginFailed: false,
    })
  })

  it('honours the stored auto redirect preference on the sign-in page only', () => {
    const status = {
      ...oidcOnlyStatus,
      password_register_enabled: true,
    } as SystemStatus
    window.localStorage.setItem('auto_oidc_redirect', 'true')

    expect(getOidcEntry(status, 'sign-in', '').autoStart).toBe(true)
    expect(getOidcEntry(status, 'sign-up', '').autoStart).toBe(false)
  })
})
