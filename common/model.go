package common

import "strings"

// ZImagePromptExtendMultiplier is the legacy Ali image request surcharge.
const ZImagePromptExtendMultiplier = 2

var (
	// OpenAIResponseOnlyModels is a list of models that are only available for OpenAI responses.
	OpenAIResponseOnlyModels = []string{
		"o3-pro",
		"o3-deep-research",
		"o4-mini-deep-research",
	}
	ImageGenerationModels = []string{
		"dall-e-3",
		"dall-e-2",
		"prefix:dall-e", // Deprecated upstream models; retained for compatible routes.
		"gpt-image-",
		"qwen-image",
		"z-image",
		"wan2.7-image-pro",
		"wan2.7-image",
		"wan2.6-image",
		"wan2.6-t2i",
		"wan2.5-t2i-preview",
		"wan2.2-t2i-flash",
		"wan2.2-t2i-plus",
		"wanx2.1-t2i-turbo",
		"wanx2.1-t2i-plus",
		"wanx2.0-t2i-turbo",
		"prefix:imagen-",
		"flux-",
		"flux.1-",
		"prefix:doubao-seedream-",
		"prefix:seedream-",
	}
	OpenAITextModels = []string{
		"gpt-",
		"o1",
		"o3",
		"o4",
		"chatgpt",
	}
	VideoGenerationModels = []string{
		"prefix:wan3.0-video",
		"prefix:wan3.1-video",
		"prefix:wan-video",
		"prefix:veo-",
		"prefix:doubao-seedance-",
		"prefix:seedance-",
		"prefix:sora-",
		"prefix:kling-",
		"prefix:jimeng_",
		"prefix:jimeng-",
		"prefix:minimax-hailuo",
		"prefix:minimax-h3",
		"prefix:hailuo",
		"prefix:t2v-01",
		"prefix:i2v-01",
		"prefix:s2v-01",
		"prefix:vidu",
	}
	EmbeddingModels = []string{
		"prefix:text-embedding-",
		"prefix:gemini-embedding-",
		"prefix:doubao-embedding-",
		"prefix:bge-",
	}
)

func IsOpenAIResponseOnlyModel(modelName string) bool {
	for _, m := range OpenAIResponseOnlyModels {
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}

func IsImageGenerationModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range ImageGenerationModels {
		if prefix, ok := strings.CutPrefix(m, "prefix:"); ok {
			if strings.HasPrefix(modelName, prefix) {
				return true
			}
			continue
		}
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}

func IsVideoGenerationModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range VideoGenerationModels {
		if prefix, ok := strings.CutPrefix(m, "prefix:"); ok {
			if strings.HasPrefix(modelName, prefix) {
				return true
			}
			continue
		}
		if strings.Contains(modelName, m) {
			return true
		}
	}
	// wan* 的视频特征匹配：排除逻辑仅限 wan* 前缀，杜绝误伤 wan 生图模型
	if strings.HasPrefix(modelName, "wan") {
		if strings.Contains(modelName, "image") || strings.Contains(modelName, "t2i") {
			return false
		}
		for _, tag := range []string{"-video", "-t2v", "-i2v", "-s2v", "-kf2v"} {
			if strings.Contains(modelName, tag) {
				return true
			}
		}
	}
	return false
}

func IsEmbeddingModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range EmbeddingModels {
		if prefix, ok := strings.CutPrefix(m, "prefix:"); ok {
			if strings.HasPrefix(modelName, prefix) {
				return true
			}
			continue
		}
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}

func IsOpenAITextModel(modelName string) bool {
	modelName = strings.ToLower(modelName)
	for _, m := range OpenAITextModels {
		if strings.Contains(modelName, m) {
			return true
		}
	}
	return false
}
