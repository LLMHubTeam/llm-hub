package xai

var ModelList = []string{
	// language models
	"grok-4.7", // -- LLM Hub
	"grok-4-1-fast-reasoning",
	"grok-4-1-fast-non-reasoning",
	"grok-code-fast-1",
	"grok-4-fast-reasoning",
	"grok-4-fast-non-reasoning",
	"grok-4-0709",
	"grok-3-mini",
	"grok-3",
	"grok-2-vision-1212",
	// search variants
	"grok-4.7-search", // -- LLM Hub
	"grok-4-1-fast-reasoning-search",
	"grok-4-1-fast-non-reasoning-search",
	"grok-4-fast-reasoning-search",
	"grok-4-fast-non-reasoning-search",
	"grok-4-0709-search",
	"grok-3-mini-search",
	"grok-3-search",
	// 原上游代码: // grok-3-mini reasoning effort variants -- LLM Hub
	// grok reasoning effort variants -- LLM Hub
	"grok-4.7-low", "grok-4.7-medium", "grok-4.7-high", "grok-4.7-xhigh", // -- LLM Hub
	"grok-3-mini-high", "grok-3-mini-low",
	// image generation models
	"grok-imagine-image-pro",
	"grok-imagine-image",
	"grok-2-image-1212",
	// 原上游代码: // video generation model -- LLM Hub
	// video generation models -- LLM Hub
	"grok-imagine-video",
	"grok-imagine-video-1.5",      // -- LLM Hub
	"grok-imagine-video-1.5-lite", // -- LLM Hub
}

var ChannelName = "xai"
