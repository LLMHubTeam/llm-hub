import {
  ChevronRight,
  Gauge,
  KeyRound,
  ScrollText,
  Sigma,
  Zap,
} from 'lucide-react'
import { useMemo, useState } from 'react'
import { useTranslation } from 'react-i18next'

import {
  CodeBlock,
  CodeBlockCopyButton,
} from '@/components/ai-elements/code-block'
import {
  StaticDataTable,
  staticDataTableClassNames as tableStyles,
} from '@/components/data-table'
import { Badge } from '@/components/ui/badge'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useStatus } from '@/hooks/use-status'
// [LLM Hub BEGIN: API Tab 代码示例迁到 lib/endpoint-samples，参数表随当前端点切换，限流改为分组请求限流] -- LLM Hub
// 原上游代码:
// import type { BundledLanguage } from 'shiki/bundle/web'
// import {
//   buildRateLimits,
//   buildSupportedParameters,
//   formatRateLimit,
//   type SupportedParameter,
// } from '../lib/mock-stats'
// import { replaceModelInPath } from '../lib/model-helpers'
// import type { PricingModel } from '../types'
// 原上游在本文件内联的 Lang、LANG_LABELS、LANG_HIGHLIGHT、SampleContext 和
// buildChatSample / buildAnthropicSample / buildGeminiSample / buildEmbeddingSample /
// buildImageSample / buildSample 已移到 ../lib/endpoint-samples.ts。
import { toIntlLocale } from '@/i18n/languages'
import { formatNumber } from '@/lib/format'

import {
  buildSample,
  type EndpointOption,
  LANG_HIGHLIGHT,
  LANG_LABELS,
  type Lang,
  resolveEndpoints,
} from '../lib/endpoint-samples'
import {
  buildSupportedParameters,
  type SupportedParameter,
} from '../lib/mock-stats'
import { buildRateLimitRows } from '../lib/rate-limits'
import type { EndpointItem, PricingModel, PricingRateLimit } from '../types'
// [LLM Hub END: API Tab 代码示例迁到 lib/endpoint-samples，参数表随当前端点切换，限流改为分组请求限流] -- LLM Hub

// ---------------------------------------------------------------------------
// Code samples section
// ---------------------------------------------------------------------------

function CodeSamplesSection(props: {
  model: PricingModel
  // 原上游代码: endpointMap: Record<string, { path?: string; method?: string }> -- LLM Hub
  endpointMap: Record<string, EndpointItem> // -- LLM Hub
  endpoints: EndpointOption[] // -- LLM Hub
  selectedEndpointType: string // -- LLM Hub
  onSelectEndpointType: (type: string) => void // -- LLM Hub
}) {
  const { t } = useTranslation()
  const { status } = useStatus()

  const baseUrl = useMemo(() => {
    const candidate =
      // [LLM Hub BEGIN: API 网关域名解耦] -- LLM Hub
      (status as Record<string, unknown> | null)?.api_server_address ??
      (status?.data as Record<string, unknown> | undefined)
        ?.api_server_address ??
      // [LLM Hub END: API 网关域名解耦] -- LLM Hub
      (status as Record<string, unknown> | null)?.server_address ??
      (status as Record<string, unknown> | null)?.serverAddress ??
      (status?.data as Record<string, unknown> | undefined)?.server_address ??
      (status?.data as Record<string, unknown> | undefined)?.serverAddress
    if (candidate && typeof candidate === 'string') {
      return candidate.replace(/\/$/, '')
    }
    if (typeof window !== 'undefined') return window.location.origin
    return 'https://api.example.com'
  }, [status])

  // 原上游代码在此计算 endpoints（useMemo）并保存 endpointType（useState）， -- LLM Hub
  // 本地上移到 ModelDetailsApi，与支持参数表共享当前端点。 -- LLM Hub
  const [lang, setLang] = useState<Lang>('curl')

  // [LLM Hub BEGIN: 当前端点由 ModelDetailsApi 传入] -- LLM Hub
  // 原上游代码:
  // const activeEndpoint = useMemo(() => {
  //   return endpoints.find((e) => e.type === endpointType) ?? endpoints[0]
  // }, [endpointType, endpoints])
  //
  // if (endpoints.length === 0 || !activeEndpoint) {
  const activeEndpoint = useMemo(() => {
    return (
      props.endpoints.find((e) => e.type === props.selectedEndpointType) ??
      props.endpoints[0]
    )
  }, [props.selectedEndpointType, props.endpoints])

  if (props.endpoints.length === 0 || !activeEndpoint) {
    // [LLM Hub END: 当前端点由 ModelDetailsApi 传入] -- LLM Hub
    return null
  }

  const code = buildSample(lang, activeEndpoint.type, {
    baseUrl,
    apiKeyEnv: 'LLM_HUB_API_KEY',
    modelName: props.model.model_name || '',
    endpointType: activeEndpoint.type,
    endpointPath: activeEndpoint.path,
  })

  return (
    <section>
      <SectionTitle icon={ScrollText}>{t('Code samples')}</SectionTitle>

      <div className='flex flex-wrap items-center gap-2'>
        {/* [LLM Hub BEGIN: 当前端点由 ModelDetailsApi 传入] -- LLM Hub */}
        {/* 原上游代码: {endpoints.length > 1 && ( <Tabs value={endpointType} onValueChange={setEndpointType}> ... {endpoints.map((ep) => ( */}
        {props.endpoints.length > 1 && (
          <Tabs
            value={props.selectedEndpointType}
            onValueChange={props.onSelectEndpointType}
          >
            <TabsList className='bg-muted/40 h-8 p-0.5'>
              {props.endpoints.map((ep) => (
                <TabsTrigger
                  key={ep.type}
                  value={ep.type}
                  className='h-7 px-2.5 text-xs'
                >
                  {ep.type}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>
        )}
        {/* [LLM Hub END: 当前端点由 ModelDetailsApi 传入] -- LLM Hub */}

        <Tabs
          value={lang}
          onValueChange={(v) => setLang(v as Lang)}
          className='ml-auto'
        >
          <TabsList className='bg-muted/40 h-8 p-0.5'>
            {(Object.keys(LANG_LABELS) as Lang[]).map((l) => (
              <TabsTrigger key={l} value={l} className='h-7 px-2.5 text-xs'>
                {LANG_LABELS[l]}
              </TabsTrigger>
            ))}
          </TabsList>
        </Tabs>
      </div>

      <div className='mt-3'>
        <CodeBlock code={code} language={LANG_HIGHLIGHT[lang]}>
          <CodeBlockCopyButton />
        </CodeBlock>
      </div>

      <p className='text-muted-foreground mt-2 text-xs'>
        {t('Replace')}{' '}
        <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
          {'<YOUR_API_KEY>'}
        </code>{' '}
        {t('with the API key from your token settings.')}
      </p>
    </section>
  )
}

// ---------------------------------------------------------------------------
// Supported parameters table
// ---------------------------------------------------------------------------

// [LLM Hub BEGIN: 支持参数表随当前端点切换] -- LLM Hub
// 原上游代码:
// function SupportedParametersSection(props: { model: PricingModel }) {
//   const { t } = useTranslation()
//   const params = useMemo(
//     () => buildSupportedParameters(props.model),
//     [props.model]
//   )
function SupportedParametersSection(props: {
  model: PricingModel
  activeEndpointType?: string
  activeEndpointPath?: string
}) {
  const { t } = useTranslation()
  const params = useMemo(
    () =>
      buildSupportedParameters(
        props.model,
        props.activeEndpointType,
        props.activeEndpointPath
      ),
    [props.model, props.activeEndpointType, props.activeEndpointPath]
  )
  // [LLM Hub END: 支持参数表随当前端点切换] -- LLM Hub

  if (params.length === 0) return null

  return (
    <section>
      <SectionTitle icon={Sigma}>{t('Supported parameters')}</SectionTitle>
      <StaticDataTable
        className={tableStyles.sectionContainer}
        headerRowClassName={tableStyles.mutedHeaderRow}
        data={params}
        getRowKey={(param) => param.name}
        getRowClassName={() => 'hover:bg-muted/20'}
        columns={[
          {
            id: 'parameter',
            header: t('Parameter'),
            className: 'h-9 w-44',
            cellClassName: tableStyles.topCell,
            cell: (p) => (
              <div className='flex items-center gap-1.5'>
                <code className='font-mono text-sm font-medium'>{p.name}</code>
                {p.required && (
                  <Badge
                    variant='outline'
                    className='h-6 border-rose-500/40 px-2 text-sm text-rose-600 dark:text-rose-400'
                  >
                    {t('required')}
                  </Badge>
                )}
              </div>
            ),
          },
          {
            id: 'type',
            header: t('Type'),
            className: 'h-9 w-24',
            cellClassName: tableStyles.topCell,
            cell: (p) => (
              <Badge
                variant='secondary'
                className='h-7 rounded-full px-2.5 font-mono text-sm font-normal'
              >
                {p.type}
              </Badge>
            ),
          },
          {
            id: 'range',
            header: t('Default / range'),
            className: 'h-9 w-32',
            cellClassName: tableStyles.topCell,
            cell: (p) => <ParamRangeCell param={p} />,
          },
          {
            id: 'description',
            header: t('Description'),
            className: 'h-9',
            cellClassName: tableStyles.topMutedCell,
            cell: (p) => t(p.descriptionKey),
          },
        ]}
      />
    </section>
  )
}

function ParamRangeCell(props: { param: SupportedParameter }) {
  const { defaultValue, range, enumValues } = props.param
  if (defaultValue !== undefined) {
    return (
      <div className='flex flex-wrap items-center gap-1'>
        <span className='text-muted-foreground text-sm'>=</span>
        <code className='bg-muted rounded px-1.5 py-0.5 font-mono text-sm'>
          {String(defaultValue)}
        </code>
        {range && (
          <span className='text-muted-foreground text-sm'>{range}</span>
        )}
      </div>
    )
  }
  if (range) {
    return (
      <span className='text-muted-foreground font-mono text-sm'>{range}</span>
    )
  }
  if (enumValues && enumValues.length > 0) {
    return (
      <div className='flex flex-wrap gap-0.5'>
        {enumValues.map((v) => (
          <code
            key={v}
            className='bg-muted text-muted-foreground rounded px-1.5 py-0.5 font-mono text-sm'
          >
            {v}
          </code>
        ))}
      </div>
    )
  }
  return <span className='text-muted-foreground/60 text-sm'>—</span>
}

// ---------------------------------------------------------------------------
// Rate-limits table
// ---------------------------------------------------------------------------

// [LLM Hub BEGIN: 限流表改为展示分组请求限流] -- LLM Hub
// 原上游代码:
// function RateLimitsSection(props: { model: PricingModel }) {
//   const { t } = useTranslation()
//   const limits = useMemo(() => buildRateLimits(props.model), [props.model])
//
//   if (limits.length === 0) return null
// 原上游的表格列为 rpm / tpm / rpd（formatRateLimit），说明文案为
// 'RPM = requests per minute, TPM = tokens per minute, RPD = requests per day. Limits apply per token group.'
function RateLimitsSection(props: {
  model: PricingModel
  rateLimit?: PricingRateLimit
}) {
  const { t, i18n } = useTranslation()
  const limits = useMemo(
    () => buildRateLimitRows(props.model, props.rateLimit),
    [props.model, props.rateLimit]
  )

  if (!props.rateLimit || limits.length === 0) return null

  const locale = toIntlLocale(i18n.resolvedLanguage || i18n.language)
  const formatLimit = (value: number) =>
    value > 0 ? formatNumber(value, locale) : t('Unlimited')
  // [LLM Hub END: 限流表改为展示分组请求限流] -- LLM Hub

  return (
    <section>
      <SectionTitle icon={Gauge}>{t('Rate limits')}</SectionTitle>
      <StaticDataTable
        className={tableStyles.sectionContainer}
        headerRowClassName={tableStyles.mutedHeaderRow}
        data={limits}
        getRowKey={(limit) => limit.group}
        getRowClassName={() => 'hover:bg-muted/20'}
        columns={[
          {
            id: 'group',
            header: t('Group'),
            className: 'h-9',
            cellClassName: 'py-2 font-mono',
            cell: (limit) => limit.group,
          },
          // [LLM Hub BEGIN: 限流表改为展示分组请求限流] -- LLM Hub
          {
            id: 'total',
            header: t('Max requests per period'),
            className: 'h-9 text-right',
            cellClassName: tableStyles.topNumericCell,
            cell: (limit) => formatLimit(limit.total),
          },
          // [LLM Hub END: 限流表改为展示分组请求限流] -- LLM Hub
        ]}
      />
      <p className='text-muted-foreground mt-2 text-[11px] leading-relaxed'>
        {/* [LLM Hub BEGIN: 限流表改为展示分组请求限流] -- LLM Hub */}
        {t(
          'Limits are counted per user over a {{minutes}}-minute period, including failed requests. A group with its own limit has its own count; other groups share one count.',
          { minutes: props.rateLimit.duration_minutes }
        )}
        {/* [LLM Hub END: 限流表改为展示分组请求限流] -- LLM Hub */}
      </p>
    </section>
  )
}

// ---------------------------------------------------------------------------
// Authentication preview
// ---------------------------------------------------------------------------

function AuthSection() {
  const { t } = useTranslation()
  return (
    <section>
      <SectionTitle icon={KeyRound}>{t('Authentication')}</SectionTitle>
      <div className='border-border/60 bg-muted/20 flex items-start gap-2 rounded-lg border p-3'>
        <ChevronRight className='text-muted-foreground mt-0.5 size-3.5 shrink-0' />
        <div className='space-y-1.5 text-xs leading-relaxed'>
          <p>
            {t('All requests must include')}{' '}
            <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
              Authorization: Bearer &lt;TOKEN&gt;
            </code>{' '}
            {t('header. Anthropic-formatted endpoints accept the')}{' '}
            <code className='bg-muted rounded px-1 py-0.5 font-mono text-[11px]'>
              x-api-key
            </code>{' '}
            {t('header instead.')}
          </p>
          <p className='text-muted-foreground'>
            {t(
              'Generate tokens from the Tokens page; you can scope them to specific models, groups, IPs, and rate-limits.'
            )}
          </p>
        </div>
      </div>
    </section>
  )
}

// ---------------------------------------------------------------------------
// Composite API tab
// ---------------------------------------------------------------------------

export function ModelDetailsApi(props: {
  model: PricingModel
  // [LLM Hub BEGIN: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub
  // 原上游代码: endpointMap: Record<string, { path?: string; method?: string }>
  endpointMap: Record<string, EndpointItem>
  rateLimit?: PricingRateLimit
  // [LLM Hub END: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub
}) {
  // [LLM Hub BEGIN: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub
  const endpoints = useMemo(
    () => resolveEndpoints(props.model, props.endpointMap),
    [props.model, props.endpointMap]
  )
  const [selectedEndpointType, setSelectedEndpointType] = useState<string>(
    endpoints[0]?.type ?? ''
  )
  const activeEndpoint = useMemo(() => {
    return (
      endpoints.find((e) => e.type === selectedEndpointType) ?? endpoints[0]
    )
  }, [selectedEndpointType, endpoints])
  // [LLM Hub END: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub

  return (
    <div className='space-y-6'>
      {/* [LLM Hub BEGIN: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub */}
      {/* 原上游代码: <CodeSamplesSection model={props.model} endpointMap={props.endpointMap} /> */}
      <CodeSamplesSection
        model={props.model}
        endpointMap={props.endpointMap}
        endpoints={endpoints}
        selectedEndpointType={selectedEndpointType}
        onSelectEndpointType={setSelectedEndpointType}
      />
      {/* [LLM Hub END: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub */}
      <AuthSection />
      {/* [LLM Hub BEGIN: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub */}
      {/* 原上游代码: */}
      {/* <SupportedParametersSection model={props.model} /> */}
      {/* <RateLimitsSection model={props.model} /> */}
      <SupportedParametersSection
        model={props.model}
        activeEndpointType={activeEndpoint?.type}
        activeEndpointPath={activeEndpoint?.path}
      />
      <RateLimitsSection model={props.model} rateLimit={props.rateLimit} />
      {/* [LLM Hub END: 当前端点在 API Tab 内共享，限流按分组展示] -- LLM Hub */}
    </div>
  )
}

// ---------------------------------------------------------------------------
// Local UI helpers
// ---------------------------------------------------------------------------

function SectionTitle(props: {
  children: React.ReactNode
  icon: React.ComponentType<{ className?: string }>
}) {
  const Icon = props.icon
  return (
    <h3 className='text-foreground mb-3 flex items-center gap-1.5 text-sm font-semibold'>
      <Icon className='text-muted-foreground/70 size-3.5' />
      {props.children}
    </h3>
  )
}

// Re-export so the parent can keep its own SectionTitle if it wants:
export { Zap as ApiTabIcon }
