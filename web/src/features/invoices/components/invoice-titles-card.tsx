import { Building2, Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
import { EmptyState } from '@/components/empty-state'
import { ErrorState } from '@/components/error-state'
import { LoadingState } from '@/components/loading-state'
import { StatusBadge } from '@/components/status-badge'
import { Badge } from '@/components/ui/badge'
import { Button } from '@/components/ui/button'
import { TitledCard } from '@/components/ui/titled-card'

import { getInvoiceTitleLicense } from '../api'
import { INVOICE_TITLE_STATUS_CONFIG } from '../constants'
import { useDeleteInvoiceTitle } from '../hooks/use-invoices'
import { openInvoiceLicense } from '../lib/license'
import type { InvoiceTitle } from '../types'
import { InvoiceTitleDialog } from './invoice-title-dialog'

interface InvoiceTitlesCardProps {
  titles: InvoiceTitle[]
  loading?: boolean
  error?: boolean
  onRetry?: () => void
}

export function InvoiceTitlesCard(props: InvoiceTitlesCardProps) {
  const { t } = useTranslation()
  const deleteTitle = useDeleteInvoiceTitle()
  const [dialogOpen, setDialogOpen] = useState(false)
  const [editing, setEditing] = useState<InvoiceTitle | null>(null)
  const [deleting, setDeleting] = useState<InvoiceTitle | null>(null)

  const openCreate = () => {
    setEditing(null)
    setDialogOpen(true)
  }

  const openEdit = (title: InvoiceTitle) => {
    setEditing(title)
    setDialogOpen(true)
  }

  const confirmDelete = async () => {
    if (!deleting) return
    try {
      await deleteTitle.mutateAsync(deleting.id)
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    setDeleting(null)
  }

  let content
  if (props.loading) {
    content = <LoadingState />
  } else if (props.error) {
    content = <ErrorState onRetry={props.onRetry} />
  } else if (props.titles.length === 0) {
    content = (
      <EmptyState
        icon={Building2}
        title={t('No invoice titles yet')}
        description={t(
          'Add the organization you want to invoice. A business license or registration certificate is optional.'
        )}
        action={
          <Button onClick={openCreate}>
            <Plus className='h-4 w-4' aria-hidden='true' />
            {t('Add invoice title')}
          </Button>
        }
      />
    )
  } else {
    content = (
      <ul className='divide-y rounded-lg border'>
        {props.titles.map((title) => {
          const status = INVOICE_TITLE_STATUS_CONFIG[title.verify_status]
          return (
            <li
              key={title.id}
              className='flex flex-col gap-3 p-4 sm:flex-row sm:items-center sm:justify-between'
            >
              <div className='min-w-0 space-y-1'>
                <div className='flex flex-wrap items-center gap-2'>
                  <span className='font-medium break-all'>{title.name}</span>
                  {title.is_default && (
                    <Badge variant='secondary'>{t('Default')}</Badge>
                  )}
                  {status && (
                    <StatusBadge
                      label={t(status.labelKey)}
                      variant={status.variant}
                      size='sm'
                    />
                  )}
                </div>
                <div className='text-muted-foreground font-mono text-xs'>
                  {title.tax_id}
                </div>
                {title.verify_status === 'rejected' && (
                  <div className='text-destructive text-xs'>
                    {t('Review rejected: {{reason}}', {
                      reason: title.reject_reason || t('No reason given'),
                    })}
                  </div>
                )}
              </div>
              <div className='flex shrink-0 flex-wrap gap-2'>
                {title.license_attachment_id > 0 && (
                  <Button
                    variant='ghost'
                    size='sm'
                    onClick={() =>
                      void openInvoiceLicense(() =>
                        getInvoiceTitleLicense(title.id)
                      )
                    }
                  >
                    {t('View certificate')}
                  </Button>
                )}
                <Button
                  variant='outline'
                  size='sm'
                  onClick={() => openEdit(title)}
                >
                  {t('Edit')}
                </Button>
                <Button
                  variant='ghost'
                  size='sm'
                  className='text-destructive'
                  onClick={() => setDeleting(title)}
                >
                  {t('Delete')}
                </Button>
              </div>
            </li>
          )
        })}
      </ul>
    )
  }

  return (
    <>
      <TitledCard
        title={t('Invoice titles')}
        description={t(
          'Organizations you can invoice, each reviewed on its own'
        )}
        icon={<Building2 className='h-4 w-4' aria-hidden='true' />}
        iconTone='info'
        disableHoverEffect
        action={
          props.titles.length > 0 ? (
            <Button
              variant='outline'
              size='sm'
              onClick={openCreate}
              className='w-full gap-2 sm:w-auto'
            >
              <Plus className='h-4 w-4' aria-hidden='true' />
              {t('Add invoice title')}
            </Button>
          ) : null
        }
      >
        {content}
      </TitledCard>

      <InvoiceTitleDialog
        open={dialogOpen}
        onOpenChange={setDialogOpen}
        title={editing}
      />

      <ConfirmDialog
        open={deleting != null}
        onOpenChange={(open) => {
          if (!open) setDeleting(null)
        }}
        title={t('Delete invoice title')}
        desc={t('Delete the invoice title {{name}}?', {
          name: deleting?.name ?? '',
        })}
        confirmText={t('Delete')}
        destructive
        isLoading={deleteTitle.isPending}
        handleConfirm={() => void confirmDelete()}
      />
    </>
  )
}
