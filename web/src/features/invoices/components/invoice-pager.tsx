import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'

interface InvoicePagerProps {
  page: number
  pageSize: number
  total: number
  onPageChange: (page: number) => void
}

/**
 * Previous/next pagination for the invoice lists, which render through
 * StaticDataTable; the shared DataTablePagination needs a TanStack table.
 */
export function InvoicePager(props: InvoicePagerProps) {
  const { t } = useTranslation()
  const pageCount = Math.max(1, Math.ceil(props.total / props.pageSize))
  if (pageCount <= 1) return null

  return (
    <nav
      className='flex items-center justify-end gap-2 text-sm'
      aria-label={t('Pagination')}
    >
      <Button
        variant='outline'
        size='sm'
        disabled={props.page <= 1}
        onClick={() => props.onPageChange(props.page - 1)}
      >
        {t('Previous')}
      </Button>
      <span className='text-muted-foreground tabular-nums'>
        {props.page} / {pageCount}
      </span>
      <Button
        variant='outline'
        size='sm'
        disabled={props.page >= pageCount}
        onClick={() => props.onPageChange(props.page + 1)}
      >
        {t('Next')}
      </Button>
    </nav>
  )
}
