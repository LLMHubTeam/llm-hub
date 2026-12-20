import { api } from '@/lib/api'
import { requireServerSuccess } from '@/lib/server-error-message'

import type { ChatwootIdentity } from './lib/chatwoot-sdk'

/** Signed identity of the current user for the Chatwoot widget. */
export async function getChatwootIdentity(): Promise<ChatwootIdentity> {
  const res = await api.get('/api/user/chatwoot/identity')
  return requireServerSuccess(res.data).data as ChatwootIdentity
}
