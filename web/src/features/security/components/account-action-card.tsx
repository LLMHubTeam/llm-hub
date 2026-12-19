import { Shield, Trash2 } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { Button } from '@/components/ui/button'
import { Card } from '@/components/ui/card'
import { IconBadge } from '@/components/ui/icon-badge'

import { ChangePasswordDialog } from './dialogs/change-password-dialog'
import { DeleteAccountDialog } from './dialogs/delete-account-dialog'

type AccountActionCardProps = {
  action: 'password' | 'delete'
  username: string
  hasPassword?: boolean
  // [LLM Hub BEGIN: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub
  /** Casdoor account page; when set, the password is changed there. */
  casdoorAccountUrl?: string
  // [LLM Hub END: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub
  onUpdate?: () => void
}

export function AccountActionCard(props: AccountActionCardProps) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  // [LLM Hub BEGIN: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub
  const casdoorPassword =
    props.action === 'password' && Boolean(props.casdoorAccountUrl)
  // [LLM Hub END: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub
  const actions = {
    password: {
      title: t(
        props.hasPassword === false ? 'Set Password' : 'Change Password'
      ),
      description: t(
        props.hasPassword === false
          ? 'Add a password after verifying your identity'
          : 'Update your password to keep your account secure'
      ),
      icon: Shield,
    },
    delete: {
      title: t('Delete Account'),
      description: t('Permanently delete your account and all data'),
      icon: Trash2,
    },
  }
  const action = actions[props.action]
  return (
    <>
      <Card
        data-card-hover='false'
        className={`gap-0 py-0 ${props.action === 'delete' ? 'ring-destructive/30' : ''}`}
      >
        <div className='flex items-center gap-3 px-3 py-2.5 sm:px-4'>
          <IconBadge tone='neutral' size='sm'>
            <action.icon />
          </IconBadge>
          <div className='min-w-0 flex-1 space-y-0.5'>
            <p className='text-sm font-medium'>{action.title}</p>
            <p className='text-muted-foreground text-xs'>
              {action.description}
            </p>
          </div>
          {/* [LLM Hub BEGIN: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub */}
          {casdoorPassword ? (
            <Button
              role='link'
              size='sm'
              variant='outline'
              nativeButton={false}
              render={
                <a
                  href={props.casdoorAccountUrl}
                  target='_blank'
                  rel='noopener noreferrer'
                />
              }
            >
              {action.title}
            </Button>
          ) : (
            <Button
              type='button'
              size='sm'
              variant={props.action === 'delete' ? 'destructive' : 'outline'}
              onClick={() => setOpen(true)}
            >
              {action.title}
            </Button>
          )}
          {/* [LLM Hub END: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub */}
        </div>
      </Card>
      {/* [LLM Hub BEGIN: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub */}
      {/* 原上游代码: {props.action === 'password' && ( */}
      {props.action === 'password' && !casdoorPassword && (
        <ChangePasswordDialog
          open={open}
          onOpenChange={setOpen}
          username={props.username}
          hasPassword={props.hasPassword}
          onSuccess={props.onUpdate}
        />
      )}
      {/* [LLM Hub END: Casdoor 账号在 Casdoor 中修改密码] -- LLM Hub */}
      {props.action === 'delete' && (
        <DeleteAccountDialog
          open={open}
          onOpenChange={setOpen}
          username={props.username}
        />
      )}
    </>
  )
}
