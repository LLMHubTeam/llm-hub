import { Headset } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

import { useSupportChat } from '../hooks/use-support-chat'

/**
 * Console header entry to the support chat. The launcher bubble is hidden on
 * console pages, so this keeps support one click away without covering
 * page controls.
 */
export function SupportChatHeaderButton() {
  const { t } = useTranslation()
  const supportChat = useSupportChat()
  if (!supportChat.available) return null
  return (
    <Button
      variant='ghost'
      size='icon'
      className='size-9'
      aria-label={t('Contact support')}
      title={t('Contact support')}
      onClick={supportChat.open}
    >
      <Headset className='size-[1.2rem]' aria-hidden='true' />
    </Button>
  )
}
