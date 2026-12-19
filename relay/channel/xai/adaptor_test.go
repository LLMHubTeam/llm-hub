package xai

import (
	"testing"

	relaycommon "github.com/QuantumNous/new-api/relay/common"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestConvertOpenAIRequest_Grok47(t *testing.T) {
	adaptor := &Adaptor{}
	c, _ := gin.CreateTestContext(nil)

	t.Run("reasoning effort suffix is stripped and mapped to reasoning_effort", func(t *testing.T) {
		for _, tc := range []struct {
			model      string
			wantModel  string
			wantEffort string
		}{
			{"grok-4.7-high", "grok-4.7", "high"},
			{"grok-4.7-low", "grok-4.7", "low"},
			{"grok-4.7-medium", "grok-4.7", "medium"},
			{"grok-4.7-xhigh", "grok-4.7", "xhigh"},
			{"grok-4.7", "grok-4.7", ""},
		} {
			t.Run(tc.model, func(t *testing.T) {
				info := &relaycommon.RelayInfo{
					OriginModelName: tc.model,
					ChannelMeta: &relaycommon.ChannelMeta{
						UpstreamModelName: tc.model,
					},
				}
				req := &dto.GeneralOpenAIRequest{
					Model: tc.model,
				}
				res, err := adaptor.ConvertOpenAIRequest(c, info, req)
				require.NoError(t, err)
				converted, ok := res.(*dto.GeneralOpenAIRequest)
				require.True(t, ok)
				assert.Equal(t, tc.wantModel, converted.Model)
				assert.Equal(t, tc.wantEffort, converted.ReasoningEffort)
				assert.Equal(t, tc.wantEffort, info.GetReasoningEffort())
				assert.Equal(t, tc.wantModel, info.UpstreamModelName)
			})
		}
	})

	t.Run("search suffix adds search_parameters", func(t *testing.T) {
		info := &relaycommon.RelayInfo{
			OriginModelName: "grok-4.7-search",
			ChannelMeta: &relaycommon.ChannelMeta{
				UpstreamModelName: "grok-4.7-search",
			},
		}
		req := &dto.GeneralOpenAIRequest{
			Model: "grok-4.7-search",
		}
		res, err := adaptor.ConvertOpenAIRequest(c, info, req)
		require.NoError(t, err)
		toMap, ok := res.(map[string]any)
		require.True(t, ok)
		assert.Equal(t, "grok-4.7", toMap["model"])
		assert.Equal(t, map[string]any{"mode": "on"}, toMap["search_parameters"])
		assert.Equal(t, "grok-4.7", info.UpstreamModelName)
	})
}
