import { zodResolver } from '@hookform/resolvers/zod'
import { useEffect, useMemo } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import * as z from 'zod'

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
import { useStatus } from '@/hooks/use-status'

import {
  SettingsForm,
  SettingsSwitchContent,
  SettingsSwitchItem,
} from '../components/settings-form-layout'
import { SettingsPageFormActions } from '../components/settings-page-context'
import { SettingsSection } from '../components/settings-section'
import { useUpdateOption } from '../hooks/use-update-option'
import { removeTrailingSlash } from './utils'

const createChatwootSchema = (t: (key: string) => string) =>
  z.object({
    chatwoot: z.object({
      enabled: z.boolean(),
      base_url: z
        .string()
        .refine(
          (value) =>
            !value.trim() || /^https?:\/\/[^/?#]+\/?$/.test(value.trim()),
          t('Enter the address of the Chatwoot site, without a path')
        ),
      website_token: z.string(),
      identifier_prefix: z
        .string()
        .refine(
          (value) => /^[a-z0-9_-]{0,32}$/.test(value.trim()),
          t('Use up to 32 lowercase letters, digits, hyphens or underscores')
        ),
      hmac_secret: z.string(),
    }),
  })

type ChatwootFormValues = z.infer<ReturnType<typeof createChatwootSchema>>

type ChatwootSettingsSectionProps = {
  defaultValues: {
    'chatwoot.enabled': boolean
    'chatwoot.base_url': string
    'chatwoot.website_token': string
    'chatwoot.identifier_prefix': string
  }
}

export function ChatwootSettingsSection(props: ChatwootSettingsSectionProps) {
  const { t } = useTranslation()
  const { status } = useStatus()
  const updateOption = useUpdateOption()
  const formDefaults = useMemo<ChatwootFormValues>(
    () => ({
      chatwoot: {
        enabled: props.defaultValues['chatwoot.enabled'],
        base_url: props.defaultValues['chatwoot.base_url'],
        website_token: props.defaultValues['chatwoot.website_token'],
        identifier_prefix: props.defaultValues['chatwoot.identifier_prefix'],
        // The secret is never sent to the browser; blank keeps the stored one.
        hmac_secret: '',
      },
    }),
    [props.defaultValues]
  )
  const form = useForm<ChatwootFormValues>({
    resolver: zodResolver(createChatwootSchema(t)),
    defaultValues: formDefaults,
  })

  useEffect(() => {
    form.reset(formDefaults)
  }, [formDefaults, form])

  const onSubmit = async (values: ChatwootFormValues) => {
    const secret = values.chatwoot.hmac_secret.trim()
    // Enabling is saved last, once the address and token it needs are stored.
    const changes = [
      ['chatwoot.base_url', removeTrailingSlash(values.chatwoot.base_url)],
      ['chatwoot.website_token', values.chatwoot.website_token.trim()],
      ['chatwoot.identifier_prefix', values.chatwoot.identifier_prefix.trim()],
      ['chatwoot.enabled', values.chatwoot.enabled],
    ] as const
    if (secret) {
      await updateOption.mutateAsync({
        key: 'chatwoot.hmac_secret',
        value: secret,
      })
      form.setValue('chatwoot.hmac_secret', '')
    }
    for (const [key, value] of changes) {
      if (value === props.defaultValues[key]) continue
      await updateOption.mutateAsync({ key, value })
    }
  }

  return (
    <SettingsSection title={t('Customer support chat')}>
      <Form {...form}>
        <SettingsForm onSubmit={form.handleSubmit(onSubmit)} autoComplete='off'>
          <SettingsPageFormActions
            onSave={form.handleSubmit(onSubmit)}
            isSaving={updateOption.isPending}
            saveLabel='Save customer support chat settings'
          />
          <FormField
            control={form.control}
            name='chatwoot.enabled'
            render={({ field }) => (
              <SettingsSwitchItem>
                <SettingsSwitchContent>
                  <FormLabel>{t('Show the Chatwoot chat widget')}</FormLabel>
                  <FormDescription>
                    {t(
                      'Visitors can chat without signing in. The launcher is hidden on the playground and chat pages, where the account menu still opens it.'
                    )}
                  </FormDescription>
                </SettingsSwitchContent>
                <FormControl>
                  <Switch
                    checked={field.value}
                    onCheckedChange={field.onChange}
                  />
                </FormControl>
              </SettingsSwitchItem>
            )}
          />

          <FormField
            control={form.control}
            name='chatwoot.base_url'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Chatwoot URL')}</FormLabel>
                <FormControl>
                  <Input
                    type='url'
                    inputMode='url'
                    placeholder='https://chat.example.com'
                    autoComplete='off'
                    {...field}
                  />
                </FormControl>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='chatwoot.website_token'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Website token')}</FormLabel>
                <FormControl>
                  <Input autoComplete='off' {...field} />
                </FormControl>
                <FormDescription>
                  {t(
                    'The websiteToken in the inbox installation code. It is public.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='chatwoot.identifier_prefix'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Contact identifier prefix')}</FormLabel>
                <FormControl>
                  <Input placeholder='llmhub' autoComplete='off' {...field} />
                </FormControl>
                <FormDescription>
                  {t(
                    'Signed-in users appear in Chatwoot as prefix:user ID. Give each site that shares a Chatwoot account its own prefix, and keep it unchanged afterwards.'
                  )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />

          <FormField
            control={form.control}
            name='chatwoot.hmac_secret'
            render={({ field }) => (
              <FormItem>
                <FormLabel>{t('Identity validation secret')}</FormLabel>
                <FormControl>
                  <Input
                    type='password'
                    placeholder={t('Enter new key to update')}
                    autoComplete='new-password'
                    {...field}
                  />
                </FormControl>
                <FormDescription>
                  {status?.chatwoot_identity_enabled
                    ? t(
                        'Signed-in users are identified to Chatwoot. Leave blank to keep the existing secret.'
                      )
                    : t(
                        'The inbox HMAC token from Chatwoot. Signed-in users are identified only when this secret and the prefix are both set.'
                      )}
                </FormDescription>
                <FormMessage />
              </FormItem>
            )}
          />
        </SettingsForm>
      </Form>
    </SettingsSection>
  )
}
