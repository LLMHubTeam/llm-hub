import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

export function PerformanceRefreshNotice(props: { onRetry: () => void }) {
  const { t } = useTranslation()
  return (
    <div
      role='status'
      className='text-muted-foreground flex flex-wrap items-center gap-2 px-4 py-1.5 text-xs'
    >
      {t('Failed to query statistics')}
      <Button size='sm' variant='outline' onClick={props.onRetry}>
        {t('Retry')}
      </Button>
    </div>
  )
}
