import { handleServerError } from '@/lib/handle-server-error'

/**
 * Opens a business license or registration certificate in a new tab. The tab is opened before the
 * download so pop-up blockers treat it as part of the click.
 */
export async function openInvoiceLicense(
  load: () => Promise<Blob>
): Promise<void> {
  const viewer = window.open('', '_blank')
  if (viewer) viewer.opener = null
  try {
    const blob = await load()
    const url = URL.createObjectURL(blob)
    if (viewer) {
      viewer.location.href = url
    } else {
      window.open(url, '_blank', 'noopener')
    }
    window.setTimeout(() => URL.revokeObjectURL(url), 60_000)
  } catch (error) {
    viewer?.close()
    handleServerError(error)
  }
}
