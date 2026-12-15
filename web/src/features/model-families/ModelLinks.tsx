import { Link } from '@tanstack/react-router'
import { ArrowUpRight } from 'lucide-react'
import { useTranslation } from 'react-i18next'

import { SHOWCASE_MODELS } from '@/features/home/lib/showcase-models'
import { getLobeIcon } from '@/lib/lobe-icon'

import { apifoxOrigin, families, useDocsUrl, type FamilyPath } from './families'

const tutorials = [
  { name: 'Claude Code', doc: '9794509m0', family: 'claude' },
  { name: 'Codex', doc: '9794513m0', family: 'gpt' },
] as const

export function ModelLinks() {
  const { t } = useTranslation()
  const docsUrl = useDocsUrl()
  const linkClass =
    'inline-flex items-center gap-2 py-2 font-medium hover:text-(--hl-blue) aria-[current=page]:text-(--hl-blue)'
  return (
    <nav
      aria-label={t('Models and guides')}
      className='hl-wrap flex flex-wrap items-center gap-x-7 gap-y-2 py-6 text-sm'
    >
      <span className='w-full font-medium text-(--hl-muted) lg:w-auto lg:pr-4'>
        {t('Models and guides')}
      </span>
      {(Object.keys(families) as FamilyPath[]).map((path) => {
        const item = families[path]
        return (
          <Link
            key={path}
            to={path}
            className={linkClass}
            activeProps={{ 'aria-current': 'page' }}
          >
            <span aria-hidden='true'>
              {getLobeIcon(SHOWCASE_MODELS[item.family].icon, 18)}
            </span>
            {item.name}
          </Link>
        )
      })}
      {docsUrl === apifoxOrigin &&
        tutorials.map((item) => (
          <a
            key={item.doc}
            href={`${docsUrl}/${item.doc}`}
            target='_blank'
            rel='noopener noreferrer'
            className={linkClass}
          >
            <span aria-hidden='true'>
              {getLobeIcon(SHOWCASE_MODELS[item.family].icon, 18)}
            </span>
            {item.name}
            <ArrowUpRight
              className='size-3.5 text-(--hl-muted)'
              aria-hidden='true'
            />
          </a>
        ))}
    </nav>
  )
}
