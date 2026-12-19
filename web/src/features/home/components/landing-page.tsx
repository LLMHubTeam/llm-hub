// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）页面组合] -- LLM Hub
import '@/styles/home-landing.css'

import { useRef, useState } from 'react'

import { useServerAddress } from '@/features/dashboard/hooks/use-status-data'

import {
  DEFAULT_SHOWCASE_MODEL,
  SHOWCASE_MODELS,
  type ShowcaseModelKey,
} from '../lib/showcase-models'
import type { SdkKey } from '../lib/sdk-samples'
import { CodeExamples } from './sections/code-examples'
import { EcosystemBelt } from './sections/ecosystem-belt'
import { LandingHero } from './sections/landing-hero'
import { ModelRouting } from './sections/model-routing'
import { UseCases } from './sections/use-cases'

export function LandingPage() {
  // The status API already resolves the API server address, falling back to
  // the server address when it is not configured.
  const serverAddress = useServerAddress()
  const baseUrl = (serverAddress ?? window.location.origin).replace(/\/+$/, '')
  const [routedKey, setRoutedKey] = useState<ShowcaseModelKey>(
    DEFAULT_SHOWCASE_MODEL
  )
  const [sdk, setSdk] = useState<SdkKey>(
    SHOWCASE_MODELS[DEFAULT_SHOWCASE_MODEL].sdk
  )
  const examplesRef = useRef<HTMLElement>(null)

  // A hero model jumps to its example in the SDK that model speaks natively.
  const showModelExample = (key: ShowcaseModelKey) => {
    setRoutedKey(key)
    setSdk(SHOWCASE_MODELS[key].sdk)
    examplesRef.current?.scrollIntoView({ behavior: 'smooth', block: 'start' })
    examplesRef.current?.focus({ preventScroll: true })
  }

  return (
    <div className='hl'>
      <LandingHero baseUrl={baseUrl} onSelectModel={showModelExample} />
      <EcosystemBelt />
      <UseCases />
      <ModelRouting selected={routedKey} onSelect={setRoutedKey} />
      <CodeExamples
        ref={examplesRef}
        baseUrl={baseUrl}
        sdk={sdk}
        onSdkChange={setSdk}
      />
    </div>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）页面组合] -- LLM Hub
