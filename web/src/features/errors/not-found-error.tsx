import { useNavigate, useRouter } from '@tanstack/react-router'
import { useTranslation } from 'react-i18next'

import { ErrorPage } from './error-page'

export function NotFoundError() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const { history } = useRouter()
  return (
    <ErrorPage
      status={404}
      title={t('Oops! Page Not Found!')}
      description={
        <>
          {t("It seems like the page you're looking for")} <br />
          {t('does not exist or might have been removed.')}
        </>
      }
      onBack={() => history.go(-1)}
      onHome={() => navigate({ to: '/' })}
    />
  )
}
