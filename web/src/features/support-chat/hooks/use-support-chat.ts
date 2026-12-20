import { useCallback } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { useStatus } from '@/hooks/use-status'

import { openSupportChat } from '../lib/chatwoot-sdk'

/** Whether the site offers the Chatwoot chat, and an action that opens it. */
export function useSupportChat() {
  const { t } = useTranslation()
  const { status } = useStatus()
  const available = Boolean(
    status?.chatwoot_base_url && status?.chatwoot_website_token
  )
  const open = useCallback(() => {
    if (!openSupportChat()) {
      toast.error(t('Customer support chat is not available right now'))
    }
  }, [t])
  return { available, open }
}
