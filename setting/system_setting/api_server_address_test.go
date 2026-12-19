// [LLM Hub BEGIN: API 网关域名回退单元测试] -- LLM Hub
package system_setting

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestGetApiServerAddress_Fallback(t *testing.T) {
	origServerAddress := ServerAddress
	origApiServerAddress := ApiServerAddress
	defer func() {
		ServerAddress = origServerAddress
		ApiServerAddress = origApiServerAddress
	}()

	// Case 1: When ApiServerAddress is empty, should fall back to ServerAddress
	ServerAddress = "https://hub.example.com"
	ApiServerAddress = ""
	assert.Equal(t, "https://hub.example.com", GetApiServerAddress())

	// Case 2: When ApiServerAddress is set, should return ApiServerAddress
	ApiServerAddress = "https://api.example.com"
	assert.Equal(t, "https://api.example.com", GetApiServerAddress())
}

// [LLM Hub END: API 网关域名回退单元测试] -- LLM Hub
