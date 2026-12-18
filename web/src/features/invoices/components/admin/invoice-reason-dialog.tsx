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
import { Textarea } from '@/components/ui/textarea'

import {
  invoiceReasonFormSchema,
  type InvoiceReasonFormValues,
} from '../../lib/schema'

interface InvoiceReasonDialogProps {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description: string
  confirmText: string
  isPending: boolean
  /** Rejects when the server refuses; the dialog then stays open. */
  onSubmit: (reason: string) => Promise<unknown>
}

/** Asks for the reason the user will see on a rejected or voided item. */
export function InvoiceReasonDialog(props: InvoiceReasonDialogProps) {
  const { t } = useTranslation()
  const form = useForm<InvoiceReasonFormValues>({
    resolver: zodResolver(invoiceReasonFormSchema),
    defaultValues: { reason: '' },
  })

  useEffect(() => {
    if (props.open) form.reset({ reason: '' })
  }, [props.open, form])

  const submit = async (values: InvoiceReasonFormValues) => {
    try {
      await props.onSubmit(values.reason)
    } catch {
      // The shared mutation handler already reported the failure.
      return
    }
    props.onOpenChange(false)
  }

  return (
    <ConfirmDialog
      open={props.open}
      onOpenChange={props.onOpenChange}
      title={props.title}
      desc={props.description}
      confirmText={props.confirmText}
      destructive
      isLoading={props.isPending}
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
            name='reason'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Reason')}</FormLabel>
                <FormControl>
                  <Textarea {...field} rows={3} maxLength={200} />
                </FormControl>
                <FormDescription>
                  {t('The user sees this reason.')}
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
