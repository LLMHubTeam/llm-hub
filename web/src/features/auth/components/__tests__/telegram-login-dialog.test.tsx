import { cleanup, render, waitFor } from '@testing-library/react'
import { afterEach, expect, test, vi } from 'vitest'

import { TelegramLoginDialog } from '../telegram-login-dialog'

afterEach(() => {
  cleanup()
  vi.restoreAllMocks()
})

test('the Telegram widget uses the selected radius at launch, including square corners, without restarting a pending login', async () => {
  const computedStyle = window.getComputedStyle.bind(window)
  let radius = '9px'
  vi.spyOn(window, 'getComputedStyle').mockImplementation((el, pseudo) => {
    if (
      el instanceof HTMLElement &&
      el.style.borderRadius === 'var(--radius-lg)'
    ) {
      return { borderTopLeftRadius: radius } as CSSStyleDeclaration
    }
    return computedStyle(el, pseudo)
  })

  const props = {
    botName: 'preview_bot',
    onAuthorization: vi.fn(),
    onOpenChange: vi.fn(),
  }
  const widget = () =>
    document.querySelector<HTMLScriptElement>(
      'script[data-telegram-login="preview_bot"]'
    )
  const { rerender } = render(
    <TelegramLoginDialog {...props} botName='' open pending={false} />
  )
  rerender(<TelegramLoginDialog {...props} open pending={false} />)
  await waitFor(() => expect(widget()).toBeInTheDocument())
  expect(widget()?.dataset.radius).toBe('9')
  const first = widget()
  radius = '0px'
  rerender(<TelegramLoginDialog {...props} open pending />)
  expect(widget()).toBe(first)
  rerender(<TelegramLoginDialog {...props} botName='' open pending={false} />)
  expect(widget()).toBeNull()
  rerender(<TelegramLoginDialog {...props} open pending={false} />)
  await waitFor(() => expect(widget()?.dataset.radius).toBe('0'))
  expect(props.onAuthorization).not.toHaveBeenCalled()
})
