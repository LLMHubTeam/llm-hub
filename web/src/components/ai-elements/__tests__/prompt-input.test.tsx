import { fireEvent, render, screen, waitFor } from '@testing-library/react'
import { afterEach, expect, it, vi } from 'vitest'

import {
  PromptInput,
  PromptInputAttachments,
  PromptInputProvider,
  PromptInputTextarea,
} from '../prompt-input'

afterEach(() => vi.unstubAllGlobals())

it('keeps the draft and attachment for retry when reading the file fails', async () => {
  const file = new File(['hello'], 'message.txt', { type: 'text/plain' })
  const read = vi
    .fn()
    .mockRejectedValueOnce(new Error('File unavailable'))
    .mockResolvedValue({ blob: async () => file })
  vi.stubGlobal('fetch', read)
  vi.stubGlobal(
    'URL',
    class extends URL {
      static createObjectURL() {
        return 'blob:message'
      }
      static revokeObjectURL() {}
    }
  )
  const onSubmit = vi.fn()
  const onError = vi.fn()
  render(
    <PromptInputProvider initialInput='Send this file'>
      <PromptInput onSubmit={onSubmit} onError={onError}>
        <PromptInputAttachments>
          {(file) => file.filename}
        </PromptInputAttachments>
        <PromptInputTextarea />
      </PromptInput>
    </PromptInputProvider>
  )

  fireEvent.change(screen.getByLabelText('Upload files'), {
    target: { files: [file] },
  })
  const input = screen.getByRole('textbox')
  fireEvent.keyDown(input, { key: 'Enter' })

  await waitFor(() =>
    expect(onError).toHaveBeenCalledWith(
      expect.objectContaining({ code: 'file_read' })
    )
  )
  expect(onSubmit).not.toHaveBeenCalled()
  expect(input).toHaveValue('Send this file')
  expect(screen.getByText('message.txt')).toBeInTheDocument()

  fireEvent.keyDown(input, { key: 'Enter' })
  await waitFor(() => expect(input).toHaveValue(''))
  expect(onSubmit.mock.calls[0][0]).toEqual({
    text: 'Send this file',
    files: [
      {
        type: 'file',
        mediaType: 'text/plain',
        filename: 'message.txt',
        url: 'data:text/plain;base64,aGVsbG8=',
      },
    ],
  })
  expect(screen.queryByText('message.txt')).not.toBeInTheDocument()
})
