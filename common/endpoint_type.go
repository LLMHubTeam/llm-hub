package common

// 原上游代码: import "github.com/QuantumNous/new-api/constant" -- LLM Hub
import (
	"strings" // -- LLM Hub

	"github.com/QuantumNous/new-api/constant"
)

// [LLM Hub BEGIN: 端点类型按渠道和模型模态推断] -- LLM Hub
// 原上游代码:
// // GetEndpointTypesByChannelType 获取渠道最优先端点类型（所有的渠道都支持 OpenAI 端点）
// func GetEndpointTypesByChannelType(channelType int, modelName string) []constant.EndpointType {
// 	// The DeepSeek Search and Fetch routing names serve only their endpoint.
// 	switch modelName {
// 	case constant.DeepSeekSearchModel:
// 		return []constant.EndpointType{constant.EndpointTypeDeepSeekToolsSearch}
// 	case constant.DeepSeekFetchModel:
// 		return []constant.EndpointType{constant.EndpointTypeDeepSeekToolsFetch}
// 	}
// 	var endpointTypes []constant.EndpointType
// 	switch channelType {
// 	case constant.ChannelTypeJina:
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeJinaRerank}
// 	//case constant.ChannelTypeMidjourney, constant.ChannelTypeMidjourneyPlus:
// 	//	endpointTypes = []constant.EndpointType{constant.EndpointTypeMidjourney}
// 	//case constant.ChannelTypeSunoAPI:
// 	//	endpointTypes = []constant.EndpointType{constant.EndpointTypeSuno}
// 	//case constant.ChannelTypeKling:
// 	//	endpointTypes = []constant.EndpointType{constant.EndpointTypeKling}
// 	//case constant.ChannelTypeJimeng:
// 	//	endpointTypes = []constant.EndpointType{constant.EndpointTypeJimeng}
// 	case constant.ChannelTypeAws:
// 		fallthrough
// 	case constant.ChannelTypeAnthropic:
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeAnthropic, constant.EndpointTypeOpenAI}
// 	case constant.ChannelTypeVertexAi:
// 		fallthrough
// 	case constant.ChannelTypeGemini:
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeGemini, constant.EndpointTypeOpenAI}
// 	case constant.ChannelTypeOpenRouter: // OpenRouter 只支持 OpenAI 端点
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI}
// 	case constant.ChannelTypeOpenCode:
// 		if IsOpenAIResponseOnlyModel(modelName) {
// 			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAIResponse}
// 		} else {
// 			endpointTypes = []constant.EndpointType{
// 				constant.EndpointTypeOpenAI,
// 				constant.EndpointTypeOpenAIResponse,
// 			}
// 		}
// 	case constant.ChannelTypeXai:
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI, constant.EndpointTypeOpenAIResponse}
// 	case constant.ChannelTypeDeepSeek:
// 		endpointTypes = []constant.EndpointType{
// 			constant.EndpointTypeOpenAI,
// 			constant.EndpointTypeOpenAIResponse,
// 			constant.EndpointTypeAnthropic,
// 		}
// 	case constant.ChannelTypeVLLM, constant.ChannelTypeSGLang:
// 		endpointTypes = GetAdvancedCustomPreset(channelType).SupportedEndpointTypesForModel(modelName)
// 	case constant.ChannelTypeSora:
// 		endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAIVideo}
// 	case constant.ChannelTypeSub2API, constant.ChannelTypeNewAPI:
// 		endpointTypes = []constant.EndpointType{
// 			constant.EndpointTypeOpenAI,
// 			constant.EndpointTypeOpenAIResponse,
// 			constant.EndpointTypeOpenAIResponseCompact,
// 			constant.EndpointTypeAnthropic,
// 			constant.EndpointTypeGemini,
// 			constant.EndpointTypeOpenAIAlphaSearch,
// 		}
// 	case constant.ChannelTypeCodex:
// 		endpointTypes = []constant.EndpointType{
// 			constant.EndpointTypeOpenAIResponse,
// 			constant.EndpointTypeOpenAIResponseCompact,
// 			constant.EndpointTypeOpenAIAlphaSearch,
// 		}
// 	default:
// 		if IsOpenAIResponseOnlyModel(modelName) {
// 			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAIResponse}
// 		} else {
// 			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI}
// 		}
// 	}
// 	if IsImageGenerationModel(modelName) {
// 		// add to first
// 		endpointTypes = append([]constant.EndpointType{constant.EndpointTypeImageGeneration}, endpointTypes...)
// 	}
// 	return endpointTypes
// }

// GetEndpointTypesByChannelType 获取渠道支持的端点类型列表（按协议优先级排列）
func GetEndpointTypesByChannelType(channelType int, modelName string) []constant.EndpointType {
	// The DeepSeek Search and Fetch routing names serve only their endpoint.
	switch modelName {
	case constant.DeepSeekSearchModel:
		return []constant.EndpointType{constant.EndpointTypeDeepSeekToolsSearch}
	case constant.DeepSeekFetchModel:
		return []constant.EndpointType{constant.EndpointTypeDeepSeekToolsFetch}
	}

	// 1. 聚合/透传渠道：由渠道本身代理全套下游协议，不做模型名过滤
	switch channelType {
	case constant.ChannelTypeSub2API, constant.ChannelTypeNewAPI:
		return []constant.EndpointType{
			constant.EndpointTypeOpenAI,
			constant.EndpointTypeOpenAIResponse,
			constant.EndpointTypeOpenAIResponseCompact,
			constant.EndpointTypeAnthropic,
			constant.EndpointTypeGemini,
			constant.EndpointTypeOpenAIAlphaSearch,
		}
	case constant.ChannelTypeCodex:
		return []constant.EndpointType{
			constant.EndpointTypeOpenAIResponse,
			constant.EndpointTypeOpenAIResponseCompact,
			constant.EndpointTypeOpenAIAlphaSearch,
		}
	}

	// 2. 专属视频渠道兜底：渠道类型已知，无论模型名如何均为视频生成协议
	switch channelType {
	case constant.ChannelTypeSora, constant.ChannelTypeKling,
		constant.ChannelTypeJimeng, constant.ChannelTypeVidu,
		constant.ChannelTypeDoubaoVideo:
		return []constant.EndpointType{constant.EndpointTypeOpenAIVideo}
	}

	// 3. 专用模态模型早返回：通过模型名识别独占端点，杜绝通用文本/对话端点污染
	if IsVideoGenerationModel(modelName) {
		return []constant.EndpointType{constant.EndpointTypeOpenAIVideo}
	}
	if IsImageGenerationModel(modelName) {
		return []constant.EndpointType{constant.EndpointTypeImageGeneration}
	}
	if IsEmbeddingModel(modelName) {
		return []constant.EndpointType{constant.EndpointTypeEmbeddings}
	}

	// 4. 常规渠道文本/对话协议推断
	var endpointTypes []constant.EndpointType
	switch channelType {
	case constant.ChannelTypeJina:
		endpointTypes = []constant.EndpointType{constant.EndpointTypeJinaRerank}
	case constant.ChannelTypeAws, constant.ChannelTypeAnthropic:
		endpointTypes = []constant.EndpointType{constant.EndpointTypeAnthropic, constant.EndpointTypeOpenAI}
	case constant.ChannelTypeVertexAi:
		if strings.HasPrefix(strings.ToLower(modelName), "claude-") {
			endpointTypes = []constant.EndpointType{constant.EndpointTypeAnthropic, constant.EndpointTypeOpenAI}
			break
		}
		endpointTypes = []constant.EndpointType{constant.EndpointTypeGemini, constant.EndpointTypeOpenAI}
	case constant.ChannelTypeGemini:
		endpointTypes = []constant.EndpointType{constant.EndpointTypeGemini, constant.EndpointTypeOpenAI}
	case constant.ChannelTypeOpenRouter: // OpenRouter 只支持 OpenAI 端点
		endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI}
	case constant.ChannelTypeOpenCode:
		if IsOpenAIResponseOnlyModel(modelName) {
			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAIResponse}
		} else {
			endpointTypes = []constant.EndpointType{
				constant.EndpointTypeOpenAI,
				constant.EndpointTypeOpenAIResponse,
			}
		}
	case constant.ChannelTypeXai:
		endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI, constant.EndpointTypeOpenAIResponse}
	case constant.ChannelTypeDeepSeek:
		endpointTypes = []constant.EndpointType{
			constant.EndpointTypeOpenAI,
			constant.EndpointTypeOpenAIResponse,
			constant.EndpointTypeAnthropic,
		}
	case constant.ChannelTypeVLLM, constant.ChannelTypeSGLang:
		endpointTypes = GetAdvancedCustomPreset(channelType).SupportedEndpointTypesForModel(modelName)
	default:
		switch {
		case IsOpenAIResponseOnlyModel(modelName):
			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAIResponse}
		case strings.HasPrefix(strings.ToLower(modelName), "gpt-6"):
			// GPT-6 models are served by both Chat Completions and Responses.
			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI, constant.EndpointTypeOpenAIResponse}
		default:
			endpointTypes = []constant.EndpointType{constant.EndpointTypeOpenAI}
		}
	}
	return endpointTypes
}

// [LLM Hub END: 端点类型按渠道和模型模态推断] -- LLM Hub
