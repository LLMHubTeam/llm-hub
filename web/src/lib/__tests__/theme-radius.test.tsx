import { act, renderHook } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { useThemeRadiusPx } from '../theme-radius'

afterEach(() => {
  vi.restoreAllMocks()
  document.body.removeAttribute('data-theme-preset')
  document.body.removeAttribute('data-theme-radius')
})

test('charts and skeletons follow the active preset, square corners and reset without remounting', async () => {
  // jsdom does not resolve var(). Only descendants of the app theme on
  // body should see its preset or an explicit radius preference.
  vi.spyOn(window, 'getComputedStyle').mockImplementation((element) => {
    let radius = '9px'
    if (element.closest('[data-theme-preset="underground"]')) radius = '8px'
    if (element.closest('[data-theme-radius="none"]')) radius = '0px'
    return { borderTopLeftRadius: radius } as CSSStyleDeclaration
  })
  document.body.setAttribute('data-theme-preset', 'underground')
  const { result } = renderHook(() => useThemeRadiusPx())
  expect(result.current).toBe(8)
  await act(async () => {
    document.body.setAttribute('data-theme-radius', 'none')
  })
  expect(result.current).toBe(0)
  await act(async () => {
    document.body.removeAttribute('data-theme-radius')
  })
  expect(result.current).toBe(8)
  await act(async () => {
    document.body.removeAttribute('data-theme-preset')
  })
  expect(result.current).toBe(9)
})
