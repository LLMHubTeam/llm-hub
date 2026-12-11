// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）模型与应用生态] -- LLM Hub
import { useTranslation } from 'react-i18next'

import { getLobeIcon } from '@/lib/lobe-icon'

interface BeltItem {
  name: string
  /** Lobe icon name accepted by getLobeIcon (Mono variant) */
  icon: string
  serif?: boolean
}

const MODEL_BRANDS: BeltItem[] = [
  { name: 'Claude', icon: 'Claude', serif: true },
  { name: 'Gemini', icon: 'Gemini' },
  { name: 'OpenAI', icon: 'OpenAI' },
  { name: 'DeepSeek', icon: 'DeepSeek' },
  { name: 'Qwen', icon: 'Qwen' },
  { name: 'Grok', icon: 'Grok' },
  { name: 'Kimi', icon: 'Kimi' },
  { name: 'MiniMax', icon: 'Minimax' },
  { name: 'Doubao', icon: 'Doubao' },
]

const APP_BRANDS: BeltItem[] = [
  { name: 'Claude Code', icon: 'Claude', serif: true },
  { name: 'Cursor', icon: 'Cursor' },
  { name: 'Open WebUI', icon: 'OpenWebUI' },
  { name: 'Cherry Studio', icon: 'CherryStudio' },
  { name: 'Cline', icon: 'Cline' },
  { name: 'Codex', icon: 'OpenAI' },
  { name: 'Ollama', icon: 'Ollama' },
  { name: 'WorkBuddy', icon: 'WorkBuddy' },
  { name: 'TRAE', icon: 'Trae' },
  { name: 'Antigravity', icon: 'Antigravity' },
]

function BeltRow(props: { items: BeltItem[]; label: string; apps?: boolean }) {
  // The list renders twice so translating the track by -50% loops seamlessly.
  const renderSet = (hidden: boolean) => (
    <div className='hl-names' aria-hidden={hidden || undefined}>
      {props.items.map((item) => (
        <span
          key={item.name}
          className={item.serif ? 'hl-word hl-serif' : 'hl-word'}
        >
          {getLobeIcon(item.icon, 49)}
          <span>{item.name}</span>
        </span>
      ))}
    </div>
  )

  return (
    <div className='hl-beltline' role='group' aria-label={props.label}>
      <div className='hl-clip'>
        <div className={props.apps ? 'hl-belt hl-apps' : 'hl-belt'}>
          {renderSet(false)}
          {renderSet(true)}
        </div>
      </div>
    </div>
  )
}

export function EcosystemBelt() {
  const { t } = useTranslation()

  return (
    <section
      id='ecosystem'
      className='hl-eco'
      aria-label={t('Models and applications')}
    >
      <div className='hl-wrap'>
        <BeltRow items={MODEL_BRANDS} label={t('Models')} />
        <BeltRow items={APP_BRANDS} label={t('Applications')} apps />
      </div>
    </section>
  )
}
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）模型与应用生态] -- LLM Hub
