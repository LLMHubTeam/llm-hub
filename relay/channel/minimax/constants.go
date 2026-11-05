package minimax

// https://www.minimaxi.com/document/guides/chat-model/V2?id=65e0736ab2845de20908e2dd

var ModelList = []string{
	// 语言模型 (LLM)
	"MiniMax-M3.1-Flash",
	"MiniMax-M3",
	"MiniMax-H3-Context-IR",
	"abab6.5-chat",
	"abab6.5s-chat",
	"abab6-chat",
	"abab5.5-chat",
	"abab5.5s-chat",
	"MiniMax-M2.7",
	"MiniMax-M2.7-highspeed",
	"MiniMax-M2.1",
	"MiniMax-M2.1-highspeed",
	"MiniMax-M2",
	"MiniMax-M2.5",
	"MiniMax-M2.5-highspeed",
	// 语音模型 (Speech)
	"speech-2.8-hd",
	"speech-2.8-turbo",
	"speech-2.6-hd",
	"speech-2.6-turbo",
	"speech-2.5-hd-preview",
	"speech-2.5-turbo-preview",
	"speech-02-hd",
	"speech-02-turbo",
	"speech-01-hd",
	"speech-01-turbo",
	"Speech-to-Text",
	// 图像模型 (Image)
	"image-01",
	"image-01-live",
	// MCP / 工具
	"API-vlm",
}

var ChannelName = "minimax"
