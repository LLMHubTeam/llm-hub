import {
  resolveLocalizedText,
  type LocalizedTextValue,
} from '@/lib/localized-text'

import type {
  BillingUsageFieldSchema,
  BillingUsageSchema,
  PricingModel,
} from '../types'
import {
  splitBillingExprAndRequestRules,
  type ParsedTaskTier,
  type TaskTierCondition,
} from './billing-expr'
import { formatBillingCondition } from './billing-expression/condition-display'
import { flattenBinary } from './billing-expression/display' // -- LLM Hub
import { compileBillingExpression } from './billing-expression/parser'
import { taskUsageComparison } from './billing-expression/task-display' // -- LLM Hub
import { visitExpression } from './billing-expression/types'
import { getTaskPricingDisplayTiers } from './task-matrix-display'

export function taskPriceLabel(
  description: LocalizedTextValue | undefined,
  field: string,
  language: string
): string {
  const localized =
    typeof description === 'object' && description
      ? { ...description, en: description.en?.trim() || field }
      : description
  return resolveLocalizedText(localized, language) || field
}

export function taskEnumLabel(
  definition: BillingUsageFieldSchema | undefined,
  value: string,
  language: string
): string {
  return taskPriceLabel(definition?.enumLabels?.[value], value, language)
}

export function taskUsageUnitLabel(
  definition: { unit?: string; unitLabel?: LocalizedTextValue } | undefined,
  language: string,
  fallback: string
): string {
  if (definition?.unit !== 'count') return fallback
  return resolveLocalizedText(definition.unitLabel, language) || fallback
}

export function taskPricingConditions(
  conditions: TaskTierCondition[],
  schema: BillingUsageSchema | undefined,
  language: string,
  t: (key: string) => string
): string {
  return conditions
    .map(({ field, value }) => {
      const definition = schema?.[field]
      const label = taskPriceLabel(definition?.description, field, language)
      if (definition?.type === 'boolean') {
        return `${label}: ${value === 'true' ? t('Yes') : t('No')}`
      }
      const optionLabel = taskEnumLabel(definition, value, language)
      return optionLabel !== value ? optionLabel : `${label}: ${optionLabel}`
    })
    .join(' · ')
}

export function hasSimpleTaskPricing(model: PricingModel): boolean {
  if (
    !model.billing_usage_schema ||
    model.billing_mode !== 'tiered_expr' ||
    !model.billing_expr
  ) {
    return false
  }
  const split = splitBillingExprAndRequestRules(model.billing_expr)
  if (split.requestRuleExpr?.trim()) return false
  const tiers = getTaskPricingDisplayTiers(
    split.billingExpr,
    model.billing_usage_schema
  )
  return tiers.length === 1 && !tiers[0].conditionText
}

// [LLM Hub BEGIN: 按数值用量条件分档的价格表] -- LLM Hub
const COMPARISON_SYMBOLS: Readonly<Record<string, string>> = {
  '==': '=',
  '!=': '≠',
  '<': '<',
  '<=': '≤',
  '>': '>',
  '>=': '≥',
}
const NEGATED_COMPARISONS: Readonly<Record<string, string>> = {
  '==': '!=',
  '!=': '==',
  '<': '>=',
  '<=': '>',
  '>': '<=',
  '>=': '<',
}
// [LLM Hub END: 按数值用量条件分档的价格表] -- LLM Hub

export function taskTierConditions(
  tier: ParsedTaskTier,
  schema: BillingUsageSchema | undefined,
  language: string,
  t: (key: string) => string
): string {
  const usage = taskPricingConditions(tier.conditions, schema, language, t)
  // [LLM Hub BEGIN: 按数值用量条件分档的价格表] -- LLM Hub
  // 原上游代码:
  // const time = tier.conditionText
  //   ? (formatBillingCondition(tier.conditionText, t, language) ??
  //     tier.conditionText)
  //   : ''
  // return [usage, time].filter(Boolean).join(' · ')
  // Numeric usage comparisons (Hailuo 768P 10s) read as "Billed duration ≥ 10s";
  // the remaining time conditions keep the upstream formatting.
  const numeric: string[] = []
  let conditionText = tier.conditionText ?? ''
  const compiled =
    conditionText && schema ? compileBillingExpression(conditionText) : null
  if (schema && compiled?.status === 'ready') {
    const rest: string[] = []
    for (const term of flattenBinary(compiled.ast, '&&')) {
      const negated = term.kind === 'unary' && term.operator === '!'
      const comparison = taskUsageComparison(
        term.kind === 'unary' && negated ? term.operand : term,
        schema
      )
      if (!comparison) {
        rest.push(conditionText.slice(term.start, term.end))
        continue
      }
      const operator = negated
        ? NEGATED_COMPARISONS[comparison.operator]
        : comparison.operator
      const seconds = schema[comparison.field].unit === 'second'
      numeric.push(
        `${t(seconds ? 'Billed duration' : 'Billed quantity')} ${COMPARISON_SYMBOLS[operator]} ${comparison.value}${seconds ? t('s') : ''}`
      )
    }
    if (numeric.length > 0) conditionText = rest.join(' && ')
  }
  const time = conditionText
    ? (formatBillingCondition(conditionText, t, language) ?? conditionText)
    : ''
  return [usage, ...numeric, time].filter(Boolean).join(' · ')
  // [LLM Hub END: 按数值用量条件分档的价格表] -- LLM Hub
}

export function pricingDisplayFallbackKey(
  expression: string,
  schema: BillingUsageSchema | null | undefined
): string {
  const compiled = compileBillingExpression(expression)
  let missingUsageMetadata = false
  if (compiled.status === 'ready') {
    visitExpression(compiled.ast, (node) => {
      if (node.kind !== 'call' || node.name !== 'u') return
      const key = node.args[0]
      if (
        !schema ||
        key.kind !== 'literal' ||
        typeof key.value !== 'string' ||
        !Object.hasOwn(schema, key.value)
      ) {
        missingUsageMetadata = true
      }
    })
  }
  return missingUsageMetadata
    ? 'Task usage metadata is unavailable. Pricing details cannot be displayed.'
    : 'This expression cannot be expanded into a price table. View the original expression below.'
}
