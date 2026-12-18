import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { StatusBadge } from '@/components/status-badge'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Label } from '@/components/ui/label'
import { RadioGroup, RadioGroupItem } from '@/components/ui/radio-group'
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectTrigger,
  SelectValue,
} from '@/components/ui/select'
import { Textarea } from '@/components/ui/textarea'

import {
  INVOICE_TITLE_STATUS_CONFIG,
  INVOICE_TYPE_LABEL_KEYS,
} from '../constants'
import { useCreateInvoiceRequest } from '../hooks/use-invoices'
import { formatInvoiceAmount } from '../lib/format'
import {
  invoiceRequestFormSchema,
  type InvoiceRequestFormValues,
} from '../lib/schema'
import type { InvoiceOverview, InvoiceTitle, InvoiceType } from '../types'

const FORM_ID = 'invoice-request-form'

interface InvoiceRequestDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  tradeNos: string[]
  amountCents: number
  titles: InvoiceTitle[]
  overview?: InvoiceOverview
  onSubmitted: () => void
  onAddTitle: () => void
}

export function InvoiceRequestDialog(props: InvoiceRequestDialogProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const createRequest = useCreateInvoiceRequest()
  const usableTitles = props.titles.filter(
    (title) => title.verify_status !== 'rejected'
  )
  const defaultTitle =
    usableTitles.find((title) => title.is_default) ?? usableTitles[0]
  const defaultTitleId = defaultTitle ? String(defaultTitle.id) : ''
  const specialEnabled = props.overview?.special_invoice_enabled === true
  const email = props.overview?.email ?? ''

  const form = useForm<InvoiceRequestFormValues>({
    resolver: zodResolver(invoiceRequestFormSchema),
    defaultValues: {
      title_id: defaultTitleId,
      invoice_type: 'normal',
      remark: '',
    },
  })

  useEffect(() => {
    if (!props.open) return
    form.reset({ title_id: defaultTitleId, invoice_type: 'normal', remark: '' })
  }, [props.open, defaultTitleId, form])

  const close = () => {
    if (createRequest.isPending) return
    props.onOpenChange(false)
  }

  const submit = async (values: InvoiceRequestFormValues) => {
    try {
      await createRequest.mutateAsync({
        trade_nos: props.tradeNos,
        title_id: Number(values.title_id),
        invoice_type: values.invoice_type,
        remark: values.remark,
      })
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    props.onSubmitted()
    props.onOpenChange(false)
  }

  const invoiceTypes: InvoiceType[] = specialEnabled
    ? ['normal', 'special']
    : ['normal']
  const canSubmit = email !== '' && usableTitles.length > 0

  return (
    <Dialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) close()
      }}
      title={t('Request invoice')}
      contentClassName='sm:max-w-lg'
      contentHeight='auto'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            disabled={createRequest.isPending}
            onClick={close}
          >
            {t('Cancel')}
          </Button>
          <Button
            type='submit'
            form={FORM_ID}
            disabled={!canSubmit || createRequest.isPending}
          >
            {t('Submit invoice request')}
          </Button>
        </>
      }
    >
      <Form {...form}>
        <form
          id={FORM_ID}
          className='space-y-4 py-2'
          onSubmit={form.handleSubmit(submit)}
        >
          <dl className='bg-muted/40 grid grid-cols-[auto_1fr] gap-x-4 gap-y-2 rounded-lg p-3 text-sm'>
            <dt className='text-muted-foreground'>{t('Amount')}</dt>
            <dd className='font-mono font-semibold tabular-nums'>
              {formatInvoiceAmount(props.amountCents, language)}
            </dd>
            <dt className='text-muted-foreground'>{t('Orders')}</dt>
            <dd>{props.tradeNos.length}</dd>
            <dt className='text-muted-foreground'>{t('Invoice item')}</dt>
            <dd className='break-all'>{props.overview?.item_name}</dd>
            <dt className='text-muted-foreground'>{t('Sent to')}</dt>
            <dd className='break-all'>{email || '-'}</dd>
          </dl>

          {email === '' && (
            <Alert variant='destructive'>
              <AlertDescription>
                {t(
                  'Bind an email address to your account before requesting an invoice'
                )}
              </AlertDescription>
            </Alert>
          )}

          {usableTitles.length === 0 ? (
            <Alert>
              <AlertDescription className='flex flex-col gap-2 sm:flex-row sm:items-center sm:justify-between'>
                <span>{t('Add an invoice title first.')}</span>
                <Button
                  type='button'
                  size='sm'
                  variant='outline'
                  onClick={props.onAddTitle}
                >
                  {t('Add invoice title')}
                </Button>
              </AlertDescription>
            </Alert>
          ) : (
            <FormField
              control={form.control}
              name='title_id'
              render={({ field }) => (
                <FormItem>
                  <FormLabel>{t('Invoice title')}</FormLabel>
                  <Select
                    items={usableTitles.map((title) => ({
                      value: String(title.id),
                      label: title.name,
                    }))}
                    value={field.value}
                    onValueChange={(value) => field.onChange(value ?? '')}
                  >
                    <FormControl>
                      <SelectTrigger className='w-full'>
                        <SelectValue placeholder={t('Select a title')} />
                      </SelectTrigger>
                    </FormControl>
                    <SelectContent alignItemWithTrigger={false}>
                      <SelectGroup>
                        {usableTitles.map((title) => {
                          const status =
                            INVOICE_TITLE_STATUS_CONFIG[title.verify_status]
                          return (
                            <SelectItem key={title.id} value={String(title.id)}>
                              <span className='truncate'>{title.name}</span>
                              <StatusBadge
                                label={t(status.labelKey)}
                                variant={status.variant}
                                size='sm'
                              />
                            </SelectItem>
                          )
                        })}
                      </SelectGroup>
                    </SelectContent>
                  </Select>
                  <FormMessage />
                </FormItem>
              )}
            />
          )}

          <FormField
            control={form.control}
            name='invoice_type'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Invoice type')}</FormLabel>
                <FormControl>
                  <RadioGroup
                    value={field.value}
                    onValueChange={(value) => field.onChange(value)}
                    className='grid gap-2 sm:grid-cols-2'
                  >
                    {invoiceTypes.map((type) => (
                      <Label
                        key={type}
                        htmlFor={`invoice-type-${type}`}
                        className='hover:bg-muted/30 flex cursor-pointer items-center gap-2 rounded-lg border px-3 py-2 font-normal'
                      >
                        <RadioGroupItem
                          id={`invoice-type-${type}`}
                          value={type}
                        />
                        {t(INVOICE_TYPE_LABEL_KEYS[type])}
                      </Label>
                    ))}
                  </RadioGroup>
                </FormControl>
                <FormDescription>
                  {t(
                    'A special VAT invoice lets a general taxpayer deduct input VAT. The tax rate follows the invoice actually issued.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='remark'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Remark (optional)')}</FormLabel>
                <FormControl>
                  <Textarea {...field} rows={2} maxLength={200} />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </form>
      </Form>
    </Dialog>
  )
}
