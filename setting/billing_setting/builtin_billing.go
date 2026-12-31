package billing_setting

import "github.com/QuantumNous/new-api/constant"

// DeepSeek bills weekends at off-peak rates even on makeup workdays.
const deepSeekPeak = `weekday("Asia/Shanghai") >= 1 && weekday("Asia/Shanghai") <= 5 && ((hour("Asia/Shanghai") >= 9 && hour("Asia/Shanghai") < 12) || (hour("Asia/Shanghai") >= 14 && hour("Asia/Shanghai") < 18)) && !holiday("CN")`

// 原上游代码: const deepSeekFlashExpr = deepSeekPeak + ` ? tier("peak", p * 0.3 + cr * 0.006 + c * 1.2) : tier("off_peak", p * 0.15 + cr * 0.003 + c * 0.6)` -- LLM Hub
// 本地按 1 USD = 8 RMB 换算人民币官方价。 -- LLM Hub
const deepSeekFlashExpr = deepSeekPeak + ` ? tier("peak", p * 0.25 + cr * 0.005 + c * 1) : tier("off_peak", p * 0.125 + cr * 0.0025 + c * 0.5)` // -- LLM Hub

// [LLM Hub BEGIN: Vidu 按上报积分结算] -- LLM Hub
// viduCredits settles a Vidu task on the credits Vidu reports on completion,
// at 0.03125 RMB ($0.00390625) per credit; the estimate after it reserves the
// task at submission, before Vidu reports any credits.
const viduCredits = `(u("credits") ?? 0) > 0 ? tier("credits", u("credits") * 0.00390625) : `

// [LLM Hub END: Vidu 按上报积分结算] -- LLM Hub
// Built-in token prices use actual USD per million tokens. Keep new model
// defaults here instead of splitting them across the legacy ratio tables.
var builtinBillingExpr = map[string]string{
	// QwenCloud Singapore (International), USD per processed audio second
	// for Flash and per recognized speech second for Filetrans.
	// https://docs.qwencloud.com/developer-guides/getting-started/model-prices
	"qwen-audio-3.0-asr-flash":           `tier("base", u("seconds") * 0.000035)`,
	"qwen-audio-3.0-asr-flash-filetrans": `tier("base", u("seconds") * 0.000035)`,
	// https://developers.openai.com/api/docs/pricing (Standard, 2026-09-09).
	// The Images API reports image output in output_tokens, normalized to c.
	"gpt-image-2":            `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	"gpt-image-2.6-sunburst": `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`, // -- LLM Hub
	"gpt-image-2.6-flare":    `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`, // -- LLM Hub
	"gpt-image-2.5-sunburst": `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	"gpt-image-2.5-flare":    `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 30)`,
	"gpt-image-1.5":          `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 32)`,    // -- LLM Hub
	"chatgpt-image-latest":   `tier("standard", p * 5 + cr * 1.25 + img * 8 + img_cr * 2 + c * 32)`,    // -- LLM Hub
	"gpt-image-1-mini":       `tier("standard", p * 2 + cr * 0.2 + img * 2.5 + img_cr * 0.25 + c * 8)`, // -- LLM Hub
	// https://developers.openai.com/api/docs/models/gpt-6-astra
	// https://developers.openai.com/api/docs/pricing (Standard, 2026-10-22):
	// cc is the 30m cache write and cc12h the 12h write. The long-context
	// rates apply to the whole request.
	// Do not infer service-tier discounts from incoming request parameters:
	// channels filter service_tier by default, so it may not reach the upstream.
	// [LLM Hub BEGIN: OpenAI 其他模型官方阶梯计费表达式] -- LLM Hub
	// 本块中 gpt-6-astra 为上游原有条目，其余为本地新增。
	// GPT-6.3 Astra: same Standard rates as GPT-6.2 Astra (pricing page, 2026-12-12).
	"gpt-6.3-astra":             `len <= 272000 ? tier("standard", p * 8 + c * 40 + cr * 0.4 + cc * 10 + cc12h * 20) : tier("long_context", p * 16 + c * 60 + cr * 0.8 + cc * 20 + cc12h * 40)`,
	"gpt-6.2-astra":             `len <= 272000 ? tier("standard", p * 8 + c * 40 + cr * 0.4 + cc * 10 + cc12h * 20) : tier("long_context", p * 16 + c * 60 + cr * 0.8 + cc * 20 + cc12h * 40)`,
	"gpt-6.2-sol":               `len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc12h * 5) : tier("long_context", p * 4 + c * 15 + cr * 0.2 + cc * 5 + cc12h * 10)`,
	"gpt-6-astra":               `len <= 272000 ? tier("standard", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc12h * 25) : tier("long_context", p * 20 + c * 75 + cr * 2 + cc * 25 + cc12h * 50)`,
	"gpt-6-sol":                 `len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.2 + cc * 2.5 + cc12h * 5) : tier("long_context", p * 4 + c * 15 + cr * 0.4 + cc * 5 + cc12h * 10)`,
	"gpt-6-luna":                `len <= 272000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125 + cc12h * 0.25) : tier("long_context", p * 0.2 + c * 0.75 + cr * 0.02 + cc * 0.25 + cc12h * 0.5)`,
	"gpt-6.1-terra":             `len <= 272000 ? tier("standard", p * 1 + c * 5 + cr * 0.05 + cc * 1.25 + cc12h * 2.5) : tier("long_context", p * 2 + c * 7.5 + cr * 0.1 + cc * 2.5 + cc12h * 5)`,
	"gpt-6-cyber":               `tier("standard", p * 20 + c * 100 + cr * 2 + cc * 25 + cc12h * 50)`,
	"gpt-6-rosalind":            `len <= 272000 ? tier("standard", p * 15 + c * 75 + cr * 1.5 + cc * 18.75 + cc12h * 37.5) : tier("long_context", p * 30 + c * 112.5 + cr * 3 + cc * 37.5 + cc12h * 75)`,
	"gpt-6-astra-law":           `tier("standard", p * 10 + c * 50 + cr * 1)`,
	"gpt-6.1-sol":               `len <= 272000 ? tier("standard", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc12h * 5) : tier("long_context", p * 4 + c * 15 + cr * 0.2 + cc * 5 + cc12h * 10)`,
	"gpt-5.6-sol":               `len <= 272000 ? tier("standard", p * 4 + c * 20 + cr * 0.4 + cc * 5 + cc12h * 10) : tier("long_context", p * 8 + c * 30 + cr * 0.8 + cc * 10 + cc12h * 20)`,
	"gpt-5.6-terra":             `len <= 272000 ? tier("standard", p * 2 + c * 12 + cr * 0.2 + cc * 2.5 + cc12h * 5) : tier("long_context", p * 4 + c * 18 + cr * 0.4 + cc * 5 + cc12h * 10)`,
	"gpt-5.6-luna":              `len <= 272000 ? tier("standard", p * 0.2 + c * 1.2 + cr * 0.02 + cc * 0.25 + cc12h * 0.5) : tier("long_context", p * 0.4 + c * 1.8 + cr * 0.04 + cc * 0.5 + cc12h * 1)`,
	"gpt-5.6-cyber":             `tier("standard", p * 12.5 + c * 75 + cr * 1.25 + cc * 15.625 + cc12h * 31.25)`,
	"gpt-5.5":                   `len <= 272000 ? tier("standard", p * 5 + c * 30 + cr * 0.5) : tier("long_context", p * 10 + c * 45 + cr * 1)`,
	"gpt-5.5-pro":               `len <= 272000 ? tier("standard", p * 30 + c * 180) : tier("long_context", p * 60 + c * 270)`,
	"gpt-5.5-cyber":             `tier("standard", p * 12.5 + c * 75 + cr * 1.25)`,
	"gpt-5.4":                   `len <= 272000 ? tier("standard", p * 2.5 + c * 15 + cr * 0.25) : tier("long_context", p * 5 + c * 22.5 + cr * 0.5)`,
	"gpt-5.4-pro":               `len <= 272000 ? tier("standard", p * 30 + c * 180) : tier("long_context", p * 60 + c * 270)`,
	"gpt-5.4-mini":              `tier("standard", p * 0.75 + c * 4.5 + cr * 0.075)`,
	"gpt-5.4-nano":              `tier("standard", p * 0.2 + c * 1.25 + cr * 0.02)`,
	"gpt-5.3-codex":             `tier("standard", p * 1.75 + c * 14 + cr * 0.175)`,
	"gpt-5.2":                   `tier("standard", p * 1.75 + c * 14 + cr * 0.175)`,
	"gpt-5.2-pro":               `tier("standard", p * 21 + c * 168)`,
	"gpt-5.1":                   `tier("standard", p * 1.25 + c * 10 + cr * 0.125)`,
	"gpt-5-pro":                 `tier("standard", p * 15 + c * 120)`,
	"gpt-5-search-api":          `tier("standard", p * 1.25 + c * 10 + cr * 0.125)`,
	"gpt-rosalind-research":     `tier("standard", p * 5 + c * 25 + cr * 0.5)`,
	"gpt-rosalind-discovery":    `tier("standard", p * 5 + c * 25 + cr * 0.5)`,
	"chat-latest":               `tier("standard", p * 5 + c * 30 + cr * 0.5)`,
	"gpt-realtime-2.1":          `tier("standard", p * 4 + c * 24 + cr * 0.4 + ai * 32 + ao * 64 + img * 5 + img_cr * 0.5)`,
	"gpt-realtime-2.1-mini":     `tier("standard", p * 0.6 + c * 2.4 + cr * 0.06 + ai * 10 + ao * 20 + img * 0.8 + img_cr * 0.08)`,
	"gpt-realtime-2":            `tier("standard", p * 4 + c * 24 + cr * 0.4 + ai * 32 + ao * 64 + img * 5 + img_cr * 0.5)`,
	"gpt-realtime-1.5":          `tier("standard", p * 4 + c * 16 + cr * 0.4 + ai * 32 + ao * 64 + img * 5 + img_cr * 0.5)`,
	"gpt-realtime-mini":         `tier("standard", p * 0.6 + c * 2.4 + cr * 0.06 + ai * 10 + ao * 20 + img * 0.8 + img_cr * 0.08)`,
	"gpt-realtime":              `tier("standard", p * 4 + c * 16 + cr * 0.4 + ai * 32 + ao * 64 + img * 5 + img_cr * 0.5)`,
	"gpt-audio-1.5":             `tier("standard", p * 2.5 + c * 10 + ai * 32 + ao * 64)`,
	"gpt-audio-mini":            `tier("standard", p * 0.6 + c * 2.4 + ai * 10 + ao * 20)`,
	"gpt-audio":                 `tier("standard", p * 2.5 + c * 10 + ai * 32 + ao * 64)`,
	"gpt-4o-transcribe":         `tier("standard", p * 2.5 + ai * 2.5 + c * 10)`,
	"gpt-4o-mini-transcribe":    `tier("standard", p * 1.25 + ai * 1.25 + c * 5)`,
	"gpt-4o-transcribe-diarize": `tier("standard", p * 2.5 + ai * 2.5 + c * 10)`,
	// [LLM Hub END: OpenAI 其他模型官方阶梯计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: Google Veo 3.1 官方阶梯计费表达式] -- LLM Hub
	// https://ai.google.dev/gemini-api/docs/pricing#veo-3.1
	// Billed at the video+audio price for every request. Vertex AI also lists a lower video-only price
	// (generateAudio=false); it is deliberately not applied.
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

	// [LLM Hub BEGIN: Google Gemini 4 官方计费表达式] -- LLM Hub
	// https://ai.google.dev/gemini-api/docs/pricing#gemini-4-argon
	// Carbon and Argon: Input $4.00/1M, Output $20.00/1M, Context caching $0.20/1M (launch promo ended November 30, 2026;
	// Argon is deprecated and routes to Carbon at Carbon rates on December 15, 2026)
	"gemini-4-carbon": `tier("base", p * 4 + c * 20 + cr * 0.2)`,
	"gemini-4-argon":  `tier("base", p * 4 + c * 20 + cr * 0.2)`,
	// Neon: Input $3.00/1M, Output $15.00/1M, Context caching $0.15/1M (no scheduled change)
	"gemini-4-neon": `tier("base", p * 3 + c * 15 + cr * 0.15)`,
	// Hydrogen: Input $1.50/1M, Output $7.50/1M, Context caching $0.075/1M (no scheduled change)
	"gemini-4-hydrogen": `tier("base", p * 1.5 + c * 7.5 + cr * 0.075)`,
	// https://aistudio.google.com/docs/models/gemini-helium (Standard, 2026-12-19):
	// Helium: Input $1.50/1M (all modalities), Output $7.50/1M incl. thinking,
	// implicit context caching $0.075/1M; no long-context tier, no explicit caching.
	"gemini-helium": `tier("base", p * 1.5 + c * 7.5 + cr * 0.075)`,
	// Gemini 2.5 Pro 官方阶梯计费（<=200k: $1.25/$10/$0.125; >200k: $2.50/$15/$0.25）
	"gemini-2.5-pro":                     `len <= 200000 ? tier("standard", p * 1.25 + c * 10 + cr * 0.125) : tier("long_context", p * 2.5 + c * 15 + cr * 0.25)`,
	"gemini-3.8-flash":                   `tier("base", p * 0.75 + c * 3.75 + cr * 0.075)`,
	"gemini-3.6-flash":                   `tier("base", p * 0.75 + c * 3.75 + cr * 0.075)`,
	"gemini-3.5-flash-lite":              `tier("base", p * 0.3 + c * 2.5 + cr * 0.03)`,
	"gemini-3.1-flash-lite":              `tier("base", p * 0.25 + ai * 0.5 + c * 1.5 + cr * 0.025)`,
	"gemini-3.1-pro-preview":             `len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)`,
	"gemini-3.1-pro-preview-customtools": `len <= 200000 ? tier("standard", p * 2 + c * 12 + cr * 0.2) : tier("long_context", p * 4 + c * 18 + cr * 0.4)`,
	"gemini-3-flash-preview":             `tier("base", p * 0.5 + ai * 1 + c * 3 + cr * 0.05)`,
	"gemini-2.5-flash-lite":              `tier("base", p * 0.1 + ai * 0.3 + c * 0.4 + cr * 0.01)`,
	// Gemini Omni is video generation served by the vertex-ai task plugin, which
	// reports input_tokens, output_tokens (text, including thinking) and
	// video_tokens. Task expressions only read those usage facts through u();
	// p and c are always zero there, so a p/c expression would bill nothing.
	// https://ai.google.dev/gemini-api/docs/pricing (Standard): input $1.50
	// (text/image/video), text output $9.00, video output $12.00 for 1.2 and
	// $17.50 for the old 1.1. From 2026-12-03 requests to gemini-omni-1.1-flash
	// route to 1.2 and bill at the 1.2 rates; the preview aliases stay at 1.1.
	"gemini-omni-1.2-flash":                         `tier("base", u("input_tokens") * 1.5 / 1000000 + u("output_tokens") * 9 / 1000000 + u("video_tokens") * 12 / 1000000)`,
	"gemini-omni-1.1-flash":                         `tier("base", u("input_tokens") * 1.5 / 1000000 + u("output_tokens") * 9 / 1000000 + u("video_tokens") * 12 / 1000000)`,
	"gemini-omni-1.1-flash-preview":                 `tier("base", u("input_tokens") * 1.5 / 1000000 + u("output_tokens") * 9 / 1000000 + u("video_tokens") * 17.5 / 1000000)`,
	"gemini-omni-flash-preview":                     `tier("base", u("input_tokens") * 1.5 / 1000000 + u("output_tokens") * 9 / 1000000 + u("video_tokens") * 17.5 / 1000000)`,
	"gemini-nano-banana-3":                          `tier("standard", p * 1.5 + c * 7.5 + img_o * 30)`,
	"gemini-nano-banana-2.1":                        `tier("standard", p * 1.5 + c * 7.5 + img_o * 30)`,
	"gemini-3.1-flash-image":                        `tier("standard", p * 0.5 + c * 3 + img_o * 60)`,
	"gemini-3.1-flash-lite-image":                   `tier("standard", p * 0.25 + c * 1.5 + img_o * 30)`,
	"gemini-3-pro-image":                            `tier("standard", p * 2 + c * 12 + img_o * 120)`,
	"gemini-2.5-flash-image":                        `tier("standard", p * 0.3 + c * 2.5 + img_o * 30)`,
	"gemini-3.8-flash-tts":                          `tier("base", p * 0.5 + c * 9 + ao * 9)`,
	"gemini-3.8-flash-lite-tts":                     `tier("base", p * 0.5 + c * 6 + ao * 6)`,
	"gemini-3.1-flash-tts-preview":                  `tier("base", p * 1 + c * 20 + ao * 20)`,
	"gemini-3.5-transcribe":                         `tier("base", p * 2 + ai * 2 + c * 12)`,
	"gemini-3.5-transcribe-live":                    `tier("base", p * 3.5 + ai * 3.5 + c * 21)`,
	"gemini-3.5-live-translate-preview":             `tier("base", p * 3.5 + ai * 3.5 + c * 21 + ao * 21)`,
	"gemini-3.8-live":                               `tier("base", p * 0.75 + ai * 3 + img * 1 + c * 4.5 + ao * 12)`,
	"gemini-3.8-live-extended-thinking":             `tier("base", p * 0.75 + ai * 3 + img * 1 + c * 4.5 + ao * 12)`,
	"gemini-3.1-flash-live-preview":                 `tier("base", p * 0.75 + ai * 3 + img * 1 + c * 4.5 + ao * 12)`,
	"gemini-2.5-flash-native-audio-preview-12-2025": `tier("base", p * 0.5 + ai * 3 + c * 2 + ao * 12)`,
	"gemini-2.5-flash-preview-tts":                  `tier("base", p * 0.5 + c * 10 + ao * 10)`,
	"gemini-2.5-pro-preview-tts":                    `tier("base", p * 1 + c * 20 + ao * 20)`,
	"gemini-robotics-er-2-preview":                  `tier("base", p * 1 + c * 5 + cr * 0.1)`,
	"gemini-robotics-er-2-streaming-preview":        `tier("base", p * 1 + c * 5)`,
	"lyria-3.5":                                     `tier("request", fixed(0.08))`,
	"lyria-3-clip-preview":                          `tier("request", fixed(0.04))`,
	"lyria-3-pro-preview":                           `tier("request", fixed(0.08))`,
	"gemini-embedding-2":                            `tier("base", p * 0.2)`,
	// [LLM Hub END: Google Gemini 4 官方计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: Claude 5 系列官方定价表达式] -- LLM Hub
	// https://docs.anthropic.com/en/docs/about-claude/models
	"claude-sonnet-5":   `tier("base", p * 2 + c * 10 + cr * 0.2 + cc * 2.5 + cc1h * 4)`,
	"claude-sonnet-5-5": `tier("base", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc1h * 4)`,
	"claude-sonnet-5.5": `tier("base", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc1h * 4)`,
	"claude-sonnet-5-6": `tier("base", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc1h * 4)`,
	"claude-sonnet-5.6": `tier("base", p * 2 + c * 10 + cr * 0.1 + cc * 2.5 + cc1h * 4)`,
	"claude-opus-5":     `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-5-5":   `tier("base", p * 4 + c * 20 + cr * 0.2 + cc * 5 + cc1h * 8)`,
	"claude-opus-5.5":   `tier("base", p * 4 + c * 20 + cr * 0.2 + cc * 5 + cc1h * 8)`,
	"claude-opus-5-6":   `tier("base", p * 4 + c * 20 + cr * 0.2 + cc * 5 + cc1h * 8)`,
	"claude-opus-5.6":   `tier("base", p * 4 + c * 20 + cr * 0.2 + cc * 5 + cc1h * 8)`,
	"claude-fable-5":    `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc1h * 20)`,
	"claude-fable-5-1":  `tier("base", p * 10 + c * 50 + cr * 0.25 + cc * 12.5 + cc1h * 20)`,
	"claude-fable-5.1":  `tier("base", p * 10 + c * 50 + cr * 0.25 + cc * 12.5 + cc1h * 20)`,
	"claude-fable-5-2":  `tier("base", p * 8 + c * 40 + cr * 0.2 + cc * 10 + cc1h * 16)`,
	"claude-fable-5.2":  `tier("base", p * 8 + c * 40 + cr * 0.2 + cc * 10 + cc1h * 16)`,
	"claude-haiku-5-5":  `len <= 100000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125 + cc1h * 0.2) : tier("long_context", p * 0.5 + c * 2.5 + cr * 0.05 + cc * 0.625 + cc1h * 1)`,
	"claude-haiku-5.5":  `len <= 100000 ? tier("standard", p * 0.1 + c * 0.5 + cr * 0.01 + cc * 0.125 + cc1h * 0.2) : tier("long_context", p * 0.5 + c * 2.5 + cr * 0.05 + cc * 0.625 + cc1h * 1)`,
	"claude-haiku-4-5":  `tier("base", p * 1 + c * 5 + cr * 0.1 + cc * 1.25 + cc1h * 2)`,
	"claude-haiku-4.5":  `tier("base", p * 1 + c * 5 + cr * 0.1 + cc * 1.25 + cc1h * 2)`,
	"claude-mythos-5-1": `tier("base", p * 10 + c * 50 + cr * 0.25 + cc * 12.5 + cc1h * 20)`,
	"claude-mythos-5.1": `tier("base", p * 10 + c * 50 + cr * 0.25 + cc * 12.5 + cc1h * 20)`,
	"claude-mythos-5-2": `tier("base", p * 8 + c * 40 + cr * 0.2 + cc * 10 + cc1h * 16)`,
	"claude-mythos-5.2": `tier("base", p * 8 + c * 40 + cr * 0.2 + cc * 10 + cc1h * 16)`,
	"claude-mythos-5":   `tier("base", p * 10 + c * 50 + cr * 1 + cc * 12.5 + cc1h * 20)`,
	"claude-sonnet-4-6": `tier("base", p * 3 + c * 15 + cr * 0.3 + cc * 3.75 + cc1h * 6)`,
	"claude-sonnet-4.6": `tier("base", p * 3 + c * 15 + cr * 0.3 + cc * 3.75 + cc1h * 6)`,
	"claude-sonnet-4-5": `tier("base", p * 3 + c * 15 + cr * 0.3 + cc * 3.75 + cc1h * 6)`,
	"claude-sonnet-4.5": `tier("base", p * 3 + c * 15 + cr * 0.3 + cc * 3.75 + cc1h * 6)`,
	"claude-opus-4-5":   `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-4.5":   `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-4.6":   `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-4.7":   `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	"claude-opus-4.8":   `tier("base", p * 5 + c * 25 + cr * 0.5 + cc * 6.25 + cc1h * 10)`,
	// [LLM Hub END: Claude 5 系列官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: Alibaba Qwen 官方计费表达式] -- LLM Hub
	// https://help.aliyun.com/zh/model-studio/ (华北2（北京）列表价, 汇率 1 USD = 8 RMB)
	// qwen-image-3.5: 1K 0.08元/张 ($0.01), 2K 0.16元/张 ($0.02), 输入 0.05元/张 ($0.00625)
	"qwen-image-3.5": `u("output_image_type") == "qima_output_2k" ? tier("2k", u("image_count") * 0.02 + u("input_image_count") * 0.00625) : tier("1k", u("image_count") * 0.01 + u("input_image_count") * 0.00625)`,
	// qwen-image-3.0: 1K/2K 输出 0.18元/张 ($0.0225), 输入 0.02元/张 ($0.0025)
	"qwen-image-3.0": `tier("standard", u("image_count") * 0.0225 + u("input_image_count") * 0.0025)`,
	// qwen-image-3.0-pro: 1K 0.25元/张 ($0.03125), 2K 0.50元/张 ($0.0625), 输入 0.02元/张 ($0.0025)
	"qwen-image-3.0-pro":              `u("output_image_type") == "qima_output_2k" ? tier("2k", u("image_count") * 0.0625 + u("input_image_count") * 0.0025) : tier("1k", u("image_count") * 0.03125 + u("input_image_count") * 0.0025)`,
	"qwen-image-2.1-pro":              `tier("image", fixed(0.03125)) * image_count`,
	"qwen-image-2.1-turbo":            `tier("image", fixed(0.0125)) * image_count`,
	"qwen-image-2.0-pro":              `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-2.0-pro-2026-03-03":   `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-2.0-pro-2026-04-22":   `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-2.0-pro-2026-06-22":   `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-2.0":                  `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-2.0-2026-03-03":       `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-max":                  `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-max-2025-12-30":       `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-plus":                 `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-plus-2026-01-09":      `tier("standard", u("image_count") * 0.025)`,
	"qwen-image":                      `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-edit-max":             `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-edit-max-2026-01-16":  `tier("standard", u("image_count") * 0.0625)`,
	"qwen-image-edit-plus":            `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-edit-plus-2025-12-15": `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-edit-plus-2025-10-30": `tier("standard", u("image_count") * 0.025)`,
	"qwen-image-edit":                 `tier("standard", u("image_count") * 0.0375)`,
	"z-image-turbo":                   `u("prompt_extend") ? tier("prompt_extend", u("image_count") * 0.025) : tier("standard", u("image_count") * 0.0125)`,
	"wan2.7-image-pro":                `tier("standard", u("image_count") * 0.0625)`,
	"wan2.7-image":                    `tier("standard", u("image_count") * 0.025)`,
	"wan2.6-image":                    `tier("standard", u("image_count") * 0.025)`,
	"wan2.6-t2i":                      `tier("standard", u("image_count") * 0.025)`,
	"wan2.5-t2i-preview":              `tier("standard", u("image_count") * 0.025)`,
	"wan2.5-i2i-preview":              `tier("standard", u("image_count") * 0.025)`,
	"wan3.0-video-prime":              `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.225) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.1125) : tier("480p", u("seconds") * 0.05625)`,
	// HappyWan: 输入视频与输出视频同价，按输出分辨率 480P 0.3元/s ($0.0375), 720P 0.6元/s ($0.075), 1080P 1.2元/s ($0.15)；插件上报的 seconds 为输入+输出时长；未指定分辨率时插件按 1080P
	"happywan":              `u("resolution") == "480P" ? tier("480p", u("seconds") * 0.0375) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.075) : tier("1080p", u("seconds") * 0.15)`,
	"wan3.0-video":          `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.105) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.0525) : tier("480p", u("seconds") * 0.02625)`,
	"wan2.7-t2v":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.7-t2v-2026-04-25": `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.7-t2v-2026-06-12": `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.7-i2v":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.7-i2v-2026-04-25": `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.6-t2v":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	"wan2.6-i2v":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : tier("720p", u("seconds") * 0.075)`,
	// 美国部署: 720P 0.733924元/s ($0.0917405), 1080P 1.100886元/s ($0.13761075)
	"wan2.6-t2v-us":                 `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.13761075) : tier("720p", u("seconds") * 0.0917405)`,
	"wan2.6-i2v-us":                 `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.13761075) : tier("720p", u("seconds") * 0.0917405)`,
	"wan2.6-i2v-flash":              `u("audio") && u("resolution") == "1080P" ? tier("1080p_audio", u("seconds") * 0.0625) : u("audio") ? tier("720p_audio", u("seconds") * 0.0375) : u("resolution") == "1080P" ? tier("1080p_silent", u("seconds") * 0.03125) : tier("720p_silent", u("seconds") * 0.01875)`,
	"wan2.5-t2v-preview":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.075) : tier("480p", u("seconds") * 0.0375)`,
	"wan2.5-i2v-preview":            `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.125) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.075) : tier("480p", u("seconds") * 0.0375)`,
	"qwen-max":                      `tier("standard", p * 0.3 + c * 1.2)`,
	"qwen-flash":                    `len <= 128000 ? tier("standard", p * 0.01875 + c * 0.1875) : len <= 256000 ? tier("mid_context", p * 0.075 + c * 0.75) : tier("long_context", p * 0.15 + c * 1.5)`,
	"qwen-long":                     `tier("standard", p * 0.0625 + c * 0.25)`,
	"qwen3.8-max":                   `tier("standard", p * 1.5 + c * 4.5)`,
	"qwen3.8-flash":                 `tier("standard", p * 0.1 + c * 0.3375)`,
	"qwen3.8-omni-flash":            `tier("standard", p * 0.1 + c * 0.3375 + cr * 0.0125)`,
	"qwen3.8-omni-flash-realtime":   `ao > 0 ? tier("audio_output", p * 0.1875 + ai * 0.75 + ao * 1.5) : tier("text_output", p * 0.1875 + ai * 0.75 + c * 0.5625)`,
	"qwen3.7-max":                   `tier("standard", p * 1.5 + c * 4.5)`,
	"qwen3.7-plus":                  `len <= 256000 ? tier("standard", p * 0.2 + c * 0.8) : tier("long_context", p * 0.6 + c * 2.4)`,
	"qwen3.7-flash":                 `len <= 32000 ? tier("standard", p * 0.025 + c * 0.1) : len <= 256000 ? tier("mid_context", p * 0.075 + c * 0.3) : tier("long_context", p * 0.15 + c * 0.6)`,
	"qwen3.6-plus":                  `len <= 256000 ? tier("standard", p * 0.25 + c * 1.5) : tier("long_context", p * 1 + c * 6)`,
	"qwen3.6-flash":                 `len <= 256000 ? tier("standard", p * 0.15 + c * 0.9) : tier("long_context", p * 0.6 + c * 3.6)`,
	"qwen3.5-plus":                  `len <= 128000 ? tier("standard", p * 0.1 + c * 0.6) : len <= 256000 ? tier("mid_context", p * 0.25 + c * 1.5) : tier("long_context", p * 0.5 + c * 3)`,
	"qwen3.5-flash":                 `len <= 128000 ? tier("standard", p * 0.025 + c * 0.25) : len <= 256000 ? tier("mid_context", p * 0.1 + c * 1) : tier("long_context", p * 0.15 + c * 1.5)`,
	"qwen3.5-omni-plus":             `ao > 0 ? tier("audio_output", p * 0.875 + ai * 6.625 + ao * 26.625) : tier("text_output", p * 0.875 + ai * 6.625 + c * 5)`,
	"qwen3.5-omni-flash":            `ao > 0 ? tier("audio_output", p * 0.275 + ai * 2.25 + ao * 9) : tier("text_output", p * 0.275 + ai * 2.25 + c * 1.6625)`,
	"qwen3.5-omni-plus-realtime":    `ao > 0 ? tier("audio_output", p * 1.25 + ai * 10 + ao * 37.5) : tier("text_output", p * 1.25 + ai * 10 + c * 7.5)`,
	"qwen3.5-omni-flash-realtime":   `ao > 0 ? tier("audio_output", p * 0.4125 + ai * 3.375 + ao * 13.375) : tier("text_output", p * 0.4125 + ai * 3.375 + c * 2.5)`,
	"qwen3-omni-flash":              `ao > 0 ? tier("audio_output", p * 0.225 + img * 0.4125 + ai * 1.975 + ao * 7.825) : img > 0 || ai > 0 ? tier("multimodal_input", p * 0.225 + img * 0.4125 + ai * 1.975 + c * 1.5875) : tier("text_input", p * 0.225 + img * 0.4125 + ai * 1.975 + c * 0.8625)`,
	"qwen3-vl-plus":                 `len <= 32000 ? tier("standard", p * 0.125 + c * 1.25) : len <= 128000 ? tier("mid_context", p * 0.1875 + c * 1.875) : tier("long_context", p * 0.375 + c * 3.75)`,
	"qwen3-vl-flash":                `len <= 32000 ? tier("standard", p * 0.01875 + c * 0.1875) : len <= 128000 ? tier("mid_context", p * 0.0375 + c * 0.375) : tier("long_context", p * 0.075 + c * 0.75)`,
	"qwen3.5-ocr":                   `tier("standard", p * 0.0625 + c * 0.25)`,
	"qwen-vl-ocr":                   `tier("standard", p * 0.0375 + c * 0.0625)`,
	"qwen3-coder-plus":              `len <= 32000 ? tier("standard", p * 0.5 + c * 2) : len <= 128000 ? tier("mid_context", p * 0.75 + c * 3) : len <= 256000 ? tier("high_context", p * 1.25 + c * 5) : tier("long_context", p * 2.5 + c * 10)`,
	"qwen3-coder-flash":             `len <= 32000 ? tier("standard", p * 0.125 + c * 0.5) : len <= 128000 ? tier("mid_context", p * 0.1875 + c * 0.75) : len <= 256000 ? tier("high_context", p * 0.3125 + c * 1.25) : tier("long_context", p * 0.625 + c * 3.125)`,
	"qwen-mt-plus":                  `tier("standard", p * 0.225 + c * 0.675)`,
	"qwen-mt-flash":                 `tier("standard", p * 0.0875 + c * 0.24375)`,
	"qwen-mt-lite":                  `tier("standard", p * 0.075 + c * 0.2)`,
	"qwen-mt-turbo":                 `tier("standard", p * 0.0875 + c * 0.24375)`,
	"qwen-doc-turbo":                `tier("standard", p * 0.075 + c * 0.125)`,
	"qwen-deep-research":            `tier("standard", p * 6.75 + c * 20.375)`,
	"qwen-plus-character":           `tier("standard", p * 0.1 + c * 0.25)`,
	"qwen-flash-character":          `tier("standard", p * 0.03125 + c * 0.1875)`,
	"gui-plus":                      `tier("standard", p * 0.1875 + c * 0.5625)`,
	"qwen3.8-2.4t-a95b":             `tier("standard", p * 1.5 + c * 4.5)`,
	"qwen3.8-27b":                   `tier("standard", p * 0.375 + c * 1.5)`,
	"qwen3.6-35b-a3b":               `tier("standard", p * 0.225 + c * 1.35)`,
	"qwen3.6-27b":                   `tier("standard", p * 0.375 + c * 2.25)`,
	"qwen3.5-397b-a17b":             `len <= 128000 ? tier("standard", p * 0.15 + c * 0.9) : tier("long_context", p * 0.375 + c * 2.25)`,
	"qwen3.5-122b-a10b":             `len <= 128000 ? tier("standard", p * 0.1 + c * 0.8) : tier("long_context", p * 0.25 + c * 2)`,
	"qwen3.5-27b":                   `len <= 128000 ? tier("standard", p * 0.075 + c * 0.6) : tier("long_context", p * 0.225 + c * 1.8)`,
	"qwen3.5-35b-a3b":               `len <= 128000 ? tier("standard", p * 0.05 + c * 0.4) : tier("long_context", p * 0.2 + c * 1.6)`,
	"qwen3.7-text-embedding":        `tier("standard", p * 0.0625)`,
	"qwen3.7-text-embedding-flash":  `tier("standard", p * 0.015625)`,
	"text-embedding-v4":             `tier("standard", p * 0.0625)`,
	"text-embedding-v3":             `tier("standard", p * 0.0625)`,
	"qwen3-vl-embedding":            `tier("standard", p * 0.0875 + img * 0.225)`,
	"qwen2.5-vl-embedding":          `tier("standard", p * 0.0875 + img * 0.225)`,
	"tongyi-embedding-vision-plus":  `tier("standard", p * 0.0625 + img * 0.0625)`,
	"tongyi-embedding-vision-flash": `tier("standard", p * 0.01875 + img * 0.01875)`,
	"qwen3.7-text-rerank":           `tier("standard", p * 0.0625)`,
	"qwen3-vl-rerank":               `tier("standard", p * 0.0625 + img * 0.0625)`,
	"qwen3-rerank":                  `tier("standard", p * 0.0625)`,
	"gte-rerank-v2":                 `tier("standard", p * 0.1)`,
	// Alibaba Bailian models from the Beijing-region price table that had no built-in price (list price, 1 USD = 8 RMB).
	// qwen-plus bills the non-thinking output price; thinking output is 8/24/64 RMB and cannot be told apart from the token counts.
	"multimodal-embedding-v1":              `tier("standard", p * 0.0875 + img * 0.1125)`,
	"text-embedding-v1":                    `tier("standard", p * 0.0875)`,
	"text-embedding-v2":                    `tier("standard", p * 0.0875)`,
	"text-embedding-async-v1":              `tier("standard", p * 0.0875)`,
	"text-embedding-async-v2":              `tier("standard", p * 0.0875)`,
	"qwen-audio-3.1-realtime-flash":        `tier("standard", p * 0.1875 + ai * 0.75 + c * 0.5625 + ao * 1.5)`,
	"qwen3-livetranslate-flash":            `tier("standard", ai * 1.25 + img * 0.5 + c * 1.25 + ao * 5)`,
	"qwen3.5-livetranslate-flash-realtime": `tier("standard", ai * 5 + img * 0.4125 + c * 12.5 + ao * 20)`,
	"qwen3.8-livetranslate-flash-realtime": `tier("standard", ai * 5 + img * 0.4125 + c * 12.5 + ao * 20)`,
	"qwen-plus":                            `len <= 128000 ? tier("standard", p * 0.1 + c * 0.25) : len <= 256000 ? tier("mid_context", p * 0.3 + c * 2.5) : tier("long_context", p * 0.6 + c * 6)`,
	"qwen-plus-latest":                     `len <= 128000 ? tier("standard", p * 0.1 + c * 0.25) : len <= 256000 ? tier("mid_context", p * 0.3 + c * 2.5) : tier("long_context", p * 0.6 + c * 6)`,
	"qwen3.7-max-preview":                  `tier("standard", p * 1.5 + c * 4.5)`,
	"tongyi-intent-detect-v3":              `tier("standard", p * 0.05 + c * 0.125)`,
	"tongyi-xiaomi-analysis-flash":         `tier("standard", p * 0.025 + c * 0.05)`,
	"tongyi-xiaomi-analysis-pro":           `tier("standard", p * 0.125 + c * 0.3375)`,
	"wan2.2-t2i-flash":                     `tier("standard", u("image_count") * 0.0175)`,
	"wan2.2-t2i-plus":                      `tier("standard", u("image_count") * 0.025)`,
	"wanx2.0-t2i-turbo":                    `tier("standard", u("image_count") * 0.005)`,
	"wanx2.1-imageedit":                    `tier("standard", u("image_count") * 0.0175)`,
	"wanx2.1-t2i-plus":                     `tier("standard", u("image_count") * 0.025)`,
	"wanx2.1-t2i-turbo":                    `tier("standard", u("image_count") * 0.0175)`,
	"wan2.2-i2v-flash":                     `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.06) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.025) : tier("480p", u("seconds") * 0.0125)`,
	"wan2.2-kf2v-flash":                    `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.06) : u("resolution") == "720P" ? tier("720p", u("seconds") * 0.025) : tier("480p", u("seconds") * 0.0125)`,
	"wan2.2-i2v-plus":                      `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.0875) : tier("480p", u("seconds") * 0.0175)`,
	"wan2.2-t2v-plus":                      `u("resolution") == "1080P" ? tier("1080p", u("seconds") * 0.0875) : tier("480p", u("seconds") * 0.0175)`,
	"wan2.2-s2v":                           `u("resolution") == "720P" ? tier("720p", u("seconds") * 0.1125) : tier("480p", u("seconds") * 0.0625)`,
	"wanx2.1-i2v-plus":                     `tier("720p", u("seconds") * 0.0875)`,
	"wanx2.1-t2v-plus":                     `tier("720p", u("seconds") * 0.0875)`,
	"wanx2.1-i2v-turbo":                    `tier("standard", u("seconds") * 0.03)`,
	"wanx2.1-t2v-turbo":                    `tier("standard", u("seconds") * 0.03)`,
	"qwen-audio-3.1-tts-flash":             `tier("standard", p * 0.1875 + ao * 1.5)`,
	"qwen-tts-flash":                       `tier("standard", p * 0.2 + ao * 1.25)`,
	"qwen-audio-3.1-asr-flash-message":     `tier("standard", p * 0.75 + c * 0.5625)`,
	"qwen-audio-3.1-asr-flash-streaming":   `tier("standard", p * 0.75 + c * 0.5625)`,
	"qwen-audio-3.1-asr-flash-filetrans":   `tier("standard", p * 0.1 + c * 0.3375)`,
	"qwen-audio-3.1-asr-flash":             `tier("standard", p * 0.1 + c * 0.3375)`,
	"qwen-audio-3.1-realtime-plus":         `tier("standard", p * 0.625 + ai * 5 + c * 5 + ao * 18.75)`,
	"qwen-audio-3.0-realtime-plus":         `tier("standard", p * 0.625 + ai * 5 + c * 5 + ao * 18.75)`,
	"qwen-audio-3.0-realtime-flash":        `tier("standard", p * 0.1875 + ai * 0.75 + c * 0.5625 + ao * 1.5)`,
	// [LLM Hub END: Alibaba Qwen 官方计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: xAI Grok 官方阶梯计费表达式] -- LLM Hub
	// https://docs.x.ai/developers/pricing
	"grok-4.7":                     `len < 200000 ? tier("standard", p * 2 + c * 6 + cr * 0.5) : tier("long_context", p * 4 + c * 12 + cr * 1)`,
	"grok-4.6":                     `len < 200000 ? tier("standard", p * 2 + c * 6 + cr * 0.5) : tier("long_context", p * 4 + c * 12 + cr * 1)`,
	"grok-4.5":                     `len < 200000 ? tier("standard", p * 2 + c * 6 + cr * 0.3) : tier("long_context", p * 4 + c * 12 + cr * 0.6)`,
	"grok-4.3":                     `len < 200000 ? tier("standard", p * 1.25 + c * 2.5 + cr * 0.2) : tier("long_context", p * 2.5 + c * 5 + cr * 0.4)`,
	"grok-4.20-0309-reasoning":     `len < 200000 ? tier("standard", p * 1.25 + c * 2.5 + cr * 0.2) : tier("long_context", p * 2.5 + c * 5 + cr * 0.4)`,
	"grok-4.20-0309-non-reasoning": `len < 200000 ? tier("standard", p * 1.25 + c * 2.5 + cr * 0.2) : tier("long_context", p * 2.5 + c * 5 + cr * 0.4)`,
	"grok-4.20-multi-agent-0309":   `len < 200000 ? tier("standard", p * 1.25 + c * 2.5 + cr * 0.2) : tier("long_context", p * 2.5 + c * 5 + cr * 0.4)`,
	"grok-build-0.1":               `len < 200000 ? tier("standard", p * 1 + c * 2 + cr * 0.2) : tier("long_context", p * 2 + c * 4 + cr * 0.4)`,
	"grok-4-fast-reasoning":        `tier("base", p * 0.2 + c * 0.5 + cr * 0.05)`,
	"grok-4-fast-non-reasoning":    `tier("base", p * 0.2 + c * 0.5 + cr * 0.05)`,
	"grok-code-fast-1":             `tier("base", p * 0.2 + c * 1.5 + cr * 0.05)`,
	"grok-imagine-image-2.0":       `tier("image", fixed(0.04)) * image_count`,
	"grok-imagine-image":           `tier("image", fixed(0.02)) * image_count`,
	"grok-imagine-image-quality":   `tier("image", fixed(0.05)) * image_count`,
	"grok-imagine-video":           `tier("standard", u("seconds") * 0.05)`,
	"grok-imagine-video-1.5":       `tier("standard", u("seconds") * 0.08)`,
	"grok-imagine-video-1.5-lite":  `tier("standard", u("seconds") * 0.02)`,
	// [LLM Hub END: xAI Grok 官方阶梯计费表达式] -- LLM Hub

	// [LLM Hub BEGIN: Moonshot Kimi 官方定价表达式] -- LLM Hub
	// https://platform.kimi.com/docs/ (人民币价, 汇率 1 USD = 8 RMB)
	"kimi-k3": `tier("base", p * 2.5 + c * 12.5 + cr * 0.25 + cc * 2.5 + cc1h * 5)`,
	// https://platform.kimi.com/docs/pricing/chat (RMB, 1 USD = 8 RMB): K3.1 Pro
	// 13/68, cache hit 1.3, cache write 13 (5m) / 26 (1h); the highspeed variants
	// double the input and output price and keep the cache-hit price of the
	// standard variant (K2.7 Code highspeed doubles it).
	"kimi-k3.1-pro":            `tier("base", p * 1.625 + c * 8.5 + cr * 0.1625 + cc * 1.625 + cc1h * 3.25)`,
	"kimi-k3.1-pro-highspeed":  `tier("base", p * 3.25 + c * 17 + cr * 0.1625 + cc * 3.25 + cc1h * 6.5)`,
	"kimi-k2.7-code":           `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1625)`,
	"kimi-k2.7-code-highspeed": `tier("base", p * 1.625 + c * 6.75 + cr * 0.325)`,
	"kimi-k2.6":                `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	"kimi-k2.5":                `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	"kimi-k2-thinking":         `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	"kimi-k2-thinking-turbo":   `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	"kimi-k2-turbo-preview":    `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	"kimi-k2-0905-preview":     `tier("base", p * 0.8125 + c * 3.375 + cr * 0.1375)`,
	// [LLM Hub END: Moonshot Kimi 官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: Volcengine Doubao 官方定价表达式] -- LLM Hub
	// https://ark.volcengine.com/ (汇率 1 USD = 8 RMB)
	"doubao-seed-evolving":       `tier("base", p * 0.75 + c * 3.75 + cr * 0.15)`,
	"doubao-seed-2.1-pro":        `tier("base", p * 0.75 + c * 3.75 + cr * 0.15)`,
	"doubao-seed-2.1-lite":       `tier("base", p * 0.1 + ai * 1.5 + c * 0.3375 + cr * 0.02)`,
	"doubao-seed-2.1-turbo":      `tier("base", p * 0.375 + c * 1.875 + cr * 0.075)`,
	"doubao-seed-2.0-pro":        `len <= 32000 ? tier("standard", p * 0.4 + c * 2 + cr * 0.08) : len <= 128000 ? tier("mid_context", p * 0.6 + c * 3 + cr * 0.12) : tier("long_context", p * 1.2 + c * 6 + cr * 0.24)`,
	"doubao-seed-2.0-lite":       `len <= 32000 ? tier("standard", p * 0.075 + ai * 1.125 + c * 0.45 + cr * 0.015) : len <= 128000 ? tier("mid_context", p * 0.1125 + ai * 1.6875 + c * 0.675 + cr * 0.0225) : tier("long_context", p * 0.225 + ai * 3.375 + c * 1.35 + cr * 0.045)`,
	"doubao-seed-2.0-mini":       `len <= 32000 ? tier("standard", p * 0.025 + ai * 0.375 + c * 0.25 + cr * 0.005) : len <= 128000 ? tier("mid_context", p * 0.05 + ai * 0.75 + c * 0.5 + cr * 0.01) : tier("long_context", p * 0.1 + ai * 1.5 + c * 1 + cr * 0.02)`,
	"doubao-seed-2.0-code":       `len <= 32000 ? tier("standard", p * 0.4 + c * 2 + cr * 0.08) : len <= 128000 ? tier("mid_context", p * 0.6 + c * 3 + cr * 0.12) : tier("long_context", p * 1.2 + c * 6 + cr * 0.24)`,
	"doubao-seed-character":      `len <= 32000 ? tier("standard", p * 0.1 + c * 0.25 + cr * 0.02) : tier("long_context", p * 0.15 + c * 0.75 + cr * 0.02)`,
	"doubao-seed-translation":    `tier("base", p * 0.15 + c * 0.45)`,
	"doubao-embedding-vision":    `tier("base", p * 0.0875 + img * 0.225)`,
	"doubao-seed3d-2.0":          `tier("request", fixed(0.3))`,
	"doubao-seedance-2-5-260628": `u("resolution") == "4k" && u("video_input") == "video" ? tier("4k_video", u("tokens") * 2.375 / 1000000) : u("resolution") == "4k" ? tier("4k", u("tokens") * 3.875 / 1000000) : u("resolution") == "1080p" && u("video_input") == "video" ? tier("1080p_video", u("tokens") * 5.75 / 1000000) : u("resolution") == "1080p" ? tier("1080p", u("tokens") * 9.625 / 1000000) : u("video_input") == "video" ? tier("standard_video", u("tokens") * 5.25 / 1000000) : tier("standard", u("tokens") * 8.75 / 1000000)`,
	// Seedance 2.5 flash (480p/720p only): 46 RMB ($5.75) without video input, 28 RMB ($3.5) with video input per million tokens.
	"doubao-seedance-2-5-flash-261115": `u("video_input") == "video" ? tier("video", u("tokens") * 3.5 / 1000000) : tier("standard", u("tokens") * 5.75 / 1000000)`,
	// Seedance 2.6 (720p/1080p/4K): 70 / 77 / 31 RMB without video input, 42 / 46 / 19 RMB with video input per million tokens.
	"doubao-seedance-2-6-261215": `u("resolution") == "4k" && u("video_input") == "video" ? tier("4k_video", u("tokens") * 2.375 / 1000000) : u("resolution") == "4k" ? tier("4k", u("tokens") * 3.875 / 1000000) : u("resolution") == "1080p" && u("video_input") == "video" ? tier("1080p_video", u("tokens") * 5.75 / 1000000) : u("resolution") == "1080p" ? tier("1080p", u("tokens") * 9.625 / 1000000) : u("video_input") == "video" ? tier("720p_video", u("tokens") * 5.25 / 1000000) : tier("720p", u("tokens") * 8.75 / 1000000)`,
	// Seedance 2.6 flash (480p/720p/1080p): 31 / 28 / 25 RMB without video input, 19 / 17 / 15 RMB with video input per million tokens.
	// These are the list prices; the 20% launch discount that ends in January 2027 is not applied.
	"doubao-seedance-2-6-flash-261215": `u("resolution") == "480p" && u("video_input") == "video" ? tier("480p_video", u("tokens") * 2.375 / 1000000) : u("resolution") == "480p" ? tier("480p", u("tokens") * 3.875 / 1000000) : u("resolution") == "1080p" && u("video_input") == "video" ? tier("1080p_video", u("tokens") * 1.875 / 1000000) : u("resolution") == "1080p" ? tier("1080p", u("tokens") * 3.125 / 1000000) : u("video_input") == "video" ? tier("720p_video", u("tokens") * 2.125 / 1000000) : tier("720p", u("tokens") * 3.5 / 1000000)`,
	"doubao-seedance-2-0-260128":       `u("resolution") == "4k" && u("video_input") == "video" ? tier("4k_video", u("tokens") * 2 / 1000000) : u("resolution") == "4k" ? tier("4k", u("tokens") * 3.25 / 1000000) : u("resolution") == "1080p" && u("video_input") == "video" ? tier("1080p_video", u("tokens") * 3.875 / 1000000) : u("resolution") == "1080p" ? tier("1080p", u("tokens") * 6.375 / 1000000) : u("video_input") == "video" ? tier("standard_video", u("tokens") * 3.5 / 1000000) : tier("standard", u("tokens") * 5.75 / 1000000)`,
	"doubao-seedance-2-0-fast-260128":  `u("video_input") == "video" ? tier("video", u("tokens") * 2.75 / 1000000) : tier("standard", u("tokens") * 4.625 / 1000000)`,
	"doubao-seedance-2-0-mini-260615":  `u("video_input") == "video" ? tier("video", u("tokens") * 1.75 / 1000000) : tier("standard", u("tokens") * 2.875 / 1000000)`,
	"doubao-seedance-1-0-pro-250528":   `tier("standard", u("tokens") * 1.875 / 1000000)`,
	// Seedream 5.0 pro: official input images are free for the first one and 0.02 RMB ($0.0025) from the second; every input image is charged here on purpose
	// so the price shows as a price table in the model square (a free quota needs max(), and a bare boolean condition has to be written "== true", which the table cannot display otherwise).
	"doubao-seedream-5-0-pro-260628": `u("layer_decomposition") == true ? tier("layers", u("images_up_to_1_5k") * 0.01875 + u("images_above_1_5k") * 0.0375 + u("input_images") * 0.0025) : tier("standard", u("images_up_to_1_5k") * 0.0375 + u("images_above_1_5k") * 0.075 + u("input_images") * 0.0025)`,
	"doubao-seedream-5.0-pro":        `u("layer_decomposition") == true ? tier("layers", u("images_up_to_1_5k") * 0.01875 + u("images_above_1_5k") * 0.0375 + u("input_images") * 0.0025) : tier("standard", u("images_up_to_1_5k") * 0.0375 + u("images_above_1_5k") * 0.075 + u("input_images") * 0.0025)`,
	"doubao-seedream-5-0-pro":        `u("layer_decomposition") == true ? tier("layers", u("images_up_to_1_5k") * 0.01875 + u("images_above_1_5k") * 0.0375 + u("input_images") * 0.0025) : tier("standard", u("images_up_to_1_5k") * 0.0375 + u("images_above_1_5k") * 0.075 + u("input_images") * 0.0025)`,
	// Seedream 5.5: 0.05 RMB ($0.00625) per input image with no free image; each output image is 0.13 RMB ($0.01625) up to 2.61M pixels, 0.23 RMB ($0.02875) up to 4.63M and 0.52 RMB ($0.065) up to 8.30M.
	// images_above_2k is a subset of images_above_1_5k, so its term adds only the 0.29 RMB ($0.03625) difference.
	// Layer decomposition has no price of its own: every layer is charged at the tier of its own size.
	"doubao-seedream-5-5-261028":       `tier("standard", u("images_up_to_1_5k") * 0.01625 + u("images_above_1_5k") * 0.02875 + u("images_above_2k") * 0.03625 + u("input_images") * 0.00625)`,
	"doubao-seedream-5-0-flash-260915": `tier("standard", u("images_up_to_1_5k") * 0.015 + u("images_above_1_5k") * 0.015)`,
	"doubao-seedream-5.0-flash":        `tier("standard", u("images_up_to_1_5k") * 0.015 + u("images_above_1_5k") * 0.015)`,
	"doubao-seedream-5-0-flash":        `tier("standard", u("images_up_to_1_5k") * 0.015 + u("images_above_1_5k") * 0.015)`,
	"doubao-seedream-5-0-lite-260128":  `tier("standard", u("images_above_1_5k") * 0.0275)`,
	"doubao-seedream-5-0-260128":       `tier("standard", u("images_above_1_5k") * 0.0275)`,
	"doubao-seedream-5.0-lite":         `tier("standard", u("images_above_1_5k") * 0.0275)`,
	"doubao-seedream-5-0-lite":         `tier("standard", u("images_above_1_5k") * 0.0275)`,
	"doubao-seedream-4-5-251128":       `tier("standard", u("images_above_1_5k") * 0.03125)`,
	"doubao-seedream-4.5":              `tier("standard", u("images_above_1_5k") * 0.03125)`,
	"doubao-seedream-4-5":              `tier("standard", u("images_above_1_5k") * 0.03125)`,
	"doubao-seedream-4-0-250828":       `tier("standard", u("images_up_to_1_5k") * 0.025 + u("images_above_1_5k") * 0.025)`,
	"doubao-seedream-4.0":              `tier("standard", u("images_up_to_1_5k") * 0.025 + u("images_above_1_5k") * 0.025)`,
	"doubao-seedream-4-0":              `tier("standard", u("images_up_to_1_5k") * 0.025 + u("images_above_1_5k") * 0.025)`,
	// [LLM Hub END: Volcengine Doubao 官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: Zhipu GLM 官方定价表达式] -- LLM Hub
	// https://bigmodel.cn/ (汇率 1 USD = 8 RMB)
	"glm-5.3":                  `tier("base", p * 1 + c * 3.5 + cr * 0.25)`,
	"glm-5.3-flash":            `tier("base", p * 0.1 + c * 0.35 + cr * 0.02875)`,
	"glm-5.3-flashx":           `tier("base", p * 0.25 + c * 0.875 + cr * 0.07125)`,
	"glm-5.3-flashx-legal":     `tier("base", p * 0.25 + c * 0.875 + cr * 0.07125)`,
	"glm-5.4":                  `tier("base", p * 1 + c * 3.5 + cr * 0.25)`,
	"glm-5.2":                  `tier("base", p * 1 + c * 3.5 + cr * 0.25)`,
	"glm-5.1":                  `len < 32000 ? tier("standard", p * 0.75 + c * 3 + cr * 0.1625) : tier("long_context", p * 1 + c * 3.5 + cr * 0.25)`,
	"glm-5-turbo":              `len < 32000 ? tier("standard", p * 0.625 + c * 2.75 + cr * 0.15) : tier("long_context", p * 0.875 + c * 3.25 + cr * 0.225)`,
	"glm-5":                    `len < 32000 ? tier("standard", p * 0.5 + c * 2.25 + cr * 0.125) : tier("long_context", p * 0.75 + c * 2.75 + cr * 0.1875)`,
	"glm-4.7":                  `len < 32000 && c < 200 ? tier("short_output", p * 0.25 + c * 1 + cr * 0.05) : len < 32000 ? tier("standard", p * 0.375 + c * 1.75 + cr * 0.075) : tier("long_context", p * 0.5 + c * 2 + cr * 0.1)`,
	"glm-4.7-flashx":           `tier("base", p * 0.0625 + c * 0.375 + cr * 0.0125)`,
	"glm-4.7-flash":            `tier("base", fixed(0))`,
	"glm-4.5-air":              `len < 32000 && c < 200 ? tier("short_output", p * 0.1 + c * 0.25 + cr * 0.02) : len < 32000 ? tier("standard", p * 0.1 + c * 0.75 + cr * 0.02) : tier("long_context", p * 0.15 + c * 1 + cr * 0.03)`,
	"glm-5v-turbo":             `len < 32000 ? tier("standard", p * 0.625 + c * 2.75 + cr * 0.15) : tier("long_context", p * 0.875 + c * 3.25 + cr * 0.225)`,
	"glm-4.6v":                 `len < 32000 ? tier("standard", p * 0.125 + c * 0.375 + cr * 0.025) : tier("long_context", p * 0.25 + c * 0.75 + cr * 0.05)`,
	"glm-4.6v-flashx":          `len < 32000 ? tier("standard", p * 0.01875 + c * 0.1875 + cr * 0.00375) : tier("long_context", p * 0.0375 + c * 0.375 + cr * 0.00375)`,
	"glm-4.6v-flash":           `tier("base", fixed(0))`,
	"glm-4.5v":                 `len < 32000 ? tier("standard", p * 0.25 + c * 0.75 + cr * 0.05) : tier("long_context", p * 0.5 + c * 1.5 + cr * 0.1)`,
	"glm-4v-plus-0111":         `tier("base", p * 0.5 + c * 0.5 + cr * 0.25)`,
	"glm-4v-flash":             `tier("base", fixed(0))`,
	"glm-4.1v-thinking-flashx": `tier("base", p * 0.25 + c * 0.25)`,
	"glm-4.1v-thinking-flash":  `tier("base", fixed(0))`,
	"codegeex-4":               `tier("base", p * 0.0125 + c * 0.0125)`,
	"glm-ocr":                  `tier("base", p * 0.025 + c * 0.025)`,
	"glm-image":                `tier("request", fixed(0.0125))`,
	"cogview-4":                `tier("request", fixed(0.0075))`,
	"cogview-3-flash":          `tier("request", fixed(0))`,
	"cogvideox-3":              `tier("request", fixed(0.125))`,
	"cogvideox-2":              `tier("request", fixed(0.0625))`,
	"cogvideox-flash":          `tier("request", fixed(0))`,
	"embedding-3":              `tier("base", p * 0.0625)`,
	"embedding-2":              `tier("base", p * 0.0625)`,
	// [LLM Hub END: Zhipu GLM 官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: DeepSeek 按人民币官方价计费] -- LLM Hub
	// 原上游代码:
	// // https://api-docs.deepseek.com/quick_start/pricing (2026-10-17). Off-peak
	// // is half the peak price. deepseek-v4-flash and deepseek-v4-flash-vision-exp
	// "deepseek-v4-pro": deepSeekPeak + ` ? tier("peak", p * 1.32 + cr * 0.044 + c * 3.96) : tier("off_peak", p * 0.66 + cr * 0.022 + c * 1.98)`,
	// // The Search and Fetch API routing names: $0.75 per 1,000 successful
	// constant.DeepSeekSearchModel: `tier("request", fixed(0.00075))`,
	// constant.DeepSeekFetchModel:  `tier("request", fixed(0.00075))`,
	// 本地改为人民币价并新增火山方舟 deepseek-v4-1-flash / deepseek-v4.1-flash。
	// https://api-docs.deepseek.com/zh-cn/quick_start/pricing (RMB, 1 USD = 8
	// RMB; flash peak 2/0.04/8 and pro peak 9/0.30/27 RMB per million input
	// miss/cache hit/output tokens). Off-peak is half the peak price. deepseek-v4-flash and deepseek-v4-flash-vision-exp
	// run on V4.1 Flash and bill at the Flash price. Images bill as input
	// tokens, and there is no cache-write price.
	"deepseek-flash":               deepSeekFlashExpr,
	"deepseek-v4-flash":            deepSeekFlashExpr,
	"deepseek-v4-flash-vision-exp": deepSeekFlashExpr,
	"deepseek-v4-pro":              deepSeekPeak + ` ? tier("peak", p * 1.125 + cr * 0.0375 + c * 3.375) : tier("off_peak", p * 0.5625 + cr * 0.01875 + c * 1.6875)`,
	// Volcano Ark serves the same V4.1 Flash as deepseek-v4-1-flash at the same
	// peak and off-peak prices (volcengine-pricing.md, online inference);
	// deepseek-v4.1-flash is the dotted spelling of the same model.
	"deepseek-v4-1-flash": deepSeekFlashExpr,
	"deepseek-v4.1-flash": deepSeekFlashExpr,
	// The Search and Fetch API routing names: 5 RMB ($0.625) per 1,000
	// successful requests each, the same pricing page. The calls carry no tokens.
	constant.DeepSeekSearchModel: `tier("request", fixed(0.000625))`,
	constant.DeepSeekFetchModel:  `tier("request", fixed(0.000625))`,
	// [LLM Hub END: DeepSeek 按人民币官方价计费] -- LLM Hub

	// [LLM Hub BEGIN: MiniMax 官方定价表达式] -- LLM Hub
	// https://platform.minimaxi.com/docs/pricing/overview (汇率 1 USD = 8 RMB)
	// MiniMax-M3.1-Flash: 输入 1.00元/M ($0.125), 输出 4.00元/M ($0.50), 缓存读取 0.10元/M ($0.0125)
	"MiniMax-M3.1-Flash": `tier("base", p * 0.125 + c * 0.5 + cr * 0.0125)`,
	"minimax-m3.1-flash": `tier("base", p * 0.125 + c * 0.5 + cr * 0.0125)`,

	// MiniMax-M3 (标准五折): <=512k 输入 2.10元/M ($0.2625), 输出 8.40元/M ($1.05), 缓存读取 0.42元/M ($0.0525)
	// >512k 输入 4.20元/M ($0.525), 输出 16.80元/M ($2.10), 缓存读取 0.84元/M ($0.105)
	"MiniMax-M3": `len <= 512000 ? tier("standard", p * 0.2625 + c * 1.05 + cr * 0.0525) : tier("long_context", p * 0.525 + c * 2.1 + cr * 0.105)`,
	"minimax-m3": `len <= 512000 ? tier("standard", p * 0.2625 + c * 1.05 + cr * 0.0525) : tier("long_context", p * 0.525 + c * 2.1 + cr * 0.105)`,

	// MiniMax-H3-Context-IR: 输入 5.80元/M ($0.725), 输出 23.00元/M ($2.875)
	"MiniMax-H3-Context-IR": `tier("base", p * 0.725 + c * 2.875)`,
	"minimax-h3-context-ir": `tier("base", p * 0.725 + c * 2.875)`,

	// 图像模型 (image-01 / image-01-live): 0.025元/张 ($0.003125/张)
	"image-01":      `tier("image", fixed(0.003125)) * image_count`,
	"image-01-live": `tier("image", fixed(0.003125)) * image_count`,

	// 语音合成模型 (按字符/Tokens计费)
	// speech-2.8-hd / speech-2.6-hd / speech-02-hd: 3.50元/万字符 = 350元/M字符 ($43.75/M)
	"speech-2.8-hd":         `tier("base", p * 43.75)`,
	"speech-2.6-hd":         `tier("base", p * 43.75)`,
	"speech-02-hd":          `tier("base", p * 43.75)`,
	"speech-01-hd":          `tier("base", p * 43.75)`,
	"speech-2.5-hd-preview": `tier("base", p * 43.75)`,
	// speech-2.8-turbo / speech-2.6-turbo / speech-02-turbo: 2.00元/万字符 = 200元/M字符 ($25.00/M)
	"speech-2.8-turbo":         `tier("base", p * 25)`,
	"speech-2.6-turbo":         `tier("base", p * 25)`,
	"speech-02-turbo":          `tier("base", p * 25)`,
	"speech-01-turbo":          `tier("base", p * 25)`,
	"speech-2.5-turbo-preview": `tier("base", p * 25)`,

	// 视频生成模型 (Hailuo 任务插件)
	// MiniMax-H3: 2K 输出 0.80元/s ($0.10), 输入视频 0.80元/s ($0.10); 768P 输出 0.50元/s ($0.0625), 输入视频 0.50元/s ($0.0625); 输入图片 0.20元/张 ($0.025)；官方前5张免费，这里不计免费额度（有意为之，使价格能在模型广场显示为价格表，输入图片多收至多 5×$0.025）
	"MiniMax-H3": `u("resolution") == "2K" ? tier("2k", u("seconds") * 0.1 + u("input_video_seconds") * 0.1 + u("input_images") * 0.025) : tier("768p", u("seconds") * 0.0625 + u("input_video_seconds") * 0.0625 + u("input_images") * 0.025)`,
	// MiniMax-H3-Max: 768P 输出 0.50元/s ($0.0625), 输入视频 0.97元/s ($0.12125); 480P 输出 0.33元/s ($0.04125), 输入视频 0.37元/s ($0.04625); 输入图片 0.50元/张 ($0.0625)；官方前2张免费，这里不计免费额度（与 MiniMax-H3 一致）；未指定分辨率时插件按 768P 计
	"MiniMax-H3-Max": `u("resolution") == "480P" ? tier("480p", u("seconds") * 0.04125 + u("input_video_seconds") * 0.04625 + u("input_images") * 0.0625) : tier("768p", u("seconds") * 0.0625 + u("input_video_seconds") * 0.12125 + u("input_images") * 0.0625)`,
	// Hailuo 2.3 / 2.3-Fast / 02 与官方价格表一致，按每条 6 秒或 10 秒视频计价（插件上报 video_duration）。
	// 1080P 只能生成 6 秒，放在最后一档按分辨率计价，价格页显示为「1080P」一行。
	// u("seconds") * 0 让价格页把每档识别为价格表，不额外收费。
	// MiniMax-Hailuo-2.3: 768P 6s 2.00元 ($0.25), 10s 4.00元 ($0.5); 1080P 6s 3.50元 ($0.4375)
	"MiniMax-Hailuo-2.3": `u("resolution") == "768P" && u("video_duration") == "6" ? tier("768p_6s", 0.25 + u("seconds") * 0) : u("resolution") == "768P" && u("video_duration") == "10" ? tier("768p_10s", 0.5 + u("seconds") * 0) : tier("1080p", 0.4375 + u("seconds") * 0)`,
	// MiniMax-Hailuo-2.3-Fast: 768P 6s 1.35元 ($0.16875), 10s 2.25元 ($0.28125); 1080P 6s 2.31元 ($0.28875)
	"MiniMax-Hailuo-2.3-Fast": `u("resolution") == "768P" && u("video_duration") == "6" ? tier("768p_6s", 0.16875 + u("seconds") * 0) : u("resolution") == "768P" && u("video_duration") == "10" ? tier("768p_10s", 0.28125 + u("seconds") * 0) : tier("1080p", 0.28875 + u("seconds") * 0)`,
	// MiniMax-Hailuo-02: 512P 6s 0.60元 ($0.075), 10s 1.00元 ($0.125); 768P 6s 2.00元 ($0.25), 10s 4.00元 ($0.5); 1080P 6s 3.50元 ($0.4375)
	"MiniMax-Hailuo-02": `u("resolution") == "512P" && u("video_duration") == "6" ? tier("512p_6s", 0.075 + u("seconds") * 0) : u("resolution") == "512P" && u("video_duration") == "10" ? tier("512p_10s", 0.125 + u("seconds") * 0) : u("resolution") == "768P" && u("video_duration") == "6" ? tier("768p_6s", 0.25 + u("seconds") * 0) : u("resolution") == "768P" && u("video_duration") == "10" ? tier("768p_10s", 0.5 + u("seconds") * 0) : tier("1080p", 0.4375 + u("seconds") * 0)`,
	// 01 系列 720P 6s: T2V-01 / T2V-01-Director / I2V-01 / I2V-01-live / I2V-01-Director 3.00元 ($0.0625/s); S2V-01 4.50元 ($0.09375/s)
	"T2V-01":          `tier("base", u("seconds") * 0.0625)`,
	"T2V-01-Director": `tier("base", u("seconds") * 0.0625)`,
	"I2V-01":          `tier("base", u("seconds") * 0.0625)`,
	"I2V-01-live":     `tier("base", u("seconds") * 0.0625)`,
	"I2V-01-Director": `tier("base", u("seconds") * 0.0625)`,
	"S2V-01":          `tier("base", u("seconds") * 0.09375)`,

	// MCP 视觉工具接口 (API-vlm): 0.025元/次 ($0.003125/次)
	"API-vlm": `tier("request", fixed(0.003125))`,
	"api-vlm": `tier("request", fixed(0.003125))`,
	// [LLM Hub END: MiniMax 官方定价表达式] -- LLM Hub

	// [LLM Hub BEGIN: Kling 与 Vidu 官方定价表达式] -- LLM Hub
	// https://klingai.com/document-api/pricing/base/video: 1 积分 = 1元 ($0.125)。
	// 插件提交时按官方用量表预估积分，完成时按可灵上报的 final_unit_deduction 结算。
	"kling-v2-5-turbo": `tier("base", u("units") * 0.125)`,
	"kling-v2-6":       `tier("base", u("units") * 0.125)`,
	"kling-v3":         `tier("base", u("units") * 0.125)`,
	"kling-4.0":        `tier("base", u("units") * 0.125)`,
	// https://platform.vidu.cn/docs/pricing: 1 积分 = 0.03125元 ($0.00390625)。
	// 完成时按 Vidu 上报的 credits 结算（含错峰半价、音频加价）；提交时还没有
	// credits，按官方积分表和请求的时长、分辨率预估。viduq3-ad、viduq3-drama、
	// vidu1.5 没有公开积分表，分别按 viduq3-mix、vidu2.0 预估。
	"viduq4-preview":  viduCredits + `u("resolution") == "540p" ? tier("540p", u("duration") * 0.03515625) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.07421875) : u("resolution") == "1080p" ? tier("1080p", u("duration") * 0.09375) : u("resolution") == "2K" ? tier("2k", u("duration") * 0.1484375) : tier("4k", u("duration") * 0.3046875)`,
	"viduq3-pro":      viduCredits + `u("resolution") == "540p" ? tier("540p", u("duration") * 0.03515625) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.078125) : tier("1080p", u("duration") * 0.09375)`,
	"viduq3-turbo":    viduCredits + `u("resolution") == "540p" ? tier("540p", u("duration") * 0.02734375) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.046875) : tier("1080p", u("duration") * 0.05078125)`,
	"viduq3-pro-fast": viduCredits + `u("resolution") == "720p" ? tier("720p", u("duration") * 0.046875) : tier("1080p", u("duration") * 0.05859375)`,
	"viduq3":          viduCredits + `u("resolution") == "540p" ? tier("540p", u("duration") * 0.02734375) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.046875) : tier("1080p", u("duration") * 0.05859375)`,
	"viduq3-mix":      viduCredits + `u("resolution") == "720p" ? tier("720p", u("duration") * 0.09375) : tier("1080p", u("duration") * 0.11328125)`,
	"viduq3-ad":       viduCredits + `u("resolution") == "720p" ? tier("720p", u("duration") * 0.09375) : tier("1080p", u("duration") * 0.11328125)`,
	"viduq3-drama":    viduCredits + `u("resolution") == "720p" ? tier("720p", u("duration") * 0.09375) : tier("1080p", u("duration") * 0.11328125)`,
	// Q2 首秒价不同: turbo 540P 6+2/s、720P 第2秒起 10/s、1080P 35+10/s；pro 540P 第2秒起 5/s、720P 15+10/s、1080P 55+15/s；
	// pro-fast 720P 8+2/s、1080P 16+4/s；viduq2 文生 540P 10+2/s、720P 15+5/s、1080P 20+10/s（换算为常数 + 每秒价）。
	"viduq2-turbo":    viduCredits + `u("resolution") == "1080p" ? tier("1080p", 0.09765625 + u("duration") * 0.0390625) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.0390625) : tier("540p", 0.015625 + u("duration") * 0.0078125)`,
	"viduq2-pro":      viduCredits + `u("resolution") == "1080p" ? tier("1080p", 0.15625 + u("duration") * 0.05859375) : u("resolution") == "720p" ? tier("720p", 0.01953125 + u("duration") * 0.0390625) : tier("540p", u("duration") * 0.01953125)`,
	"viduq2-pro-fast": viduCredits + `u("resolution") == "1080p" ? tier("1080p", 0.046875 + u("duration") * 0.015625) : tier("720p", 0.0234375 + u("duration") * 0.0078125)`,
	"viduq2":          viduCredits + `u("resolution") == "1080p" ? tier("1080p", 0.0390625 + u("duration") * 0.0390625) : u("resolution") == "720p" ? tier("720p", 0.0390625 + u("duration") * 0.01953125) : tier("540p", 0.03125 + u("duration") * 0.0078125)`,
	// Q1 1080p 5s 80 积分 (16/s)；vidu2.0 4s 360p 20、720p 40、1080p 100 积分
	"viduq1":         viduCredits + `tier("1080p", u("duration") * 0.0625)`,
	"viduq1-classic": viduCredits + `tier("1080p", u("duration") * 0.0625)`,
	"vidu2.0":        viduCredits + `u("resolution") == "360p" ? tier("360p", u("duration") * 0.01953125) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.0390625) : tier("1080p", u("duration") * 0.09765625)`,
	"vidu1.5":        viduCredits + `u("resolution") == "360p" ? tier("360p", u("duration") * 0.01953125) : u("resolution") == "720p" ? tier("720p", u("duration") * 0.0390625) : tier("1080p", u("duration") * 0.09765625)`,
	// [LLM Hub END: Kling 与 Vidu 官方定价表达式] -- LLM Hub
}
