// ----------------------------------------------------------------------------
// Pricing Types
// ----------------------------------------------------------------------------

export type PricingVendor = {
  id: number
  name: string
  icon?: string
  description?: string
}

export type BillingUsageUnit = 'second' | 'count' | 'token' | 'credit'

export type BillingUsageFieldSchema = {
  type?: 'number' | 'boolean'
  unit?: BillingUsageUnit
  maxSeconds?: number
  unitLabel?: string | Record<string, string>
  enum?: string[]
  enumLabels?: Record<string, string | Record<string, string>>
  description?: string | Record<string, string>
}

export type BillingUsageSchema = Record<string, BillingUsageFieldSchema>

export type BillingUsageExample = {
  label: string
  facts: Record<string, string | number>
}

export type BillingPluginVariant = {
  enable_groups?: string[]
  plugin_key: string
  plugin_name: string
  icon?: string
  billing_expr: string
  billing_mode?: 'ratio' | 'tiered_expr'
  billing_usage_schema: BillingUsageSchema
  billing_usage_examples?: BillingUsageExample[]
}

// [LLM Hub BEGIN: 端点信息含路径和方法] -- LLM Hub
export type EndpointItem = {
  path?: string
  method?: string
}
// [LLM Hub END: 端点信息含路径和方法] -- LLM Hub

export type PricingModel = {
  billing_plugin_variants?: BillingPluginVariant[]
  billing_plugin_usage_schemas?: Record<string, BillingUsageSchema>
  // Requests outside the plugin variants still pay the model-level price.
  ordinary_pricing?: boolean
  ordinary_pricing_groups?: string[]
  price_unavailable?: boolean
  id: number
  model_name: string
  description?: string
  icon?: string
  vendor_id?: number
  vendor_name?: string
  vendor_icon?: string
  vendor_description?: string
  quota_type: number
  model_ratio: number
  completion_ratio: number
  model_price?: number
  cache_ratio?: number | null
  create_cache_ratio?: number | null
  image_ratio?: number | null
  audio_ratio?: number | null
  audio_completion_ratio?: number | null
  enable_groups: string[]
  tags?: string
  supported_endpoint_types?: string[]
  custom_endpoints?: Record<string, EndpointItem> // -- LLM Hub
  key?: string
  group_ratio?: Record<string, number>
  /** Billing mode (e.g. "tiered_expr") used to flag dynamic pricing */
  billing_mode?: string
  /** Raw expression describing dynamic / tiered billing */
  billing_expr?: string
  /** Task-plugin usage facts and their billing units. */
  billing_usage_schema?: BillingUsageSchema
  /** Display-only labeled usage vectors for pricing examples. */
  billing_usage_examples?: BillingUsageExample[]
  /** Pricing version returned by backend, useful for cache busting */
  pricing_version?: string
  // [LLM Hub BEGIN: 模型排序权重字段] -- LLM Hub
  /** Admin-configured display order (0 = unset, floats to end) */
  sort_order?: number // -- LLM Hub
  // [LLM Hub END: 模型排序权重字段] -- LLM Hub
  /**
   * Optional model metadata fields reserved for backend-provided catalog data.
   * Keep them data-driven; do not synthesize display values on the client.
   */
  context_length?: number
  max_output_tokens?: number
  knowledge_cutoff?: string
  release_date?: string
  parameter_count?: string
  input_modalities?: Modality[]
  output_modalities?: Modality[]
  capabilities?: ModelCapability[]
}

/** Input/output modalities supported by a model. */
export type Modality = 'text' | 'image' | 'audio' | 'video' | 'file'

/** Functional capabilities a model exposes. */
export type ModelCapability =
  | 'function_calling'
  | 'streaming'
  | 'vision'
  | 'json_mode'
  | 'structured_output'
  | 'reasoning'
  | 'tools'
  | 'system_prompt'
  | 'web_search'
  | 'code_interpreter'
  | 'caching'
  | 'embeddings'

/** Model names in each server-ordered sort; unlisted models follow by name. */
export type ModelOrder = Record<'recommended' | 'requests' | 'tokens', string[]>

export type PricingData = {
  success: boolean
  message?: string
  data: PricingModel[]
  vendors: PricingVendor[]
  group_ratio: Record<string, number>
  usable_group: Record<string, { desc: string; ratio: number }>
  // 原上游代码: supported_endpoint: Record<string, string> -- LLM Hub
  supported_endpoint: Record<string, EndpointItem> // -- LLM Hub
  auto_groups: string[]
  model_order?: ModelOrder
  rate_limit?: PricingRateLimit // -- LLM Hub
}

// [LLM Hub BEGIN: 定价页展示分组请求限流] -- LLM Hub
/** Per-group request caps over one window; total 0 means unlimited. */
export type GroupRateLimit = { total: number; success: number }

/** Model request rate limits the viewer's token groups get. */
export type PricingRateLimit = {
  enabled: boolean
  duration_minutes: number
  groups: Record<string, GroupRateLimit>
}
// [LLM Hub END: 定价页展示分组请求限流] -- LLM Hub

export type TokenUnit = 'M' | 'K'
export type PriceType =
  | 'input'
  | 'output'
  | 'cache'
  | 'create_cache'
  | 'image'
  | 'audio_input'
  | 'audio_output'
export type QuotaType = 0 | 1 // 0: token-based, 1: per-request
