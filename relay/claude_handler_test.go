package relay

import (
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/setting/model_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// claudeUpstreamBody sends body through ClaudeHelper to a stub Claude channel
// that rejects every request, and returns the fields of the request the
// channel received.
func claudeUpstreamBody(t *testing.T, body string) string {
	t.Helper()
	gin.SetMode(gin.TestMode)
	var captured []byte
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		captured, _ = io.ReadAll(r.Body)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte(`{"type":"error","error":{"type":"invalid_request_error","message":"stub"}}`))
	}))
	t.Cleanup(server.Close)

	var request dto.ClaudeRequest
	require.NoError(t, common.UnmarshalJsonStr(body, &request))
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodPost, "/v1/messages", strings.NewReader(body))
	c.Request.Header.Set("Content-Type", "application/json")
	common.SetContextKey(c, constant.ContextKeyOriginalModel, request.Model)
	common.SetContextKey(c, constant.ContextKeyChannelType, constant.ChannelTypeAnthropic)
	common.SetContextKey(c, constant.ContextKeyChannelBaseUrl, server.URL)
	common.SetContextKey(c, constant.ContextKeyChannelKey, "test-key")
	_ = ClaudeHelper(c, relaycommon.GenRelayInfoClaude(c, &request))

	var received map[string]any
	require.NoError(t, common.Unmarshal(captured, &received))
	fields := map[string]any{}
	for _, name := range []string{"model", "max_tokens", "thinking", "output_config", "temperature", "top_p", "top_k"} {
		if value, ok := received[name]; ok {
			fields[name] = value
		}
	}
	encoded, err := common.Marshal(fields)
	require.NoError(t, err)
	return string(encoded)
}

const claudeTestMessages = `"messages":[{"role":"user","content":"hi"}]`

func TestClaudeHelperDerivesMaxTokensFromThinkingBudgetModifier(t *testing.T) {
	tests := []struct {
		name  string
		model string
		want  string
	}{
		{"budget below the default max_tokens", "claude-sonnet-4-5@thinking:2000", `{"model":"claude-sonnet-4-5","max_tokens":8192,"thinking":{"type":"enabled","budget_tokens":2000}}`},
		{"budget above the default max_tokens raises max_tokens", "claude-sonnet-4-5@thinking:20000", `{"model":"claude-sonnet-4-5","max_tokens":20001,"thinking":{"type":"enabled","budget_tokens":20000}}`},
		{"larger budget raises max_tokens further", "claude-sonnet-4-5@thinking:50000", `{"model":"claude-sonnet-4-5","max_tokens":50001,"thinking":{"type":"enabled","budget_tokens":50000}}`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.JSONEq(t, tt.want, claudeUpstreamBody(t, `{"model":"`+tt.model+`",`+claudeTestMessages+`}`))
		})
	}
}

func TestClaudeHelperKeepsNativeThinkingRequestUnchanged(t *testing.T) {
	body := `{"model":"claude-opus-5-5","max_tokens":2000,"temperature":0.5,"top_p":0.9,"thinking":{"type":"adaptive"},` + claudeTestMessages + `}`
	assert.JSONEq(t, `{"model":"claude-opus-5-5","max_tokens":2000,"temperature":0.5,"top_p":0.9,"thinking":{"type":"adaptive"}}`, claudeUpstreamBody(t, body))
}

func TestClaudeHelperLeavesEffortSuffixAloneWhenThinkingAdapterIsOff(t *testing.T) {
	settings := model_setting.GetClaudeSettings()
	previous := settings.ThinkingAdapterEnabled
	settings.ThinkingAdapterEnabled = false
	t.Cleanup(func() { settings.ThinkingAdapterEnabled = previous })

	body := `{"model":"claude-opus-5-5-high",` + claudeTestMessages + `}`
	assert.JSONEq(t, `{"model":"claude-opus-5-5-high","max_tokens":8192}`, claudeUpstreamBody(t, body))
}

func TestClaudeHelperRendersEffortSuffixAsAdaptiveThinking(t *testing.T) {
	body := `{"model":"claude-opus-5-5-high",` + claudeTestMessages + `}`
	assert.JSONEq(t, `{"model":"claude-opus-5-5","max_tokens":8192,"thinking":{"type":"adaptive","display":"summarized"},"output_config":{"effort":"high"}}`, claudeUpstreamBody(t, body))
}
