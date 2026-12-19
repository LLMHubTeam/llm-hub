package system_setting

var ServerAddress = "http://localhost:3000"

// [LLM Hub BEGIN: API 网关域名配置] -- LLM Hub
var ApiServerAddress = ""

// [LLM Hub END: API 网关域名配置] -- LLM Hub
var TaskPublicAddress = ""
var WorkerUrl = ""
var WorkerValidKey = ""
var WorkerAllowHttpImageRequestEnabled = false

func EnableWorker() bool {
	return WorkerUrl != ""
}

// [LLM Hub BEGIN: API 网关域名配置] -- LLM Hub
// GetApiServerAddress returns ApiServerAddress if set, otherwise falls back to ServerAddress.
func GetApiServerAddress() string {
	if ApiServerAddress != "" {
		return ApiServerAddress
	}
	return ServerAddress
}

// [LLM Hub END: API 网关域名配置] -- LLM Hub
