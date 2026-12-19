import { Link } from '@tanstack/react-router'
import { Fragment, useMemo } from 'react'
import { useTranslation } from 'react-i18next'

import { HtmlContent } from '@/components/html-content'
import { useStatus } from '@/hooks/use-status'
import { useSystemConfig } from '@/hooks/use-system-config'
import { cn } from '@/lib/utils'

interface FooterLink {
  text: string
  href: string
}

interface FooterColumnProps {
  title: string
  links: FooterLink[]
}

interface FooterProps {
  logo?: string
  name?: string
  columns?: FooterColumnProps[]
  copyright?: string
  className?: string
}

// [LLM Hub BEGIN: 隐藏 New API 页脚归属声明] -- LLM Hub
/* 原上游代码:
const NEW_API_FOOTER_ATTRIBUTION_KEY = [
  'footer',
  'new' + 'api',
  'projectAttributionSuffix',
].join('.')
*/
// [LLM Hub END: 隐藏 New API 页脚归属声明] -- LLM Hub

function FooterLinkItem(props: { link: FooterLink }) {
  const { t } = useTranslation()
  const isExternal = props.link.href.startsWith('http')
  const label = t(props.link.text)

  if (isExternal) {
    return (
      <a
        href={props.link.href}
        target='_blank'
        rel='noopener noreferrer'
        className='text-muted-foreground hover:text-foreground text-sm transition-colors duration-200'
      >
        {label}
      </a>
    )
  }

  return (
    <Link
      to={props.link.href}
      className='text-muted-foreground hover:text-foreground text-sm transition-colors duration-200'
    >
      {label}
    </Link>
  )
}

// Renders User Agreement / Privacy Policy links inline with the parent's
// copyright row when either is configured in System Settings → Site. Emits
// fragmented siblings so the parent flex container's gap controls spacing.
// [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
// Custom footer HTML often carries its own legal column; skip any legal page
// it already links to so the footer does not show the same link twice.
function footerLinksTo(html: string, path: string): boolean {
  return new RegExp(`href\\s*=\\s*["'][^"']*${path}(?:[/?#"']|$)`, 'i').test(
    html
  )
}

function useLegalLinkVisibility(footerHtml?: string) {
  const { status } = useStatus()
  const userAgreement =
    Boolean(status?.user_agreement_enabled) &&
    !(footerHtml && footerLinksTo(footerHtml, '/user-agreement'))
  const privacyPolicy =
    Boolean(status?.privacy_policy_enabled) &&
    !(footerHtml && footerLinksTo(footerHtml, '/privacy-policy'))
  return { userAgreement, privacyPolicy, any: userAgreement || privacyPolicy }
}
// [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub

// [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
// 原上游代码: function LegalLinks(props: { leadingSeparator?: boolean }) {
function LegalLinks(props: {
  leadingSeparator?: boolean
  footerHtml?: string
}) {
  // [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  const { t } = useTranslation()
  // [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  /* 原上游代码:
  const { status } = useStatus()
  */
  const visible = useLegalLinkVisibility(props.footerHtml)
  // [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  const items: { key: string; label: string; href: string }[] = []
  // [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  /* 原上游代码:
  if (status?.user_agreement_enabled) {
  */
  if (visible.userAgreement) {
    // [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
    items.push({
      key: 'user-agreement',
      label: t('User Agreement'),
      href: '/user-agreement',
    })
  }
  // [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  /* 原上游代码:
  if (status?.privacy_policy_enabled) {
  */
  if (visible.privacyPolicy) {
    // [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
    items.push({
      key: 'privacy-policy',
      label: t('Privacy Policy'),
      href: '/privacy-policy',
    })
  }
  if (items.length === 0) {
    return null
  }
  return (
    <>
      {items.map((item, index) => (
        <Fragment key={item.key}>
          {(props.leadingSeparator || index > 0) && (
            <span aria-hidden='true' className='text-muted-foreground/30'>
              ·
            </span>
          )}
          <Link
            to={item.href}
            className='hover:text-foreground transition-colors duration-200'
          >
            {item.label}
          </Link>
        </Fragment>
      ))}
    </>
  )
}

// [LLM Hub BEGIN: 隐藏 New API 页脚归属声明] -- LLM Hub
/* 原上游代码:
// inline=true returns just the inner span for composition in a parent flex
// row. inline=false wraps in a centered/right-aligned div (default).
function ProjectAttribution(props: { currentYear: number; inline?: boolean }) {
  const { t } = useTranslation()
  const content = (
    <span className='text-muted-foreground/45'>
      &copy; {props.currentYear}{' '}
      <a
        href='https://github.com/QuantumNous/new-api'
        target='_blank'
        rel='noopener noreferrer'
        className='text-foreground/70 hover:text-foreground font-medium transition-colors'
      >
        {t('LLM Hub')}
      </a>
      . {t(NEW_API_FOOTER_ATTRIBUTION_KEY)}
    </span>
  )
  if (props.inline) {
    return content
  }
  return (
    <div className='text-muted-foreground/45 text-center text-xs sm:text-right'>
      {content}
    </div>
  )
}
*/
// [LLM Hub END: 隐藏 New API 页脚归属声明] -- LLM Hub

export function Footer(props: FooterProps) {
  const { t } = useTranslation()
  const {
    systemName,
    logo: systemLogo,
    footerHtml,
    demoSiteEnabled,
  } = useSystemConfig()

  const displayLogo = systemLogo || props.logo || '/logo.png'
  const displayName = systemName || props.name || 'LLM Hub'
  const isDemoSiteMode = Boolean(demoSiteEnabled)
  const currentYear = new Date().getFullYear()

  const fallbackColumns = useMemo<FooterColumnProps[]>(
    () => [
      {
        title: t('footer.columns.about.title'),
        links: [
          {
            text: t('footer.columns.about.links.aboutProject'),
            href: 'https://docs.newapi.pro/wiki/project-introduction/',
          },
          {
            text: t('footer.columns.about.links.contact'),
            href: 'https://docs.newapi.pro/support/community-interaction/',
          },
          {
            text: t('footer.columns.about.links.features'),
            href: 'https://docs.newapi.pro/wiki/features-introduction/',
          },
        ],
      },
      {
        title: t('footer.columns.docs.title'),
        links: [
          {
            text: t('footer.columns.docs.links.quickStart'),
            href: 'https://docs.newapi.pro/getting-started/',
          },
          {
            text: t('footer.columns.docs.links.installation'),
            href: 'https://docs.newapi.pro/installation/',
          },
          {
            text: t('footer.columns.docs.links.apiDocs'),
            href: 'https://docs.newapi.pro/api/',
          },
        ],
      },
      {
        title: t('footer.columns.related.title'),
        links: [
          {
            text: t('footer.columns.related.links.oneApi'),
            href: 'https://github.com/songquanpeng/one-api',
          },
          {
            text: t('footer.columns.related.links.midjourney'),
            href: 'https://github.com/novicezk/midjourney-proxy',
          },
          {
            text: t('footer.columns.related.links.newApiKeyTool'),
            href: 'https://github.com/Calcium-Ion/new-api-key-tool',
          },
        ],
      },
    ],
    [t]
  )

  const displayColumns = props.columns ?? fallbackColumns
  // [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub
  const customFooterLegal = useLegalLinkVisibility(footerHtml)
  // [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub

  if (footerHtml) {
    return (
      <footer
        className={cn(
          'border-border/40 relative z-10 border-t',
          props.className
        )}
      >
        <div className='mx-auto w-full max-w-6xl px-6 py-5'>
          <div className='bg-muted/20 border-border/50 flex flex-col items-center justify-between gap-4 rounded-2xl border px-4 py-4 backdrop-blur-sm sm:flex-row sm:px-5'>
            <HtmlContent
              variant='embedded'
              content={footerHtml}
              className='custom-footer text-muted-foreground min-w-0 text-center text-sm sm:text-left'
            />
            {/* [LLM Hub BEGIN: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub */}
            {/* 原上游代码: 无条件渲染下面的 div，并使用 <LegalLinks /> */}
            {customFooterLegal.any && (
              <div className='border-border/60 text-muted-foreground/45 flex w-full flex-wrap items-center justify-center gap-x-3 gap-y-1 border-t pt-4 text-xs sm:w-auto sm:justify-end sm:border-t-0 sm:border-l sm:pt-0 sm:pl-5'>
                <LegalLinks footerHtml={footerHtml} />
                {/* [LLM Hub BEGIN: 隐藏 New API 页脚归属声明] -- LLM Hub */}
                {/* 原上游代码: <ProjectAttribution currentYear={currentYear} inline /> */}
                {/* [LLM Hub END: 隐藏 New API 页脚归属声明] -- LLM Hub */}
              </div>
            )}
            {/* [LLM Hub END: 自定义页脚已含协议链接时不再重复渲染] -- LLM Hub */}
          </div>
        </div>
      </footer>
    )
  }

  return (
    <footer
      className={cn('border-border/40 relative z-10 border-t', props.className)}
    >
      <div className='mx-auto max-w-6xl px-6 py-12 md:py-16'>
        <div className='flex flex-col justify-between gap-10 md:flex-row md:gap-16'>
          {/* Brand column */}
          <div className='shrink-0'>
            <Link to='/' className='group flex items-center gap-2.5'>
              <img
                src={displayLogo}
                alt={displayName}
                className='size-7 rounded-lg object-contain'
              />
              <span className='text-sm font-semibold tracking-tight'>
                {displayName}
              </span>
            </Link>
            <p className='text-muted-foreground/60 mt-3 max-w-[200px] text-xs leading-relaxed'>
              {t('Powerful API Management Platform')}
            </p>
          </div>

          {/* Links columns */}
          {isDemoSiteMode && (
            <div className='grid grid-cols-3 gap-8 md:gap-16'>
              {displayColumns.map((column) => (
                <div key={column.title}>
                  <p className='text-muted-foreground/50 mb-3 text-xs font-medium tracking-wider uppercase'>
                    {t(column.title)}
                  </p>
                  <ul className='space-y-2.5'>
                    {column.links.map((link) => (
                      <li key={link.href}>
                        <FooterLinkItem link={link} />
                      </li>
                    ))}
                  </ul>
                </div>
              ))}
            </div>
          )}
        </div>

        {/* Copyright + optional legal links inline on the left, project
            attribution on the right; wraps on narrow screens. */}
        <div className='border-border/30 mt-12 flex flex-col items-center justify-between gap-x-3 gap-y-2 border-t pt-6 sm:flex-row'>
          <div className='text-muted-foreground/40 flex flex-wrap items-center justify-center gap-x-2 gap-y-1 text-xs sm:justify-start'>
            <span>
              &copy; {currentYear} {displayName}.{' '}
              {props.copyright ?? t('footer.defaultCopyright')}
            </span>
            <LegalLinks leadingSeparator />
          </div>
          {/* [LLM Hub BEGIN: 隐藏 New API 页脚归属声明] -- LLM Hub */}
          {/* 原上游代码: <ProjectAttribution currentYear={currentYear} /> */}
          {/* [LLM Hub END: 隐藏 New API 页脚归属声明] -- LLM Hub */}
        </div>
      </div>
    </footer>
  )
}
