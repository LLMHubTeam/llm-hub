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

  it('marks the site OIDC only when password registration is off and OIDC is the only provider', () => {
    expect(getOidcEntry(oidcOnlyStatus, 'sign-in', '')).toEqual({
      oidcOnly: true,
      autoStart: false,
    })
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

    expect(getOidcEntry(status, 'sign-in', '').oidcOnly).toBe(false)
  })

  it('returns no OIDC entry before the status loads', () => {
    expect(getOidcEntry(null, 'sign-in', '?auto_oidc=true')).toEqual({
      oidcOnly: false,
      autoStart: false,
    })
  })

  it('shows the full sign-in form when password_login=true is requested', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'sign-in', '?password_login=true').oidcOnly
    ).toBe(false)
  })

  it('ignores password_login=true on the sign-up page', () => {
    expect(
      getOidcEntry(oidcOnlyStatus, 'sign-up', '?password_login=true').oidcOnly
    ).toBe(true)
  })

  it('starts the redirect only when auto_oidc=true is requested', () => {
    expect(getOidcEntry(oidcOnlyStatus, 'sign-up', '?auto_oidc=true')).toEqual({
      oidcOnly: true,
      autoStart: true,
    })
  })

  it('honours the stored auto redirect preference on the sign-in page only', () => {
    window.localStorage.setItem('auto_oidc_redirect', 'true')

    expect(getOidcEntry(oidcOnlyStatus, 'sign-in', '').autoStart).toBe(true)
    expect(getOidcEntry(oidcOnlyStatus, 'sign-up', '').autoStart).toBe(false)
  })
})
