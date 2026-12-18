import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'

import { ConfirmDialog } from '@/components/confirm-dialog'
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

import { useIssueInvoice } from '../../hooks/use-invoice-admin'
import { formatInvoiceAmount } from '../../lib/format'
import {
  invoiceIssueFormSchema,
  type InvoiceIssueFormInput,
  type InvoiceIssueFormValues,
} from '../../lib/schema'
import type { AdminInvoice } from '../../types'

interface InvoiceIssueDialogProps {
  invoice: AdminInvoice | null
  onOpenChange: (open: boolean) => void
}

/** Records the number of an invoice issued in the tax bureau system. */
export function InvoiceIssueDialog(props: InvoiceIssueDialogProps) {
  const { t, i18n } = useTranslation()
  const language = i18n.resolvedLanguage || i18n.language
  const issue = useIssueInvoice()
  const open = props.invoice != null
  const form = useForm<InvoiceIssueFormInput, unknown, InvoiceIssueFormValues>({
    resolver: zodResolver(invoiceIssueFormSchema),
    defaultValues: { invoice_number: '' },
  })

  useEffect(() => {
    if (open) form.reset({ invoice_number: '' })
  }, [open, form])

  const submit = async (values: InvoiceIssueFormValues) => {
    if (!props.invoice) return
    try {
      await issue.mutateAsync({
        id: props.invoice.id,
        invoiceNumber: values.invoice_number,
      })
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    props.onOpenChange(false)
  }

  return (
    <ConfirmDialog
      open={open}
      onOpenChange={props.onOpenChange}
      title={t('Mark as issued')}
      desc={
        props.invoice
          ? t(
              'Record the invoice issued to {{name}} for {{amount}}. Send it to {{email}} yourself.',
              {
                name: props.invoice.buyer_name,
                amount: formatInvoiceAmount(
                  props.invoice.amount_cents,
                  language
                ),
                email: props.invoice.receive_email,
              }
            )
          : ''
      }
      confirmText={t('Mark as issued')}
      isLoading={issue.isPending}
      handleConfirm={() => void form.handleSubmit(submit)()}
    >
      <Form {...form}>
        <form
          onSubmit={(event) => {
            event.preventDefault()
            void form.handleSubmit(submit)()
          }}
        >
          <FormField
            control={form.control}
            name='invoice_number'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Invoice number')}</FormLabel>
                <FormControl>
                  <Input
                    {...field}
                    inputMode='numeric'
                    autoComplete='off'
                    className='font-mono'
                  />
                </FormControl>
                <FormDescription>
                  {t('The 20-digit number printed on the digital invoice')}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </form>
      </Form>
    </ConfirmDialog>
  )
}
