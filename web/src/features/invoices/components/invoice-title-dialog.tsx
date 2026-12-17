import { zodResolver } from '@hookform/resolvers/zod'
import { useState } from 'react'
import { useForm, useWatch } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { Dialog } from '@/components/dialog'
import { Alert, AlertDescription } from '@/components/ui/alert'
import { Button } from '@/components/ui/button'
import { Checkbox } from '@/components/ui/checkbox'
import {
  Form,
  FormControl,
  FormDescription,
  FormField,
  FormItem,
  FormLabel,
  FormMessage,
} from '@/components/ui/form'
import { Input } from '@/components/ui/input'

import { INVOICE_LICENSE_ACCEPT } from '../constants'
import { useSaveInvoiceTitle } from '../hooks/use-invoices'
import {
  invoiceTitleFormSchema,
  normalizeTaxId,
  validateLicenseFile,
  type InvoiceTitleFormInput,
  type InvoiceTitleFormValues,
} from '../lib/schema'
import type { InvoiceTitle, InvoiceTitlePayload } from '../types'

const FORM_ID = 'invoice-title-form'

interface InvoiceTitleDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  /** The title to edit; omitted to create one. */
  title?: InvoiceTitle | null
}

function toFormValues(title?: InvoiceTitle | null): InvoiceTitleFormInput {
  return {
    name: title?.name ?? '',
    tax_id: title?.tax_id ?? '',
    address: title?.address ?? '',
    phone: title?.phone ?? '',
    bank_name: title?.bank_name ?? '',
    bank_account: title?.bank_account ?? '',
    is_default: title?.is_default ?? false,
  }
}

export function InvoiceTitleDialog(props: InvoiceTitleDialogProps) {
  const { t } = useTranslation()
  const saveTitle = useSaveInvoiceTitle()
  const editing = props.title != null

  const close = () => {
    if (saveTitle.isPending) return
    props.onOpenChange(false)
  }

  return (
    <Dialog
      open={props.open}
      onOpenChange={(open) => {
        if (!open) close()
      }}
      title={editing ? t('Edit invoice title') : t('Add invoice title')}
      description={t(
        'Only company titles are supported. The business license is reviewed before the first invoice is issued.'
      )}
      contentClassName='sm:max-w-xl'
      contentHeight='auto'
      footer={
        <>
          <Button
            type='button'
            variant='outline'
            disabled={saveTitle.isPending}
            onClick={close}
          >
            {t('Cancel')}
          </Button>
          <Button type='submit' form={FORM_ID} disabled={saveTitle.isPending}>
            {t('Save')}
          </Button>
        </>
      }
    >
      {/* The dialog unmounts its content when closed, so every opening
          starts from the title's current values and no selected file. */}
      <InvoiceTitleForm
        title={props.title}
        onSave={async (payload) => {
          await saveTitle.mutateAsync({ id: props.title?.id, payload })
          props.onOpenChange(false)
        }}
      />
    </Dialog>
  )
}

interface InvoiceTitleFormProps {
  title?: InvoiceTitle | null
  /** Rejects when saving fails; the shared mutation handler reports it. */
  onSave: (payload: InvoiceTitlePayload) => Promise<void>
}

function InvoiceTitleForm(props: InvoiceTitleFormProps) {
  const { t } = useTranslation()
  const [license, setLicense] = useState<File | null>(null)
  const [licenseError, setLicenseError] = useState<string | null>(null)

  const form = useForm<InvoiceTitleFormInput, unknown, InvoiceTitleFormValues>({
    resolver: zodResolver(invoiceTitleFormSchema),
    defaultValues: toFormValues(props.title),
  })

  const [name, taxId] = useWatch({
    control: form.control,
    name: ['name', 'tax_id'],
  })
  const editing = props.title != null
  const identityChanged =
    editing &&
    (name.trim() !== props.title?.name ||
      normalizeTaxId(taxId) !== props.title?.tax_id)
  const licenseRequired =
    !editing || identityChanged || props.title?.verify_status === 'rejected'

  let licenseHint = t('JPG, PNG or PDF, up to 2 MB')
  if (licenseError) {
    licenseHint = t(licenseError)
  } else if (license) {
    licenseHint = t('Selected: {{name}}', { name: license.name })
  }

  const submit = async (values: InvoiceTitleFormValues) => {
    if (licenseRequired && !license) {
      setLicenseError('Upload the business license of this company')
      return
    }
    try {
      await props.onSave({ ...values, license })
    } catch {
      // The shared mutation handler already reported the failure.
    }
  }

  const pickLicense = (file: File | undefined) => {
    if (!file) return
    const error = validateLicenseFile(file)
    setLicenseError(error)
    setLicense(error ? null : file)
  }

  return (
    <Form {...form}>
      <form
        id={FORM_ID}
        className='space-y-4 py-2'
        onSubmit={(event) => {
          // Report a missing license together with the field errors.
          if (licenseRequired && !license) {
            setLicenseError('Upload the business license of this company')
          }
          void form.handleSubmit(submit)(event)
        }}
      >
        {props.title?.verify_status === 'rejected' && (
          <Alert variant='destructive'>
            <AlertDescription>
              {t('Review rejected: {{reason}}', {
                reason: props.title.reject_reason || t('No reason given'),
              })}
            </AlertDescription>
          </Alert>
        )}
        <FormField
          control={form.control}
          name='name'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Company name')}</FormLabel>
              <FormControl>
                <Input {...field} autoComplete='organization' />
              </FormControl>
              <FormMessage />
            </FormItem>
          )}
        />
        <FormField
          control={form.control}
          name='tax_id'
          render={({ field }) => (
            <FormItem>
              <FormLabel>{t('Unified social credit code')}</FormLabel>
              <FormControl>
                <Input
                  {...field}
                  autoComplete='off'
                  spellCheck={false}
                  maxLength={24}
                  className='font-mono uppercase'
                />
              </FormControl>
              <FormDescription>
                {t('The 18-character code on the business license')}
              </FormDescription>
              <FormMessage />
            </FormItem>
          )}
        />
        <div className='grid gap-4 sm:grid-cols-2'>
          <FormField
            control={form.control}
            name='address'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Address (optional)')}</FormLabel>
                <FormControl>
                  <Input {...field} autoComplete='street-address' />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='phone'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Phone (optional)')}</FormLabel>
                <FormControl>
                  <Input {...field} autoComplete='tel' />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='bank_name'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Bank (optional)')}</FormLabel>
                <FormControl>
                  <Input {...field} autoComplete='off' />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
          <FormField
            control={form.control}
            name='bank_account'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Bank account (optional)')}</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    autoComplete='off'
                    inputMode='numeric'
                    className='font-mono'
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />
        </div>
        <p className='text-muted-foreground text-xs'>
          {t(
            'Address, phone and bank details are optional and are printed on special VAT invoices when provided.'
          )}
        </p>
        <div className='space-y-2'>
          <label
            htmlFor='invoice-title-license'
            className='text-sm font-medium'
          >
            {licenseRequired
              ? t('Business license')
              : t('Business license (upload only to replace it)')}
          </label>
          <Input
            id='invoice-title-license'
            type='file'
            accept={INVOICE_LICENSE_ACCEPT}
            aria-invalid={licenseError ? true : undefined}
            aria-describedby='invoice-title-license-hint'
            onChange={(event) => {
              pickLicense(event.target.files?.[0])
              event.target.value = ''
            }}
          />
          <p
            id='invoice-title-license-hint'
            className={
              licenseError
                ? 'text-destructive text-xs'
                : 'text-muted-foreground text-xs'
            }
          >
            {licenseHint}
          </p>
          {editing && identityChanged && (
            <p className='text-warning text-xs'>
              {t(
                'Changing the company name or credit code needs a new business license and a new review.'
              )}
            </p>
          )}
        </div>
        <FormField
          control={form.control}
          name='is_default'
          render={({ field }) => (
            <FormItem className='flex flex-row items-center gap-2'>
              <FormControl>
                <Checkbox
                  checked={field.value}
                  onCheckedChange={(checked) =>
                    field.onChange(checked === true)
                  }
                />
              </FormControl>
              <FormLabel className='font-normal'>
                {t('Use as default title')}
              </FormLabel>
            </FormItem>
          )}
        />
      </form>
    </Form>
  )
}
