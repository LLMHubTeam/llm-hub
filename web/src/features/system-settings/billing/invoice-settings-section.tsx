import { zodResolver } from '@hookform/resolvers/zod'
import { useForm, useWatch, type Resolver } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'
import { z } from 'zod'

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
import { Switch } from '@/components/ui/switch'
import { formatTimestampToDate } from '@/lib/format'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'

const schema = z.object({
  enabled: z.boolean(),
  specialInvoiceEnabled: z.boolean(),
  graceDays: z.coerce
    .number()
    .int()
    .min(0, 'Grace days must be between 0 and 365')
    .max(365, 'Grace days must be between 0 and 365'),
  itemName: z
    .string()
    .trim()
    .min(1, 'Enter the invoice item name, up to 100 characters')
    .max(100, 'Enter the invoice item name, up to 100 characters'),
})

type Values = z.infer<typeof schema>

interface InvoiceSettingsSectionProps {
  defaultValues: Values
  /** Unix seconds when invoicing was first enabled, 0 if never. */
  enabledAt: number
}

export function InvoiceSettingsSection(props: InvoiceSettingsSectionProps) {
  const { t } = useTranslation()
  const updateOption = useUpdateOption()

  const form = useForm<Values>({
    resolver: zodResolver(schema) as unknown as Resolver<Values>,
    defaultValues: props.defaultValues,
  })

  const { isDirty, isSubmitting } = form.formState
  const enabled = useWatch({ control: form.control, name: 'enabled' })

  async function onSubmit(values: Values) {
    const updates: Array<{ key: string; value: string }> = []
    if (values.enabled !== props.defaultValues.enabled) {
      updates.push({
        key: 'invoice_setting.enabled',
        value: String(values.enabled),
      })
    }
    if (
      values.specialInvoiceEnabled !== props.defaultValues.specialInvoiceEnabled
    ) {
      updates.push({
        key: 'invoice_setting.special_invoice_enabled',
        value: String(values.specialInvoiceEnabled),
      })
    }
    if (values.graceDays !== props.defaultValues.graceDays) {
      updates.push({
        key: 'invoice_setting.grace_days',
        value: String(values.graceDays),
      })
    }
    if (values.itemName !== props.defaultValues.itemName) {
      updates.push({ key: 'invoice_setting.item_name', value: values.itemName })
    }

    if (updates.length === 0) {
      toast.info(t('No changes to save'))
      return
    }
    for (const update of updates) {
      await updateOption.mutateAsync(update)
    }
    form.reset(values)
  }

  const disabled = updateOption.isPending || isSubmitting

  return (
    <SettingsSection title={t('Invoice Settings')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)} autoComplete='off'>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={disabled}
            isSaveDisabled={!isDirty}
            saveLabel='Save invoice settings'
          />
          <FormField
            control={form.control}
            name='enabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Enable self-service invoices')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Users can request digital invoices for orders paid through Epay. Only orders paid after the feature is first enabled can be invoiced.'
                    )}
                  </FormDescription>
                  <FormDescription>
                    {props.enabledAt > 0
                      ? t('First enabled at {{time}}', {
                          time: formatTimestampToDate(props.enabledAt),
                        })
                      : t('Not enabled yet')}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                    disabled={disabled}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          {enabled && (
            <>
              <FormField
                control={form.control}
                name='specialInvoiceEnabled'
                render={({ field }) => (
                  <SettingsSwitchItem>
                    <SettingsSwitchContent>
                      <FormLabel>{t('Allow special VAT invoices')}</FormLabel>
                      <FormDescription>
                        {t(
                          'Users can choose a digital special VAT invoice in addition to a general invoice'
                        )}
                      </FormDescription>
                    </SettingsSwitchContent>
                    <FormControl>
                      <Switch
                        checked={field.value}
                        onCheckedChange={field.onChange}
                        disabled={disabled}
                      />
                    </FormControl>
                  </SettingsSwitchItem>
                )}
              />
              <div className='grid gap-6 sm:grid-cols-2'>
                <FormField
                  control={form.control}
                  name='graceDays'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Grace days after year end')}</FormLabel>
                      <FormControl>
                        <Input type='number' min={0} max={365} {...field} />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Orders of a year can be invoiced until January 1 of the next year plus this many days, in Beijing time'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
                <FormField
                  control={form.control}
                  name='itemName'
                  render={({ field }) => (
                    <FormItem>
                      <FormLabel>{t('Invoice item name')}</FormLabel>
                      <FormControl>
                        <Input maxLength={100} {...field} />
                      </FormControl>
                      <FormDescription>
                        {t(
                          'Shown to users and printed on invoices. The part between asterisks must match the tax classification code used when issuing.'
                        )}
                      </FormDescription>
                      <FormMessage />
                    </FormItem>
                  )}
                />
              </div>
            </>
          )}
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
