// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）首屏] -- LLM Hub
import { useTranslation } from 'react-i18next'

import heroKeyModule from '@/assets/home/hero-key-module.webp'
import { Button } from '@/components/ui/button'
import { useCopyToClipboard } from '@/hooks/use-copy-to-clipboard'
import { getLobeIcon } from '@/lib/lobe-icon'

import {
  SHOWCASE_MODELS,
  type ShowcaseModelKey,
} from '../../lib/showcase-models'

interface LandingHeroProps {
  baseUrl: string
  onSelectModel: (key: ShowcaseModelKey) => void
}

// Node anchors (hl-node-*) sit on the wire ends drawn in the illustration.
const HERO_NODES: ShowcaseModelKey[] = ['claude', 'gemini', 'gpt', 'deepseek']

export function LandingHero(props: LandingHeroProps) {
  const { t } = useTranslation()
  // The design confirms copies with a toast, which CopyButton does not show.
  const { copyToClipboard } = useCopyToClipboard()

  return (
    <section className='hl-hero'>
      <div className='hl-wrap hl-heroin'>
        <div className='hl-hero-copy'>
          <div className='hl-intro'>
            <span>{t('Unified model API platform')}</span>
          </div>
          <h1 className='hl-title'>
            {t('One API key,')}
            <br />
            <em>{t('Connect leading AI models.')}</em>
          </h1>
          <p className='hl-lead'>
            {t('Call Claude, GPT, Gemini and DeepSeek.')}
            <br />
            {t(
              'Supports chat, image and video generation, and text embeddings.'
            )}
          </p>
          <Button
            variant='ghost'
            className='hl-endpoint'
            title={t('Copy API endpoint')}
            aria-label={t('Copy API endpoint')}
            onClick={() => copyToClipboard(props.baseUrl)}
          >
            <span>{t('API endpoint')}</span>
            <code className='hl-endpoint-url'>{props.baseUrl}</code>
            <i className='hl-copyicon' aria-hidden='true' />
          </Button>
        </div>

        <div
          className='hl-picture'
          role='group'
          aria-label={t(
            'One key connects four models. Choose a model to see a code example'
          )}
        >
          <img
            src={heroKeyModule}
            alt={t('A blue key module connected to four models')}
            width={680}
            height={410}
            fetchPriority='high'
          />
          {HERO_NODES.map((key) => {
            const model = SHOWCASE_MODELS[key]
            return (
              <Button
                key={key}
                variant='ghost'
                className={`hl-node hl-node-${key}`}
                onClick={() => props.onSelectModel(key)}
              >
                {getLobeIcon(model.icon, 21)}
                {model.brand}
              </Button>
            )
          })}
        </div>
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）首屏] -- LLM Hub
