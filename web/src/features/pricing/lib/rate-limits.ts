import type { GroupRateLimit, PricingModel, PricingRateLimit } from '../types'

export type GroupRateLimitRow = GroupRateLimit & { group: string }

/**
 * Rows for the groups that can call the model and have a model request rate
 * limit. Returns no rows when the site does not limit model requests.
 */
export function buildRateLimitRows(
  model: PricingModel,
  rateLimit: PricingRateLimit | undefined
): GroupRateLimitRow[] {
  if (!rateLimit?.enabled) return []
  const limitedGroups = Object.keys(rateLimit.groups)
  const modelGroups = model.enable_groups ?? []
  const groups = modelGroups.includes('all')
    ? limitedGroups
    : modelGroups.filter((group) => Object.hasOwn(rateLimit.groups, group))

  return groups
    .filter((group) => group !== 'auto')
    .sort((a, b) => a.localeCompare(b))
    .map((group) => ({ group, ...rateLimit.groups[group] }))
}
