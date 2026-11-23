package common_test

import (
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/stretchr/testify/assert"
)

func TestWanEndpointsDistinguishImagesFromVideos(t *testing.T) {
	for _, name := range []string{
		"wan2.7-image-pro", "wan2.7-image", "wan2.6-image", "wan2.6-t2i",
		"wan2.5-t2i-preview", "wan2.2-t2i-flash", "wan2.2-t2i-plus",
		"wanx2.1-t2i-turbo", "wanx2.1-t2i-plus", "wanx2.0-t2i-turbo",
	} {
		t.Run(name, func(t *testing.T) {
			assert.Contains(t, common.GetEndpointTypesByChannelType(constant.ChannelTypeAli, name), constant.EndpointTypeImageGeneration)
		})
	}
	for _, name := range []string{
		"wanx2.1-t2v-plus", "wanx2.1-t2v-turbo", "wanx2.1-i2v-plus", "wanx2.1-i2v-turbo",
	} {
		t.Run(name, func(t *testing.T) {
			assert.NotContains(t, common.GetEndpointTypesByChannelType(constant.ChannelTypeAli, name), constant.EndpointTypeImageGeneration)
		})
	}
}
func TestIsVideoGenerationModel(t *testing.T) {
	videoCases := []string{
		"wan3.0-video", "wan3.0-video-prime", "wan2.7-t2v", "wan2.6-i2v", "wan2.2-kf2v-flash", "wan2.2-s2v",
		"veo-3.1-generate-001", "veo-3.1-fast-generate-001", "veo-3.1-lite-generate-001",
		"doubao-seedance-2.5", "doubao-seedance-2.0", "doubao-seedance-2.0-fast", "doubao-seedance-2.0-mini",
		"sora-2", "kling-v1", "jimeng_vgfm_t2v_l20", "jimeng-v2",
		"MiniMax-Hailuo-2.3", "MiniMax-H3", "T2V-01-Director", "I2V-01", "S2V-01", "hailuo-v2",
		"viduq2", "vidu2.0", "vidu1.5",
		"grok-imagine-video", "grok-imagine-video-1.5", "grok-imagine-video-1.5-lite",
	}
	for _, name := range videoCases {
		assert.True(t, common.IsVideoGenerationModel(name), "expected %s to be video model", name)
	}

	nonVideoCases := []string{
		"wan2.7-image-pro", "wan2.7-image", "wan2.6-image", "wan2.6-t2i",
		"minimax-m2.5", "MiniMax-Text-01", "gpt-4o", "claude-sonnet-5",
		"grok-imagine-image", "grok-imagine-image-pro", "grok-4.7",
	}
	for _, name := range nonVideoCases {
		assert.False(t, common.IsVideoGenerationModel(name), "expected %s NOT to be video model", name)
	}
}

func TestIsEmbeddingModel(t *testing.T) {
	assert.True(t, common.IsEmbeddingModel("text-embedding-3-small"))
	assert.True(t, common.IsEmbeddingModel("text-embedding-3-large"))
	assert.True(t, common.IsEmbeddingModel("gemini-embedding-2"))
	assert.True(t, common.IsEmbeddingModel("doubao-embedding-v2"))
	assert.True(t, common.IsEmbeddingModel("bge-large-zh-v1.5"))

	assert.False(t, common.IsEmbeddingModel("gpt-4o"))
	assert.False(t, common.IsEmbeddingModel("gemini-3.8-flash"))
}

func TestIsImageGenerationModel(t *testing.T) {
	assert.True(t, common.IsImageGenerationModel("doubao-seedream-5.0-lite"))
	assert.True(t, common.IsImageGenerationModel("seedream-4.5"))
	assert.True(t, common.IsImageGenerationModel("wan2.7-image-pro"))
	assert.True(t, common.IsImageGenerationModel("dall-e-3"))
	assert.True(t, common.IsImageGenerationModel("grok-imagine-image"))
	assert.True(t, common.IsImageGenerationModel("grok-imagine-image-pro"))
	assert.True(t, common.IsImageGenerationModel("grok-imagine-image-2.0"))
	assert.True(t, common.IsImageGenerationModel("grok-2-image-1212"))

	assert.False(t, common.IsImageGenerationModel("wan3.0-video"))
	assert.False(t, common.IsImageGenerationModel("grok-imagine-video-1.5"))
	assert.False(t, common.IsImageGenerationModel("gpt-4o"))
}

func TestGetEndpointTypesByChannelTypePriorities(t *testing.T) {
	// 1. 视频模型：必须仅包含独占单一端点 openai-video，不得残留 gemini 或 openai
	aliWanEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeAli, "wan3.0-video")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, aliWanEndpoints)

	vertexVeoEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeVertexAi, "veo-3.1-generate-001")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, vertexVeoEndpoints)

	geminiVeoEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeGemini, "veo-3.1-fast-generate-001")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, geminiVeoEndpoints)

	doubaoSeedanceEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeVolcEngine, "doubao-seedance-2.0")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, doubaoSeedanceEndpoints)

	hailuoVideoEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeMiniMax, "MiniMax-Hailuo-2.3")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, hailuoVideoEndpoints)

	for _, name := range []string{"grok-imagine-video", "grok-imagine-video-1.5", "grok-imagine-video-1.5-lite"} {
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, common.GetEndpointTypesByChannelType(constant.ChannelTypeXai, name))
	}

	// 2. 专属视频渠道兜底：无论模型名是否已知，均返回 openai-video
	for _, ch := range []int{
		constant.ChannelTypeSora,
		constant.ChannelTypeKling,
		constant.ChannelTypeJimeng,
		constant.ChannelTypeVidu,
		constant.ChannelTypeDoubaoVideo,
	} {
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAIVideo}, common.GetEndpointTypesByChannelType(ch, "unknown-custom-model"))
	}

	// 3. 聚合/透传渠道（Sub2API / NewAPI）：直通保留完整协议集，不做模型名截断
	sub2apiEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeSub2API, "veo-3.1-generate-001")
	assert.Contains(t, sub2apiEndpoints, constant.EndpointTypeOpenAI)
	assert.Contains(t, sub2apiEndpoints, constant.EndpointTypeAnthropic)
	assert.Contains(t, sub2apiEndpoints, constant.EndpointTypeGemini)

	newapiEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeNewAPI, "wan3.0-video")
	assert.Contains(t, newapiEndpoints, constant.EndpointTypeOpenAI)
	assert.Contains(t, newapiEndpoints, constant.EndpointTypeAnthropic)

	// 4. 嵌入模型：必须仅包含独占单一端点 embeddings
	openaiEmbeddingEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeOpenAI, "text-embedding-3-small")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeEmbeddings}, openaiEmbeddingEndpoints)

	geminiEmbeddingEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeGemini, "gemini-embedding-2")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeEmbeddings}, geminiEmbeddingEndpoints)

	// GPT-6 模型同时支持 Chat Completions 与 Responses；其他 GPT 模型保持仅 openai
	for _, name := range []string{"gpt-6.2-astra", "gpt-6.2-sol", "gpt-6.1-terra", "gpt-6-luna"} {
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAI, constant.EndpointTypeOpenAIResponse}, common.GetEndpointTypesByChannelType(constant.ChannelTypeOpenAI, name))
	}
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAI}, common.GetEndpointTypesByChannelType(constant.ChannelTypeOpenAI, "gpt-4o"))

	// 5. 生图模型：必须仅包含独占单一端点 image-generation
	doubaoSeedreamEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeVolcEngine, "doubao-seedream-5.0-lite")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeImageGeneration}, doubaoSeedreamEndpoints)

	wanImageEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeAli, "wan2.7-image-pro")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeImageGeneration}, wanImageEndpoints)

	for _, name := range []string{"grok-imagine-image", "grok-imagine-image-pro", "grok-imagine-image-2.0", "grok-2-image-1212"} {
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeImageGeneration}, common.GetEndpointTypesByChannelType(constant.ChannelTypeXai, name))
	}

	// 6. 对话模型与多模态对话生图模型（如 Nano Banana 家族）：正常保留双协议/原生协议
	xaiChatEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeXai, "grok-4.7")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAI, constant.EndpointTypeOpenAIResponse}, xaiChatEndpoints)
	minimaxEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeMiniMax, "minimax-m2.5")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeOpenAI}, minimaxEndpoints)

	vertexClaudeEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeVertexAi, "claude-sonnet-5")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeAnthropic, constant.EndpointTypeOpenAI}, vertexClaudeEndpoints)

	geminiChatEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeGemini, "gemini-2.5-flash")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeGemini, constant.EndpointTypeOpenAI}, geminiChatEndpoints)

	nanoBananaEndpoints := common.GetEndpointTypesByChannelType(constant.ChannelTypeGemini, "gemini-3.1-flash-image")
	assert.Equal(t, []constant.EndpointType{constant.EndpointTypeGemini, constant.EndpointTypeOpenAI}, nanoBananaEndpoints)
}

// /v1/models reports the DeepSeek Search and Fetch routing names with their
// own endpoint on the channels that relay them; chat models report every
// protocol DeepSeek serves.
func TestDeepSeekToolRoutingNamesReportTheirEndpoint(t *testing.T) {
	for _, channelType := range []int{constant.ChannelTypeDeepSeek, constant.ChannelTypeNewAPI} {
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeDeepSeekToolsSearch}, common.GetEndpointTypesByChannelType(channelType, constant.DeepSeekSearchModel))
		assert.Equal(t, []constant.EndpointType{constant.EndpointTypeDeepSeekToolsFetch}, common.GetEndpointTypesByChannelType(channelType, constant.DeepSeekFetchModel))
	}
	assert.Equal(t, []constant.EndpointType{
		constant.EndpointTypeOpenAI,
		constant.EndpointTypeOpenAIResponse,
		constant.EndpointTypeAnthropic,
	}, common.GetEndpointTypesByChannelType(constant.ChannelTypeDeepSeek, "deepseek-flash"))
}
