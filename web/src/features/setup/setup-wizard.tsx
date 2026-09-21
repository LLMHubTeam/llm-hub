import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { useNavigate } from '@tanstack/react-router'
import { useEffect, useMemo, useState } from 'react'
import { useForm } from 'react-hook-form'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { ErrorState } from '@/components/error-state'
import { LanguageSwitcher } from '@/components/language-switcher'
import { LoadingState } from '@/components/loading-state'
import { Card, CardContent, CardFooter } from '@/components/ui/card'
import { Form } from '@/components/ui/form'
import { Skeleton } from '@/components/ui/skeleton'
import { useSystemConfig } from '@/hooks/use-system-config'
import { handleServerError } from '@/lib/handle-server-error'
import { accountPasswordSchema } from '@/lib/password-policy'
import { requireServerSuccess } from '@/lib/server-error-message'
import { cn } from '@/lib/utils'

import { buildSetupPayload, getSetupStatus, submitSetup } from './api'
import { AdminStep } from './components/admin-step'
import { CompleteStep } from './components/complete-step'
import { DatabaseStep } from './components/database-step'
import { StepNavigation } from './components/step-navigation'
import { UsageModeStep } from './components/usage-mode-step'
import type { SetupFormValues, SetupStatus } from './types'

const STEPS = [
  {
    titleKey: 'Database check',
    descriptionKey: 'Verify your database connection',
  },
  {
    titleKey: 'Administrator account',
    descriptionKey: 'Create credentials for the root user',
  },
  {
    titleKey: 'Usage mode',
    descriptionKey: 'Choose how the platform will operate',
  },
  {
    titleKey: 'Review & initialize',
    descriptionKey: 'Confirm settings and finish setup',
  },
]

const DEFAULT_FORM_VALUES: SetupFormValues = {
  username: '',
  password: '',
  confirmPassword: '',
  usageMode: 'external',
}

export function SetupWizard() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const { systemName, logo, loading: systemConfigLoading } = useSystemConfig()

  const [currentStep, setCurrentStep] = useState(0)
  const [setupStatus, setSetupStatus] = useState<SetupStatus | undefined>()

  const form = useForm<SetupFormValues>({
    defaultValues: DEFAULT_FORM_VALUES,
    mode: 'onBlur',
  })

  const watchedValues = form.watch()

  const {
    data: statusResponse,
    isLoading,
    isError,
    refetch,
  } = useQuery({
    queryKey: ['setup-status'],
    queryFn: async () => requireServerSuccess(await getSetupStatus()),
    retry: false,
  })

  const mutation = useMutation({
    mutationKey: ['setup-submit'],
    mutationFn: submitSetup,
    onSuccess: async (response) => {
      if (response.success) {
        toast.success(t('System initialized successfully! Redirecting…'))
        await queryClient.invalidateQueries({ queryKey: ['setup-status'] })
        setTimeout(() => {
          navigate({ to: '/' })
        }, 1200)
      } else {
        handleServerError(
          response,
          t('Initialization failed, please try again.')
        )
      }
    },
    onError: (error) => {
      handleServerError(error, t('Failed to initialize system'))
    },
  })

  useEffect(() => {
    if (!statusResponse) return

    if (!statusResponse.success) {
      handleServerError(statusResponse, t('Failed to load setup status'))
      return
    }

    const status = statusResponse.data
    if (!status) return

    if (status.status) {
      navigate({ to: '/' })
      return
    }

    setSetupStatus(status)
    setCurrentStep(0)

    // Pre-fill usage mode if backend echoes it
    if (status.SelfUseModeEnabled) {
      form.setValue('usageMode', 'self', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
    } else if (status.DemoSiteEnabled) {
      form.setValue('usageMode', 'demo', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
    } else {
      form.setValue('usageMode', 'external', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
    }
    // eslint-disable-next-line react-hooks/exhaustive-deps
  }, [statusResponse, navigate, form])

  useEffect(() => {
    if (!setupStatus) return

    // Reset admin fields when backend reports they are already initialized
    if (setupStatus.root_init) {
      form.setValue('username', '', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
      form.setValue('password', '', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
      form.setValue('confirmPassword', '', {
        shouldDirty: false,
        shouldTouch: false,
        shouldValidate: false,
      })
    }
  }, [setupStatus, form])

  const currentStepComponent = useMemo(() => {
    if (currentStep === 0) {
      return <DatabaseStep status={setupStatus} />
    }
    if (currentStep === 1) {
      return (
        <AdminStep
          form={form}
          rootInitialized={Boolean(setupStatus?.root_init)}
        />
      )
    }
    if (currentStep === 2) {
      return <UsageModeStep form={form} />
    }
    return <CompleteStep status={setupStatus} values={watchedValues} />
  }, [currentStep, setupStatus, form, watchedValues])

  const validateAdminStep = () => {
    if (setupStatus?.root_init) return true

    const username = form.getValues('username')?.trim()
    const password = form.getValues('password')
    const confirmPassword = form.getValues('confirmPassword')

    if (!username) {
      form.setError('username', {
        type: 'manual',
        message: t('Please enter an administrator username'),
      })
      toast.error(t('Please enter an administrator username'))
      return false
    }

    if (!accountPasswordSchema.safeParse(password).success) {
      form.setError('password', {
        type: 'manual',
        message: t('Password must contain between 8 and 128 characters.'),
      })
      toast.error(t('Password must contain between 8 and 128 characters.'))
      return false
    }

    if (password !== confirmPassword) {
      form.setError('confirmPassword', {
        type: 'manual',
        message: t('Passwords do not match'),
      })
      toast.error(t('Passwords do not match'))
      return false
    }

    return true
  }

  const validateUsageModeStep = () => {
    const usageMode = form.getValues('usageMode')
    if (!usageMode) {
      form.setError('usageMode', {
        type: 'manual',
        message: t('Select a usage mode to continue'),
      })
      toast.error(t('Select a usage mode to continue'))
      return false
    }
    return true
  }

  const handleNextStep = () => {
    if (currentStep === 1 && !validateAdminStep()) return
    if (currentStep === 2 && !validateUsageModeStep()) return

    setCurrentStep((step) => Math.min(step + 1, STEPS.length - 1))
  }

  const handlePreviousStep = () => {
    setCurrentStep((step) => Math.max(step - 1, 0))
  }

  const handleSubmit = async () => {
    const adminValid = validateAdminStep()
    const usageValid = validateUsageModeStep()
    if (!adminValid || !usageValid) return

    const payload = buildSetupPayload(
      form.getValues(),
      Boolean(setupStatus?.root_init)
    )

    mutation.mutate(payload)
  }

  return (
    <div className='app-grid-backdrop bg-background relative min-h-svh overflow-hidden p-3 sm:p-6'>
      <div className='absolute top-5 right-5 z-10 sm:top-8 sm:right-8'>
        <LanguageSwitcher />
      </div>
      <div className='bg-card/88 relative mx-auto grid min-h-[calc(100svh-1.5rem)] max-w-7xl overflow-hidden rounded-[2rem] border shadow-2xl backdrop-blur-xl sm:min-h-[calc(100svh-3rem)] lg:grid-cols-[22rem_minmax(0,1fr)]'>
        <aside className='bg-primary/[0.045] flex flex-col justify-between gap-12 border-b p-6 sm:p-9 lg:border-r lg:border-b-0 lg:p-10'>
          <div className='space-y-10'>
            <div className='flex items-center gap-3'>
              <div className='relative size-11 shrink-0'>
                {systemConfigLoading ? (
                  <Skeleton className='absolute inset-0 rounded-xl' />
                ) : (
                  <img
                    src={logo}
                    alt={t('System logo')}
                    className='size-11 rounded-xl object-cover shadow-sm'
                  />
                )}
              </div>
              <div className='min-w-0'>
                <p className='text-muted-foreground text-[11px] font-semibold tracking-[0.16em] uppercase'>
                  {t('System setup wizard')}
                </p>
                {systemConfigLoading ? (
                  <Skeleton className='mt-1 h-5 w-32' />
                ) : (
                  <h1 className='truncate text-lg font-semibold tracking-tight'>
                    {t('Initialize')} {systemName}
                  </h1>
                )}
              </div>
            </div>

            <ol className='space-y-1'>
              {STEPS.map((step, index) => {
                const isActive = currentStep === index
                const isCompleted = currentStep > index
                return (
                  <li
                    key={step.titleKey}
                    className={cn('rounded-xl p-3 transition-colors', {
                      'bg-background text-foreground shadow-sm': isActive,
                      'text-foreground': !isActive && isCompleted,
                      'text-muted-foreground': !isActive && !isCompleted,
                    })}
                  >
                    <div className='flex items-start gap-3'>
                      <span
                        className={cn(
                          'flex size-7 items-center justify-center rounded-lg border text-xs font-semibold',
                          isActive || isCompleted
                            ? 'border-primary bg-primary text-primary-foreground'
                            : 'border-muted-foreground/40 text-muted-foreground'
                        )}
                      >
                        {index + 1}
                      </span>
                      <div className='min-w-0 space-y-0.5'>
                        <p className='text-sm font-semibold'>
                          {t(step.titleKey)}
                        </p>
                        <p className='text-muted-foreground text-xs'>
                          {t(step.descriptionKey)}
                        </p>
                      </div>
                    </div>
                  </li>
                )
              })}
            </ol>
          </div>
          <p className='text-muted-foreground max-w-xs text-sm leading-relaxed'>
            {t(
              'Follow the guided steps to prepare your workspace before the first login.'
            )}
          </p>
        </aside>

        <main className='flex min-w-0 flex-col px-5 pt-20 sm:px-10 sm:pt-24 lg:px-14 lg:pt-16'>
          <div className='mx-auto flex w-full max-w-3xl flex-1 flex-col'>
            <header className='mb-8 border-b pb-7'>
              <p className='text-primary text-xs font-semibold tracking-[0.16em] uppercase'>
                {String(currentStep + 1).padStart(2, '0')} /{' '}
                {String(STEPS.length).padStart(2, '0')}
              </p>
              <h2 className='mt-3 text-3xl font-semibold tracking-[-0.04em] sm:text-4xl'>
                {t(STEPS[currentStep].titleKey)}
              </h2>
              <p className='text-muted-foreground mt-2 text-sm'>
                {t(STEPS[currentStep].descriptionKey)}
              </p>
            </header>

            <Card className='flex flex-1 flex-col border-0 bg-transparent shadow-none'>
              <CardContent className='flex-1 p-0'>
                {isLoading && (
                  <LoadingState message={t('Loading setup status…')} />
                )}
                {!isLoading && isError && (
                  <ErrorState
                    title={t('We could not load the setup status.')}
                    onRetry={() => refetch()}
                  />
                )}
                {!isLoading && !isError && (
                  <Form {...form}>
                    <form
                      className='space-y-6'
                      onSubmit={(event) => event.preventDefault()}
                    >
                      {currentStepComponent}
                    </form>
                  </Form>
                )}
              </CardContent>

              {!isLoading && !isError && (
                <CardFooter className='mt-10 w-full justify-end border-t px-0 py-6'>
                  <StepNavigation
                    currentStep={currentStep}
                    totalSteps={STEPS.length}
                    onBack={handlePreviousStep}
                    onNext={handleNextStep}
                    onSubmit={handleSubmit}
                    isSubmitting={mutation.isPending}
                  />
                </CardFooter>
              )}
            </Card>
          </div>
        </main>
      </div>
    </div>
  )
}
