import { useStatus } from '@/hooks/use-status'
import { parseHeaderNavModulesFromStatus } from '@/lib/nav-modules'

export const families = {
  '/claude-api': { name: 'Claude API', family: 'claude', doc: '395160190e0' },
  '/gpt-api': { name: 'GPT API', family: 'gpt', doc: '395160172e0' },
  '/gemini-api': { name: 'Gemini API', family: 'gemini', doc: '395160191e0' },
} as const

export type FamilyPath = keyof typeof families

// Apifox page IDs belong to the LLM Hub project. Other sites use their own docs link.
export const apifoxOrigin = 'https://docs.llmhub.com.cn'

export function useDocsUrl() {
  const { status } = useStatus()
  const url = status?.docs_link
  if (
    !parseHeaderNavModulesFromStatus(status).docs ||
    typeof url !== 'string'
  ) {
    return
  }
  if (!/^https?:\/\//i.test(url)) return
  return url.replace(/\/+$/, '')
}
