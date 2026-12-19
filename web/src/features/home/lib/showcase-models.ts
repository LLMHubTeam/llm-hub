// [LLM Hub BEGIN: 官网首页改版（yunxiu 设计稿）展示模型] -- LLM Hub
import type { SdkKey } from './sdk-samples'

export type ShowcaseModelKey = 'claude' | 'gpt' | 'gemini' | 'deepseek'

export interface ShowcaseModel {
  key: ShowcaseModelKey
  /** Short brand label used on the hero illustration */
  brand: string
  name: string
  id: string
  /** Lobe icon name accepted by getLobeIcon */
  icon: string
  /** SDK whose native protocol serves this model */
  sdk: SdkKey
}

// Static showcase shown on the home page, not fetched from the backend.
export const SHOWCASE_MODELS: Record<ShowcaseModelKey, ShowcaseModel> = {
  claude: {
    key: 'claude',
    brand: 'Claude',
    name: 'Claude Fable 5.2',
    id: 'claude-fable-5-2',
    icon: 'Claude.Color',
    sdk: 'anthropic',
  },
  gpt: {
    key: 'gpt',
    brand: 'GPT',
    name: 'GPT-6.2 Sol',
    id: 'gpt-6.2-sol',
    icon: 'OpenAI',
    sdk: 'openai',
  },
  gemini: {
    key: 'gemini',
    brand: 'Gemini',
    name: 'Gemini 4 Neon',
    id: 'gemini-4-neon',
    icon: 'Gemini.Color',
    sdk: 'gemini',
  },
  deepseek: {
    key: 'deepseek',
    brand: 'DeepSeek',
    name: 'DeepSeek V4.1 Flash',
    id: 'deepseek-v4.1-flash',
    icon: 'DeepSeek.Color',
    sdk: 'openai',
  },
}

export const ROUTE_MODEL_KEYS: ShowcaseModelKey[] = [
  'claude',
  'gpt',
  'gemini',
  'deepseek',
]

export const DEFAULT_SHOWCASE_MODEL: ShowcaseModelKey = 'gpt'
// [LLM Hub END: 官网首页改版（yunxiu 设计稿）展示模型] -- LLM Hub
