// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）调用示例] -- LLM Hub
import { useState, type Ref } from 'react'
import { useTranslation } from 'react-i18next'

import { CodeBlock } from '@/components/ai-elements/code-block'
import { Button } from '@/components/ui/button'
import { Tabs, TabsList, TabsTrigger } from '@/components/ui/tabs'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'

import {
  buildSdkSample,
  SAMPLE_LANGUAGE_LABELS,
  SAMPLE_LANGUAGES,
  SDK_KEYS,
  SDK_LABELS,
  SDK_SAMPLE_MODELS,
  type SampleLanguage,
  type SdkKey,
} from '../../lib/sdk-samples'

interface CodeExamplesProps {
  baseUrl: string
  sdk: SdkKey
  onSdkChange: (sdk: SdkKey) => void
  ref?: Ref<HTMLElement>
}

// The ref is taken out of props: React's ref rules treat every read of an
// object holding a ref as a ref read during render.
export function CodeExamples({ ref, ...props }: CodeExamplesProps) {
  const { t } = useTranslation()
  const [language, setLanguage] = useState<SampleLanguage>('python')
  // The design confirms copies with a toast, which CopyButton does not show.
  const { copyToClipboard } = useCopyToClipboard()
  const code = buildSdkSample(props.sdk, language, {
    baseUrl: props.baseUrl,
    model: SDK_SAMPLE_MODELS[props.sdk],
    greeting: t('Hello!'),
  })

  return (
    <section
      ref={ref}
      id='connect'
      className='hl-dev'
      tabIndex={-1}
      aria-labelledby='code-examples-title'
    >
      <div className='hl-wrap'>
        <div className='hl-sdk-head'>
          <h2 id='code-examples-title' className='hl-h2'>
            {t('Code examples')}
          </h2>
          <Tabs
            value={props.sdk}
            onValueChange={(value) => props.onSdkChange(value as SdkKey)}
          >
            <TabsList className='hl-tabs' aria-label={t('Choose an SDK')}>
              {SDK_KEYS.map((sdk) => (
                <TabsTrigger key={sdk} value={sdk} className='hl-protocol'>
                  {SDK_LABELS[sdk]}
                </TabsTrigger>
              ))}
            </TabsList>
          </Tabs>
        </div>
        <div className='hl-editor'>
          <div className='hl-tools'>
            <Tabs
              value={language}
              onValueChange={(value) => setLanguage(value as SampleLanguage)}
            >
              <TabsList className='hl-tabs' aria-label={t('Example language')}>
                {SAMPLE_LANGUAGES.map((item) => (
                  <TabsTrigger
                    key={item}
                    value={item}
                    className='hl-tools-button'
                  >
                    {SAMPLE_LANGUAGE_LABELS[item]}
                  </TabsTrigger>
                ))}
              </TabsList>
            </Tabs>
            <Button
              variant='ghost'
              className='hl-tools-button hl-copy-code'
              onClick={() => copyToClipboard(code)}
            >
              {t('Copy code')}
            </Button>
          </div>
          {/* Plain text keeps the sample monochrome, as in the design. */}
          <CodeBlock
            code={code}
            language='plaintext'
            title={t('Example code')}
            enableCollapse={false}
            className='hl-code'
          />
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）调用示例] -- LLM Hub
