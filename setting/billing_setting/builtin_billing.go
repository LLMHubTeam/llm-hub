package billing_setting

import "github.com/QuantumNous/new-api/constant"

// deepSeekPeak is DeepSeek's peak window: Monday to Friday, 09:00-12:00 and
// 14:00-18:00 Beijing time. The Chinese public holidays DeepSeek bills
// off-peak are not known in advance and bill at peak here.
const deepSeekPeak = `weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && ((hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12) || (hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18))`

const deepSeekFlashExpr = deepSeekPeak + ` ? tier("peak", p * 0.3 + cr * 0.006 + c * 1.2) : tier("off_peak", p * 0.15 + cr * 0.003 + c * 0.6)`

// Built-in token prices use actual USD per million tokens. Keep new model
// defaults here instead of splitting them across the legacy ratio tables.
var builtinBillingExpr = map[string]string{
	// https://developers.openai.com/api/docs/pricing (Standard, 2026-09-09).
	// The Images API reports image output in output_tokens, normalized to c.
	"gpt-image-2":            `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	"gpt-image-2.5-sunburst": `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	"gpt-image-2.5-flare":    `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	// https://developers.openai.com/api/docs/models/gpt-6-astra
	// Standard pricing; the long-context rates apply to the whole request.
	// Do not infer service-tier discounts from incoming request parameters:
	// channels filter service_tier by default, so it may not reach the upstream.
	"gpt-6-astra": `len <= 272000 ? tier("standard", p * 10 + c * 50 + cr * 1 + cc * 12.5) : tier("long_context", p * 20 + c * 75 + cr * 2 + cc * 25)`,
	"gpt-6-sol":   `len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.2 + cc * 2.5) : tier("long_context", p * 4 + c * 15 + cr * 0.4 + cc * 5)`,
	"gpt-6-luna":  `len <= 272000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125) : tier("long_context", p * 0.2 + c * 0.75 + cr * 0.02 + cc * 0.25)`,
	"gpt-6.1-sol": `len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.1 + cc * 2.5) : tier("long_context", p * 4 + c * 15 + cr * 0.2 + cc * 5)`,

	// [LLM Hub BEGIN: Google Veo 3.1 官方阶梯计费表达式] -- LLM Hub
	// https://ai.google.dev/gemini-api/docs/pricing#veo-3.1
	// Google Veo 3.1 Standard: 720p/1080p $0.40/s, 4k $0.60/s
	"veo-3.1-generate-001":     `u("resolution") == "4k" ? tier("4k", u("seconds") * 0.6) : tier("standard", u("seconds") * 0.4)`,
	"veo-3.1-generate-preview": `u("resolution") == "4k" ? tier("4k", u("seconds") * 0.6) : tier("standard", u("seconds") * 0.4)`,

	// Google Veo 3.1 Fast: 720p $0.10/s, 1080p $0.12/s, 4k $0.30/s
	"veo-3.1-fast-generate-001":     `u("resolution") == "4k" ? tier("4k", u("seconds") * 0.3) : u("resolution") == "1080p" ? tier("1080p", u("seconds") * 0.12) : tier("720p", u("seconds") * 0.1)`,
	"veo-3.1-fast-generate-preview": `u("resolution") == "4k" ? tier("4k", u("seconds") * 0.3) : u("resolution") == "1080p" ? tier("1080p", u("seconds") * 0.12) : tier("720p", u("seconds") * 0.1)`,

	// Google Veo 3.1 Lite: 720p $0.05/s, 1080p $0.08/s (4k output not supported)
	"veo-3.1-lite-generate-001":     `u("resolution") == "1080p" ? tier("1080p", u("seconds") * 0.08) : tier("720p", u("seconds") * 0.05)`,
	"veo-3.1-lite-generate-preview": `u("resolution") == "1080p" ? tier("1080p", u("seconds") * 0.08) : tier("720p", u("seconds") * 0.05)`,
	// [LLM Hub END: Google Veo 3.1 官方阶梯计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: Google Gemini 4 Argon 官方计费表达式] -- LLM Hub
	// https://ai.google.dev/gemini-api/docs/pricing#gemini-4-argon
	// Pricing through November 30, 2026: Input $2.00/1M, Output $10.00/1M, Context caching $0.10/1M
	// (Standard pricing starting December 1, 2026: Input $4.00/1M, Output $20.00/1M, Context caching $0.20/1M)
	"gemini-4-argon": `tier("base", p * 2 + c * 10 + cr * 0.1)`,
	// [LLM Hub END: Google Gemini 4 Argon 官方计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: Claude 5 系列官方定价表达式] -- LLM Hub
	// https://docs.anthropic.com/en/docs/about-claude/models
	"claude-sonnet-5":   `tier("base", p * 2 + c * 10 + cr * 0.2 + cc * 2.5 + cc1h * 4)`,
	"claude-sonnet-5-5": `tier("base", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc1h * 4)`,
	"claude-opus-5":     `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-5-5":   `tier("base", p * 4 + c * 20 + cr * 0.2 + cc * 5 + cc1h * 8)`,
	"claude-fable-5":    `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc1h * 20)`,
	"claude-fable-5-1":  `tier("base", p * 10 + c * 50 + cr * 0.25 + cc * 12.5 + cc1h * 20)`,
	"claude-haiku-5-5":  `len <= 100000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125 + cc1h * 0.2) : tier("long_context", p * 0.5 + c * 2.5 + cr * 0.05 + cc * 0.625 + cc1h * 1)`,
	// [LLM Hub END: Claude 5 系列官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: Alibaba Qwen Image 3.0 官方计费表达式] -- LLM Hub
	// https://help.aliyun.com/zh/model-studio/
	// qwen-image-3.0: 1K/2K 0.18元/张 (~$0.025)
	"qwen-image-3.0": `tier("standard", u("image_count") * 0.025)`,
	// qwen-image-3.0-pro: 1K 0.25元/张 (~$0.035), 2K 0.50元/张 (~$0.07)
	"qwen-image-3.0-pro": `u("resolution") == "2K" ? tier("2k", u("image_count") * 0.07) : tier("1k", u("image_count") * 0.035)`,
	// [LLM Hub END: Alibaba Qwen Image 3.0 官方计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: xAI Grok 4.7 官方阶梯计费表达式] -- LLM Hub
	// https://docs.x.ai/developers/pricing
	"grok-4.7": `len < 200000 ? tier("standard", p * 2 + c * 6 + cr * 0.5) : tier("long_context", p * 4 + c * 12 + cr * 1)`,
	// [LLM Hub END: xAI Grok 4.7 官方阶梯计费表达式] -- LLM Hub

	// https://api-docs.deepseek.com/quick_start/pricing (2026-10-17). Off-peak
	// is half the peak price. deepseek-v4-flash and deepseek-v4-flash-vision-exp
	// run on V4.1 Flash and bill at the Flash price. Images bill as input
	// tokens, and there is no cache-write price.
	"deepseek-flash":               deepSeekFlashExpr,
	"deepseek-v4-flash":            deepSeekFlashExpr,
	"deepseek-v4-flash-vision-exp": deepSeekFlashExpr,
	"deepseek-v4-pro":              deepSeekPeak + ` ? tier("peak", p * 1.32 + cr * 0.044 + c * 3.96) : tier("off_peak", p * 0.66 + cr * 0.022 + c * 1.98)`,
	// The Search and Fetch API routing names: $0.75 per 1,000 successful
	// requests each, the same pricing page. The calls carry no tokens.
	constant.DeepSeekSearchModel: `tier("request", fixed(0.00075))`,
	constant.DeepSeekFetchModel:  `tier("request", fixed(0.00075))`,
}
