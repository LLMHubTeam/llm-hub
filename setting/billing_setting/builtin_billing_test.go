package billing_setting_test

import (
	"net/http/httptest"
	"testing"
	"testing/synctest"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/pkg/jsplugin"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestGPT62BuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, tc := range []struct {
		model                                      string
		input, output, cached, written, written12h int
		quota                                      int
	}{
		// 1000*8 + 100*40 = $0.012
		{"gpt-6.2-astra", 1000, 100, 0, 0, 0, 6000},
		// 80000*16 + 200000*0.8 + 10000*20 + 10000*40 = $2.04
		{"gpt-6.2-astra", 300000, 0, 200000, 20000, 10000, 1020000},
		// GPT-6.3 Astra keeps the GPT-6.2 Astra rates in both context tiers.
		{"gpt-6.3-astra", 1000, 100, 0, 0, 0, 6000},
		{"gpt-6.3-astra", 300000, 0, 200000, 20000, 10000, 1020000},
		// 1000*2 + 100*10 = $0.003
		{"gpt-6.2-sol", 1000, 100, 0, 0, 0, 1500},
		// 80000*4 + 200000*0.2 + 10000*5 + 10000*10 = $0.51
		{"gpt-6.2-sol", 300000, 0, 200000, 20000, 10000, 255000},
	} {
		t.Run(tc.model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tc.model))
			expression, ok := billing_setting.GetBillingExpr(tc.model)
			require.True(t, ok)
			usage := &dto.Usage{
				PromptTokens: tc.input, CompletionTokens: tc.output,
				PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written,
					CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{TTL30mTokens: tc.written - tc.written12h, TTL12hTokens: tc.written12h}},
			}
			params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
		})
	}
}

func TestGPT6AstraBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gpt-6-astra"))
	expression, ok := billing_setting.GetBillingExpr("gpt-6-astra")
	require.True(t, ok)

	for _, tc := range []struct {
		name                                       string
		input, output, cached, written, written12h int
		request                                    string
		quota                                      int
	}{
		{"standard", 1000, 100, 0, 0, 0, `{}`, 7500},
		{"client flex cannot discount standard pricing", 1000, 100, 0, 0, 0, `{"service_tier":"flex"}`, 7500},
		{"cache at context boundary", 272000, 1000, 200000, 20000, 0, `{}`, 510000},
		{"whole request above boundary", 272001, 1000, 200000, 20000, 0, `{}`, 1007510},
		// The prompt caching guide example: 4000 of the 7000 writes are 12h.
		{"12h cache writes", 12000, 0, 4000, 7000, 4000, `{}`, 75750},
		{"12h cache writes above boundary", 300000, 0, 200000, 20000, 10000, `{}`, 1375000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := &dto.Usage{
				PromptTokens: tc.input, CompletionTokens: tc.output,
				PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written,
					CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{TTL30mTokens: tc.written - tc.written12h, TTL12hTokens: tc.written12h}},
			}
			params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression))
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expression, GroupRatio: 1, QuotaPerUnit: 500000,
			}, params, billingexpr.RequestInput{Body: []byte(tc.request)})
			require.NoError(t, err)
			assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
		})
	}

	t.Run("admin options expose defaults without persisting them", func(t *testing.T) {
		recorder := httptest.NewRecorder()
		ctx, _ := gin.CreateTestContext(recorder)
		controller.GetOptions(ctx)
		var response struct {
			Success bool
			Data    []model.Option
		}
		require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
		require.True(t, response.Success)
		found := map[string]string{}
		for _, option := range response.Data {
			if _, ok := common.OptionMap[option.Key]; ok {
				assert.NotContains(t, found, option.Key)
				var values map[string]string
				require.NoError(t, common.UnmarshalJsonStr(option.Value, &values))
				found[option.Key] = values["gpt-6-astra"]
				assert.Equal(t, `{}`, common.OptionMap[option.Key])
			}
		}
		assert.Equal(t, map[string]string{"billing_setting.billing_mode": "tiered_expr", "billing_setting.billing_expr": expression}, found)
	})

	for _, tc := range []struct {
		name, mode, expr, ratios, prices, wantMode string
	}{
		{"custom expression overrides legacy price", "tiered_expr", "p * 7", `{"gpt-6-astra":8}`, `{}`, "tiered_expr"},
		{"explicit ratio mode", "ratio", "", `{}`, `{}`, "ratio"},
		{"existing free token price", "", "", `{"gpt-6-astra":0}`, `{}`, "ratio"},
		{"existing per-call price", "", "", `{}`, `{"gpt-6-astra":0.1}`, "ratio"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
			if tc.mode != "" {
				settings.BillingMode["gpt-6-astra"] = tc.mode
			}
			if tc.expr != "" {
				settings.BillingExpr["gpt-6-astra"] = tc.expr
			}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(tc.ratios))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(tc.prices))
			assert.Equal(t, tc.wantMode, billing_setting.GetBillingMode("gpt-6-astra"))
			actual, ok := billing_setting.GetBillingExpr("gpt-6-astra")
			assert.Equal(t, tc.expr, actual)
			assert.Equal(t, tc.expr != "", ok)
		})
	}
}

// [LLM Hub BEGIN: Google Veo 3.1 官方阶梯计费单测] -- LLM Hub
func TestVeo31BuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	ratio_setting.InitRatioSettings()

	tests := []struct {
		model      string
		seconds    float64
		resolution string
		wantQuota  int
		wantTier   string
	}{
		// Standard
		{"veo-3.1-generate-001", 8, "720p", 1600000, "standard"},
		{"veo-3.1-generate-001", 8, "1080p", 1600000, "standard"},
		{"veo-3.1-generate-001", 8, "4k", 2400000, "4k"},
		{"veo-3.1-generate-preview", 8, "720p", 1600000, "standard"},
		{"veo-3.1-generate-preview", 8, "4k", 2400000, "4k"},

		// Fast
		{"veo-3.1-fast-generate-001", 8, "720p", 400000, "720p"},
		{"veo-3.1-fast-generate-001", 8, "1080p", 480000, "1080p"},
		{"veo-3.1-fast-generate-001", 8, "4k", 1200000, "4k"},
		{"veo-3.1-fast-generate-preview", 8, "720p", 400000, "720p"},
		{"veo-3.1-fast-generate-preview", 8, "1080p", 480000, "1080p"},
		{"veo-3.1-fast-generate-preview", 8, "4k", 1200000, "4k"},

		// Lite
		{"veo-3.1-lite-generate-001", 8, "720p", 200000, "720p"},
		{"veo-3.1-lite-generate-001", 8, "1080p", 320000, "1080p"},
		{"veo-3.1-lite-generate-preview", 8, "720p", 200000, "720p"},
		{"veo-3.1-lite-generate-preview", 8, "1080p", 320000, "1080p"},
	}

	for _, tt := range tests {
		t.Run(tt.model+"_"+tt.resolution, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tt.model))
			expr, ok := billing_setting.GetBillingExpr(tt.model)
			require.True(t, ok)

			facts := map[string]any{
				"seconds":    tt.seconds,
				"resolution": tt.resolution,
			}
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString:       expr,
				ExprHash:         billingexpr.ExprHashString(expr),
				GroupRatio:       1,
				QuotaPerUnit:     500000,
				TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: facts})
			require.NoError(t, err)
			assert.Equal(t, tt.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tt.wantTier, result.MatchedTier)
		})
	}
}

// [LLM Hub END: Google Veo 3.1 官方阶梯计费单测] -- LLM Hub

// Seedream prices are per image in RMB at 8 RMB per USD, as published at
// https://ark.volcengine.com/region:cn-beijing/docs/model-pricing.md:
// 5.5 charges 0.05 per input image and 0.13 / 0.23 / 0.52 per output image up to
// 2.61M / 4.63M / 8.30M pixels; 5.0 pro charges 0.02 per input image and 0.30 / 0.60 per output
// image, or 0.15 / 0.30 when layers are decomposed. The built-in table charges
// every input image on purpose, so the first free one of 5.0 pro is not modeled.
func TestSeedreamBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	tests := []struct {
		name                           string
		model                          string
		lower, higher, above2k, inputs float64
		layered                        bool
		wantQuota                      int
		wantTier                       string
	}{
		{"5.5 one image up to 2.61M", "doubao-seedream-5-5-261028", 1, 0, 0, 0, false, 8125, "standard"},
		{"5.5 one image up to 4.63M", "doubao-seedream-5-5-261028", 0, 1, 0, 0, false, 14375, "standard"},
		{"5.5 every input image is charged", "doubao-seedream-5-5-261028", 0, 1, 0, 3, false, 23750, "standard"},
		{"5.5 layers are priced like single images", "doubao-seedream-5-5-261028", 5, 1, 0, 1, true, 58125, "standard"},
		{"5.5 one image up to 8.30M", "doubao-seedream-5-5-261028", 0, 1, 1, 0, false, 32500, "standard"},
		{"5.5 mixed sizes add the difference only above 4.63M", "doubao-seedream-5-5-261028", 1, 2, 1, 1, false, 58125, "standard"},
		{"5.0 pro one image up to 2.61M", "doubao-seedream-5-0-pro-260628", 1, 0, 0, 0, false, 18750, "standard"},
		{"5.0 pro one image above 2.61M", "doubao-seedream-5-0-pro-260628", 0, 1, 0, 0, false, 37500, "standard"},
		{"5.0 pro input images", "doubao-seedream-5-0-pro-260628", 1, 0, 0, 2, false, 21250, "standard"},
		{"5.0 pro layer decomposition", "doubao-seedream-5-0-pro-260628", 4, 1, 0, 1, true, 57500, "layers"},
		{"5.0 pro alias", "doubao-seedream-5.0-pro", 0, 1, 0, 0, false, 37500, "standard"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tt.model))
			expr, ok := billing_setting.GetBillingExpr(tt.model)
			require.True(t, ok)
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000, TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{
				"images_up_to_1_5k": tt.lower, "images_above_1_5k": tt.higher, "images_above_2k": tt.above2k, "input_images": tt.inputs, "layer_decomposition": tt.layered,
			}})
			require.NoError(t, err)
			assert.Equal(t, tt.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tt.wantTier, result.MatchedTier)
		})
	}
}

// MiniMax-H3-Max prices per second in RMB at 8 RMB per USD, from the MiniMax
// pricing page: 768P output 0.50, input video 0.97; 480P output 0.33, input video
// 0.37; input images 0.50 each. The two free images per task are not modeled,
// like the five free images of MiniMax-H3.
func TestMiniMaxH3MaxBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, tc := range []struct {
		name                             string
		resolution                       string
		seconds, inputVideo, inputImages float64
		wantQuota                        int
		wantTier                         string
	}{
		{"768P output", "768P", 5, 0, 0, 156250, "768p"},                       // 5 * 0.0625
		{"768P with input video and images", "768P", 5, 10, 3, 856250, "768p"}, // 0.3125 + 10*0.12125 + 3*0.0625
		{"480P output", "480P", 5, 0, 0, 103125, "480p"},                       // 5 * 0.04125
		{"480P with input video and images", "480P", 5, 10, 3, 428125, "480p"}, // 0.20625 + 10*0.04625 + 3*0.0625
	} {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("MiniMax-H3-Max"))
			expr, ok := billing_setting.GetBillingExpr("MiniMax-H3-Max")
			require.True(t, ok)
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000, TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{
				"seconds": tc.seconds, "resolution": tc.resolution, "input_video_seconds": tc.inputVideo, "input_images": tc.inputImages,
			}})
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tc.wantTier, result.MatchedTier)
		})
	}
}

// [LLM Hub BEGIN: 海螺 2.3/02 按 6 秒、10 秒视频计价] -- LLM Hub
// Hailuo 2.3, 2.3-Fast and 02 charge MiniMax's per-video prices (8 RMB per USD)
// by resolution and the 6s/10s option the hailuo plugin reports. 1080P renders
// 6 seconds only; its tier ignores the option.
func TestHailuoPerVideoBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, tc := range []struct {
		model, resolution, duration string
		wantQuota                   int
		wantTier                    string
	}{
		{"MiniMax-Hailuo-2.3", "768P", "6", 125000, "768p_6s"},        // 2.00 RMB
		{"MiniMax-Hailuo-2.3", "768P", "10", 250000, "768p_10s"},      // 4.00 RMB
		{"MiniMax-Hailuo-2.3", "1080P", "6", 218750, "1080p"},         // 3.50 RMB
		{"MiniMax-Hailuo-2.3-Fast", "768P", "6", 84375, "768p_6s"},    // 1.35 RMB
		{"MiniMax-Hailuo-2.3-Fast", "768P", "10", 140625, "768p_10s"}, // 2.25 RMB
		{"MiniMax-Hailuo-2.3-Fast", "1080P", "6", 144375, "1080p"},    // 2.31 RMB
		{"MiniMax-Hailuo-02", "512P", "6", 37500, "512p_6s"},          // 0.60 RMB
		{"MiniMax-Hailuo-02", "512P", "10", 62500, "512p_10s"},        // 1.00 RMB
		{"MiniMax-Hailuo-02", "768P", "6", 125000, "768p_6s"},         // 2.00 RMB
		{"MiniMax-Hailuo-02", "768P", "10", 250000, "768p_10s"},       // 4.00 RMB
		{"MiniMax-Hailuo-02", "1080P", "6", 218750, "1080p"},          // 3.50 RMB
	} {
		t.Run(tc.model+" "+tc.resolution+" "+tc.duration+"s", func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(tc.model))
			expr, ok := billing_setting.GetBillingExpr(tc.model)
			require.True(t, ok)
			seconds := 6.0
			if tc.duration == "10" {
				seconds = 10
			}
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000, TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{
				"seconds": seconds, "resolution": tc.resolution, "video_duration": tc.duration,
			}})
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tc.wantTier, result.MatchedTier)
		})
	}
}

// [LLM Hub END: 海螺 2.3/02 按 6 秒、10 秒视频计价] -- LLM Hub

// HappyWan charges input and output video at the same per-second price by
// output resolution (0.3 / 0.6 / 1.2 RMB at 480P / 720P / 1080P, 8 RMB per USD).
// The alibaba plugin reports seconds as input plus output duration.
func TestHappyWanBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, tc := range []struct {
		resolution string
		seconds    float64
		wantQuota  int
		wantTier   string
	}{
		{"480P", 10, 187500, "480p"},    // 10 * 0.0375
		{"720P", 10, 375000, "720p"},    // 10 * 0.075
		{"1080P", 10, 750000, "1080p"},  // 10 * 0.15
		{"1080P", 55, 4125000, "1080p"}, // 10s input video + 45s output
	} {
		t.Run(tc.resolution, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("happywan"))
			expr, ok := billing_setting.GetBillingExpr("happywan")
			require.True(t, ok)
			result, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000, TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: map[string]any{"seconds": tc.seconds, "resolution": tc.resolution}})
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tc.wantTier, result.MatchedTier)
		})
	}
}

// A built-in expression only applies while no legacy ratio or fixed price is
// configured for the model, so a default left in the legacy tables silently
// keeps the model on flat ratio billing. Start-up loads exactly those defaults.
func TestBuiltinExpressionsAreNotShadowedByDefaultLegacyPrices(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
	ratio_setting.InitRatioSettings()

	var shadowed []string
	for name := range billing_setting.GetBuiltinBillingExprCopy() {
		if billing_setting.GetBillingMode(name) != billing_setting.BillingModeTieredExpr {
			shadowed = append(shadowed, name)
		}
	}
	assert.Empty(t, shadowed, "remove these models from the default legacy ratio and price tables")
}

func TestImageModelBuiltinPricesAndOverrides(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	for _, name := range []string{"gpt-image-2", "gpt-image-2.5-sunburst", "gpt-image-2.5-flare"} {
		t.Run(name, func(t *testing.T) {
			*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))
			expression, ok := billing_setting.GetBillingExpr(name)
			require.True(t, ok)
			usage := &dto.Usage{PromptTokens: 1000, CompletionTokens: 100, PromptTokensDetails: dto.InputTokenDetails{
				CachedTokens: 300, ImageTokens: 600, CachedTokensDetails: &dto.CachedTokenDetails{ImageTokens: common.GetPointer(200)},
			}}
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000},
				service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expression)))
			require.NoError(t, err)
			assert.Equal(t, 4113, result.ActualQuotaAfterGroup)
			encoded, err := common.Marshal(map[string]float64{name: 0})
			require.NoError(t, err)
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(string(encoded)))
			assert.Equal(t, "ratio", billing_setting.GetBillingMode(name))
			require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
			require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(string(encoded)))
			assert.Equal(t, "ratio", billing_setting.GetBillingMode(name))
			settings.BillingMode[name] = "tiered_expr"
			settings.BillingExpr[name] = `tier("custom", p * 7)`
			actual, ok := billing_setting.GetBillingExpr(name)
			require.True(t, ok)
			assert.Equal(t, settings.BillingExpr[name], actual)
		})
	}
}
func TestGPT6SolAndLunaBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	t.Run("gpt-6-sol", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gpt-6-sol"))
		expr, ok := billing_setting.GetBillingExpr("gpt-6-sol")
		require.True(t, ok)

		for _, tc := range []struct {
			name                           string
			input, output, cached, written int
			quota                          int
			wantTier                       string
		}{
			{"standard", 1000, 100, 0, 0, 1500, "standard"},
			{"cache at context boundary", 272000, 1000, 200000, 20000, 102000, "standard"},
			{"whole request above boundary", 272001, 1000, 200000, 20000, 201502, "long_context"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				usage := &dto.Usage{
					PromptTokens: tc.input, CompletionTokens: tc.output,
					PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written},
				}
				params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
				result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, params)
				require.NoError(t, err)
				assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
				assert.Equal(t, tc.wantTier, result.MatchedTier)
			})
		}
	})

	t.Run("gpt-6-luna", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gpt-6-luna"))
		expr, ok := billing_setting.GetBillingExpr("gpt-6-luna")
		require.True(t, ok)

		for _, tc := range []struct {
			name                           string
			input, output, cached, written int
			quota                          int
			wantTier                       string
		}{
			{"standard", 1000, 100, 0, 0, 75, "standard"},
			{"cache at context boundary", 272000, 1000, 200000, 20000, 5100, "standard"},
			{"whole request above boundary", 272001, 1000, 200000, 20000, 10075, "long_context"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				usage := &dto.Usage{
					PromptTokens: tc.input, CompletionTokens: tc.output,
					PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written},
				}
				params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
				result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, params)
				require.NoError(t, err)
				assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
				assert.Equal(t, tc.wantTier, result.MatchedTier)
			})
		}
	})

	t.Run("gpt-6.1-sol", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gpt-6.1-sol"))
		expr, ok := billing_setting.GetBillingExpr("gpt-6.1-sol")
		require.True(t, ok)

		for _, tc := range []struct {
			name                           string
			input, output, cached, written int
			quota                          int
			wantTier                       string
		}{
			{"standard", 1000, 100, 0, 0, 1500, "standard"},
			{"cache at context boundary", 272000, 1000, 200000, 20000, 92000, "standard"},
			{"whole request above boundary", 272001, 1000, 200000, 20000, 181502, "long_context"},
		} {
			t.Run(tc.name, func(t *testing.T) {
				usage := &dto.Usage{
					PromptTokens: tc.input, CompletionTokens: tc.output,
					PromptTokensDetails: dto.InputTokenDetails{CachedTokens: tc.cached, CacheWriteTokens: tc.written},
				}
				params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
				result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, params)
				require.NoError(t, err)
				assert.Equal(t, tc.quota, result.ActualQuotaAfterGroup)
				assert.Equal(t, tc.wantTier, result.MatchedTier)
			})
		}
	})
}

func TestClaudeSonnetAndOpus55BuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, model := range []string{"claude-opus-5-5", "claude-opus-5-6", "claude-opus-5.6"} {
		t.Run(model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model))
			expr, ok := billing_setting.GetBillingExpr(model)
			require.True(t, ok)

			usage := &dto.Usage{
				UsageSemantic:               "anthropic",
				PromptTokens:                1000,
				CompletionTokens:            200,
				ClaudeCacheCreation5mTokens: 300,
				ClaudeCacheCreation1hTokens: 100,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens: 500,
				},
			}
			params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(expr))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, 5200, result.ActualQuotaAfterGroup)
			assert.Equal(t, "base", result.MatchedTier)
		})
	}

	t.Run("claude-fable-5-2", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("claude-fable-5-2"))
		expr, ok := billing_setting.GetBillingExpr("claude-fable-5-2")
		require.True(t, ok)

		usage := &dto.Usage{
			UsageSemantic:               "anthropic",
			PromptTokens:                1000,
			CompletionTokens:            200,
			ClaudeCacheCreation5mTokens: 300,
			ClaudeCacheCreation1hTokens: 100,
			PromptTokensDetails: dto.InputTokenDetails{
				CachedTokens: 500,
			},
		}
		params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(expr))
		result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
			ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
		}, params)
		require.NoError(t, err)
		// 1000*8 + 200*40 + 500*0.2 + 300*10 + 100*16 = 20700 → $0.0207
		assert.Equal(t, 10350, result.ActualQuotaAfterGroup)
		assert.Equal(t, "base", result.MatchedTier)
	})

	for _, model := range []string{"claude-sonnet-5-5", "claude-sonnet-5-6", "claude-sonnet-5.6"} {
		t.Run(model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model))
			expr, ok := billing_setting.GetBillingExpr(model)
			require.True(t, ok)

			usage := &dto.Usage{
				UsageSemantic:               "anthropic",
				PromptTokens:                1000,
				CompletionTokens:            200,
				ClaudeCacheCreation5mTokens: 300,
				ClaudeCacheCreation1hTokens: 100,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens: 500,
				},
			}
			params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(expr))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, 2600, result.ActualQuotaAfterGroup)
			assert.Equal(t, "base", result.MatchedTier)
		})
	}

	t.Run("claude-haiku-5-5", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("claude-haiku-5-5"))
		expr, ok := billing_setting.GetBillingExpr("claude-haiku-5-5")
		require.True(t, ok)

		t.Run("standard tier", func(t *testing.T) {
			usage := &dto.Usage{
				UsageSemantic:               "anthropic",
				PromptTokens:                10000,
				CompletionTokens:            2000,
				ClaudeCacheCreation5mTokens: 4000,
				ClaudeCacheCreation1hTokens: 1000,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens: 5000,
				},
			}
			params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(expr))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, 1375, result.ActualQuotaAfterGroup)
			assert.Equal(t, "standard", result.MatchedTier)
		})

		t.Run("long_context tier", func(t *testing.T) {
			usage := &dto.Usage{
				UsageSemantic:               "anthropic",
				PromptTokens:                95000,
				CompletionTokens:            2000,
				ClaudeCacheCreation5mTokens: 4000,
				ClaudeCacheCreation1hTokens: 1000,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens: 5000,
				},
			}
			params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(expr))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, 28125, result.ActualQuotaAfterGroup)
			assert.Equal(t, "long_context", result.MatchedTier)
		})
	})
}

func TestGrok47BuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("grok-4.7"))
	expr, ok := billing_setting.GetBillingExpr("grok-4.7")
	require.True(t, ok)

	for _, tc := range []struct {
		name                  string
		input, output, cached int
		wantQuota             int
		wantTier              string
	}{
		{"standard tier with cache", 1000, 100, 200, 1150, "standard"},
		{"boundary below 200k", 199999, 1000, 0, 202999, "standard"},
		{"boundary at 200k", 200000, 1000, 0, 406000, "long_context"},
		{"long_context with cache", 250000, 1000, 50000, 431000, "long_context"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			usage := &dto.Usage{
				PromptTokens:     tc.input,
				CompletionTokens: tc.output,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens: tc.cached,
				},
			}
			params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
			result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
			assert.Equal(t, tc.wantTier, result.MatchedTier)
		})
	}
}

func TestGemini4ArgonBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	savedOptions := common.OptionMap
	t.Cleanup(func() {
		*settings, common.OptionMap = saved, savedOptions
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	common.OptionMap = map[string]string{"billing_setting.billing_mode": `{}`, "billing_setting.billing_expr": `{}`}
	require.NoError(t, config.GlobalConfig.LoadFromDB(common.OptionMap))
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	for _, model := range []struct {
		name  string
		cases []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}
	}{
		{"gemini-4-argon", []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}{
			{"pure text without cache", 1000, 100, 0, 3000},
			{"with implicit context cache", 1000, 100, 200, 2620},
			{"large context with cache", 100000, 2000, 50000, 125000},
		}},
		{"gemini-4-carbon", []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}{
			{"pure text without cache", 1000, 100, 0, 3000},
			{"large context with cache", 100000, 2000, 50000, 125000},
		}},
		{"gemini-4-neon", []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}{
			{"pure text without cache", 1000, 100, 0, 2250},
			{"large context with cache", 100000, 2000, 50000, 93750},
		}},
		{"gemini-4-hydrogen", []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}{
			{"pure text without cache", 1000, 100, 0, 1125},
			{"large context with cache", 100000, 2000, 50000, 46875},
		}},
		{"gemini-helium", []struct {
			name                  string
			input, output, cached int
			wantQuota             int
		}{
			{"pure text without cache", 1000, 100, 0, 1125},
			{"large context with cache", 100000, 2000, 50000, 46875},
		}},
	} {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model.name))
		expr, ok := billing_setting.GetBillingExpr(model.name)
		require.True(t, ok)

		for _, tc := range model.cases {
			t.Run(model.name+"/"+tc.name, func(t *testing.T) {
				usage := &dto.Usage{
					PromptTokens:     tc.input,
					CompletionTokens: tc.output,
					PromptTokensDetails: dto.InputTokenDetails{
						CachedTokens: tc.cached,
					},
				}
				params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
				result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, params)
				require.NoError(t, err)
				assert.Equal(t, tc.wantQuota, result.ActualQuotaAfterGroup)
				assert.Equal(t, "base", result.MatchedTier)
			})
		}
	}
}

// DeepSeek prices are peak/off-peak expressions in USD per 1M tokens; peak is
// twice off-peak. The same usage settles to the same quota from a Chat,
// Responses or Anthropic response, and the Search/Fetch routing names cost
// 5 RMB ($0.625) per 1,000 requests with no token price. Which tier runs depends on the clock; both are pinned here.
func TestDeepSeekBuiltinBilling(t *testing.T) {
	settings := config.GlobalConfig.Get("billing_setting").(*billing_setting.BillingSetting)
	saved := *settings
	savedRatios, savedPrices := ratio_setting.ModelRatio2JSONString(), ratio_setting.ModelPrice2JSONString()
	t.Cleanup(func() {
		*settings = saved
		require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(savedRatios))
		require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(savedPrices))
	})
	*settings = billing_setting.BillingSetting{BillingMode: map[string]string{}, BillingExpr: map[string]string{}}
	require.NoError(t, ratio_setting.UpdateModelRatioByJSONString(`{}`))
	require.NoError(t, ratio_setting.UpdateModelPriceByJSONString(`{}`))

	// 1000 cache-miss + 2000 cache-hit input tokens and 500 output tokens.
	chat := &dto.Usage{PromptTokens: 3000, CompletionTokens: 500, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 2000}}
	responses := &dto.Usage{}
	service.ApplyResponsesUsage(responses, &dto.Usage{InputTokens: 3000, OutputTokens: 500, InputTokensDetails: &dto.InputTokenDetails{CachedTokens: 2000}})
	anthropic := &dto.Usage{PromptTokens: 1000, CompletionTokens: 500, PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 2000}, UsageSemantic: "anthropic"}
	quota := func(t *testing.T, expression string, usage *dto.Usage) billingexpr.TieredResult {
		t.Helper()
		params := service.BuildTieredTokenParams(usage, usage.UsageSemantic == "anthropic", billingexpr.UsedVars(expression))
		result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
			ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
		}, params)
		require.NoError(t, err)
		return result
	}
	for model, want := range map[string]map[string]int{
		// flash (1 USD = 8 RMB): 1000*0.125 + 2000*0.0025 + 500*0.5 = $0.00038 off-peak.
		"deepseek-flash":               {"off_peak": 190, "peak": 380},
		"deepseek-v4-flash":            {"off_peak": 190, "peak": 380},
		"deepseek-v4-flash-vision-exp": {"off_peak": 190, "peak": 380},
		"deepseek-v4-1-flash":          {"off_peak": 190, "peak": 380},
		"deepseek-v4.1-flash":          {"off_peak": 190, "peak": 380},
		// pro: 1000*0.5625 + 2000*0.01875 + 500*1.6875 = $0.00144375 off-peak.
		"deepseek-v4-pro": {"off_peak": 722, "peak": 1444},
	} {
		t.Run(model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model))
			expression, ok := billing_setting.GetBillingExpr(model)
			require.True(t, ok)
			for _, tc := range []struct {
				at, tier string
			}{
				{"2027-01-01T10:00:00+08:00", "off_peak"}, // Friday, New Year
				{"2027-01-02T10:00:00+08:00", "off_peak"},
				{"2027-01-04T10:00:00+08:00", "peak"},
				{"2027-01-31T10:00:00+08:00", "off_peak"}, // Sunday makeup workday
				{"2027-02-10T15:00:00+08:00", "off_peak"}, // Spring Festival break
				{"2027-02-15T14:00:00+08:00", "peak"},
				{"2027-02-15T18:00:00+08:00", "off_peak"},
			} {
				at, err := time.Parse(time.RFC3339, tc.at)
				require.NoError(t, err)
				synctest.Test(t, func(t *testing.T) {
					time.Sleep(time.Until(at))
					for name, usage := range map[string]*dto.Usage{"chat": chat, "responses": responses, "anthropic": anthropic} {
						result := quota(t, expression, usage)
						assert.Equal(t, tc.tier, result.MatchedTier, "%s at %s", name, tc.at)
						assert.Equal(t, want[tc.tier], result.ActualQuotaAfterGroup, "%s at %s", name, tc.at)
					}
				})
			}
		})
	}
	for _, model := range []string{"deepseek-search", "deepseek-fetch"} {
		expression, ok := billing_setting.GetBillingExpr(model)
		require.True(t, ok, model)
		result := quota(t, expression, &dto.Usage{})
		assert.Equal(t, billingexpr.BillingUnitRequest, result.BillingUnit, model)
		assert.Equal(t, 313, result.ActualQuotaAfterGroup, model) // 5 RMB per 1,000 requests = $0.000625 each
	}
}

func TestNewBuiltinBillingExpressions(t *testing.T) {
	generation := jsplugin.DefaultRegistry.Generation()
	require.NotNil(t, generation)
	for modelName, expr := range billing_setting.GetBuiltinBillingExprCopy() {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(modelName), modelName)
		actual, ok := billing_setting.GetBillingExpr(modelName)
		require.True(t, ok, modelName)
		assert.Equal(t, expr, actual, modelName)

		if plugins := generation.PluginsByModel(modelName); len(plugins) > 0 {
			for _, plugin := range plugins {
				schema, _ := plugin.Meta.UsageForModel(modelName)
				require.NoError(t, billing_setting.SmokeTestTaskExpr(expr, schema), "%s (%s)", modelName, plugin.Meta.Key)
			}
		} else {
			require.NoError(t, billing_setting.SmokeTestExpr(expr), modelName)
		}
	}

	t.Run("kimi RMB/8 pricing", func(t *testing.T) {
		k3Expr, ok := billing_setting.GetBillingExpr("kimi-k3")
		require.True(t, ok)
		k3Snap := &billingexpr.BillingSnapshot{ExprString: k3Expr, ExprHash: billingexpr.ExprHashString(k3Expr), GroupRatio: 1, QuotaPerUnit: 500000}
		usage := &dto.Usage{
			UsageSemantic:               "anthropic",
			PromptTokens:                1000,
			CompletionTokens:            200,
			ClaudeCacheCreation5mTokens: 400,
			ClaudeCacheCreation1hTokens: 200,
			PromptTokensDetails:         dto.InputTokenDetails{CachedTokens: 1000},
		}
		params := service.BuildTieredTokenParams(usage, true, billingexpr.UsedVars(k3Expr))
		res, err := billingexpr.ComputeTieredQuota(k3Snap, params)
		require.NoError(t, err)
		// 1000*2.5 + 200*12.5 + 1000*0.25 + 400*2.5 + 200*5 = 7250 ($0.00725) -> 3625 quota
		assert.Equal(t, 3625, res.ActualQuotaAfterGroup)

		k2Expr, ok := billing_setting.GetBillingExpr("kimi-k2.7-code")
		require.True(t, ok)
		k2Snap := &billingexpr.BillingSnapshot{ExprString: k2Expr, ExprHash: billingexpr.ExprHashString(k2Expr), GroupRatio: 1, QuotaPerUnit: 500000}
		k2Usage := &dto.Usage{
			PromptTokens:        1000,
			CompletionTokens:    200,
			PromptTokensDetails: dto.InputTokenDetails{CachedTokens: 200},
		}
		k2Params := service.BuildTieredTokenParams(k2Usage, false, billingexpr.UsedVars(k2Expr))
		k2Res, err := billingexpr.ComputeTieredQuota(k2Snap, k2Params)
		require.NoError(t, err)
		// 800*0.8125 + 200*3.375 + 200*0.1625 = 650 + 675 + 32.5 = 1357.5 ($0.0013575) -> 679 quota
		assert.Equal(t, 679, k2Res.ActualQuotaAfterGroup)
	})

	t.Run("gpt 12h cache write pricing", func(t *testing.T) {
		for _, tc := range []struct {
			model string
			quota int
		}{
			// 5000 uncached + 4000 cached + 3000 30m-write + 4000 12h-write (total input 16000)
			{"gpt-6-sol", 19150},       // 5000*2 + 4000*0.2 + 3000*2.5 + 4000*5 = 38300 -> 19150
			{"gpt-6-luna", 958},        // 38300 * 0.05 = 1915 -> 958
			{"gpt-6.1-sol", 18950},     // 5000*2 + 4000*0.1 + 3000*2.5 + 4000*5 = 37900 -> 18950
			{"gpt-5.6-sol", 38300},     // 5000*4 + 4000*0.4 + 3000*5 + 4000*10 = 76600 -> 38300
			{"gpt-6.1-terra", 9475},    // 5000*1 + 4000*0.05 + 3000*1.25 + 4000*2.5 = 18950 -> 9475
			{"gpt-6-rosalind", 143625}, // 5000*15 + 4000*1.5 + 3000*18.75 + 4000*37.5 = 287250 -> 143625
		} {
			expr, ok := billing_setting.GetBillingExpr(tc.model)
			require.True(t, ok, tc.model)
			usage := &dto.Usage{
				PromptTokens: 16000,
				PromptTokensDetails: dto.InputTokenDetails{
					CachedTokens:     4000,
					CacheWriteTokens: 7000,
					CacheWriteTokensDetails: &dto.CacheWriteTokenDetails{
						TTL30mTokens: 3000,
						TTL12hTokens: 4000,
					},
				},
			}
			params := service.BuildTieredTokenParams(usage, false, billingexpr.UsedVars(expr))
			res, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, params)
			require.NoError(t, err, tc.model)
			assert.Equal(t, tc.quota, res.ActualQuotaAfterGroup, tc.model)
		}
	})

	t.Run("current promotional and Kimi prices", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			model    string
			params   billingexpr.TokenParams
			wantTier string
			want     int
		}{
			// qwen3.7-plus at the current 8折 price: 1.6/6.4 RMB up to 256K, 4.8/19.2 RMB above (list 2/8 and 6/24).
			{"qwen3.7-plus short context", "qwen3.7-plus", billingexpr.TokenParams{P: 100000, C: 1000, Len: 100000}, "standard", 10400},
			{"qwen3.7-plus long context", "qwen3.7-plus", billingexpr.TokenParams{P: 300000, C: 1000, Len: 300000}, "long_context", 91200},
			// Kimi price page: K3.1 Pro 13/68 RMB, cache hit 1.3, cache write 13 (5m) / 26 (1h); highspeed doubles input/output.
			{"kimi-k3.1-pro", "kimi-k3.1-pro", billingexpr.TokenParams{P: 1000, C: 500, CR: 2000, CC: 400, CC1h: 200, Len: 3600}, "base", 3750},
			{"kimi-k3.1-pro-highspeed", "kimi-k3.1-pro-highspeed", billingexpr.TokenParams{P: 1000, C: 500, CR: 2000, Len: 3000}, "base", 6038}, // 1000*3.25 + 500*17 + 2000*0.1625 = 12075 -> 6037.5
			{"kimi-k2.7-code-highspeed", "kimi-k2.7-code-highspeed", billingexpr.TokenParams{P: 1000, C: 500, CR: 2000, Len: 3000}, "base", 2825},
		} {
			t.Run(tc.name, func(t *testing.T) {
				expr, ok := billing_setting.GetBillingExpr(tc.model)
				require.True(t, ok)
				res, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, tc.params)
				require.NoError(t, err)
				assert.Equal(t, tc.wantTier, res.MatchedTier)
				assert.Equal(t, tc.want, res.ActualQuotaAfterGroup)
			})
		}
	})

	t.Run("qwen-plus input-length tiers", func(t *testing.T) {
		expr, ok := billing_setting.GetBillingExpr("qwen-plus")
		require.True(t, ok)
		// Non-thinking prices in RMB / 8: <=128K 0.8 in 2 out, <=256K 2.4 in 20 out, else 4.8 in 48 out.
		for _, tc := range []struct {
			length   float64
			wantTier string
			want     int
		}{
			{128000, "standard", 6525},      // 128000*0.1 + 1000*0.25 = 13050
			{128001, "mid_context", 20450},  // 128001*0.3 + 1000*2.5 = 40900.3
			{256001, "long_context", 79800}, // 256001*0.6 + 1000*6 = 159600.6
		} {
			res, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
				ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
			}, billingexpr.TokenParams{P: tc.length, C: 1000, Len: tc.length})
			require.NoError(t, err)
			assert.Equal(t, tc.wantTier, res.MatchedTier, tc.length)
			assert.Equal(t, tc.want, res.ActualQuotaAfterGroup, tc.length)
		}
	})

	t.Run("qwen omni audio-only output billing", func(t *testing.T) {
		for _, tc := range []struct {
			name     string
			model    string
			params   billingexpr.TokenParams
			wantTier string
			want     int
		}{
			// 3.5 Omni: 7/53 RMB input, 40 RMB text output; with audio output only the audio (213 RMB) is billed.
			{"text output", "qwen3.5-omni-plus", billingexpr.TokenParams{P: 50000, AI: 50000, C: 20000, Len: 100000}, "text_output", 237500},
			{"audio output ignores its text", "qwen3.5-omni-plus", billingexpr.TokenParams{P: 50000, AI: 50000, C: 7000, AO: 10000, Len: 100000}, "audio_output", 320625},
			{"realtime audio output", "qwen3.5-omni-plus-realtime", billingexpr.TokenParams{P: 10000, C: 3000, AO: 20000, Len: 10000}, "audio_output", 381250},
			// 3.8 Omni realtime: 1.5/6 RMB input, 4.5 RMB text output; with audio output only the 12 RMB audio is billed.
			{"3.8 realtime text output", "qwen3.8-omni-flash-realtime", billingexpr.TokenParams{P: 10000, AI: 4000, C: 2000, Len: 14000}, "text_output", 3000},
			{"3.8 realtime audio output", "qwen3.8-omni-flash-realtime", billingexpr.TokenParams{P: 10000, AI: 4000, C: 2000, AO: 8000, Len: 14000}, "audio_output", 8438}, // 1875 + 3000 + 8000*1.5 = 16875 -> 8437.5, the 2000 text tokens are free
			// 3 Omni flash: text output costs 6.9 RMB for text-only input and 12.7 RMB for multimodal input.
			{"text-only input", "qwen3-omni-flash", billingexpr.TokenParams{P: 100000, C: 10000, Len: 100000}, "text_input", 15563},
			{"multimodal input", "qwen3-omni-flash", billingexpr.TokenParams{P: 80000, Img: 20000, C: 10000, Len: 100000}, "multimodal_input", 21063},
			{"audio output", "qwen3-omni-flash", billingexpr.TokenParams{P: 100000, C: 5000, AO: 10000, Len: 100000}, "audio_output", 50375},
		} {
			t.Run(tc.name, func(t *testing.T) {
				expr, ok := billing_setting.GetBillingExpr(tc.model)
				require.True(t, ok)
				res, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
					ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000,
				}, tc.params)
				require.NoError(t, err)
				assert.Equal(t, tc.wantTier, res.MatchedTier)
				assert.Equal(t, tc.want, res.ActualQuotaAfterGroup)
			})
		}
	})

	t.Run("task plugin builtin expressions", func(t *testing.T) {
		for _, tc := range []struct {
			model     string
			facts     map[string]any
			wantTier  string
			wantQuota int
		}{
			{"qwen-image-3.0-pro", map[string]any{"output_image_type": "qima_output_1k", "image_count": float64(2), "input_image_count": float64(1)}, "1k", 32500},
			{"qwen-image-3.0-pro", map[string]any{"output_image_type": "qima_output_2k", "image_count": float64(2), "input_image_count": float64(1)}, "2k", 63750},
			// qwen-image-3.5, 2 images + 10 inputs: (2 * 0.08 + 10 * 0.05) / 8 = $0.0825 at 1K, (2 * 0.16 + 10 * 0.05) / 8 = $0.1025 at 2K.
			{"qwen-image-3.5", map[string]any{"output_image_type": "qima_output_1k", "image_count": float64(2), "input_image_count": float64(10)}, "1k", 41250},
			{"qwen-image-3.5", map[string]any{"output_image_type": "qima_output_2k", "image_count": float64(2), "input_image_count": float64(10)}, "2k", 51250},
			{"z-image-turbo", map[string]any{"prompt_extend": false, "image_count": float64(2)}, "standard", 12500},
			{"z-image-turbo", map[string]any{"prompt_extend": true, "image_count": float64(2)}, "prompt_extend", 25000},
			{"wan2.6-i2v-flash", map[string]any{"audio": true, "resolution": "1080P", "seconds": float64(5)}, "1080p_audio", 156250},
			{"wan2.6-i2v-flash", map[string]any{"audio": false, "resolution": "720P", "seconds": float64(5)}, "720p_silent", 46875},
			// 100k input + 10k text output + 57,920 video tokens (10s of 720p), USD per 1M tokens: 1.5 / 9 / 12 (1.2) or 17.5 (1.1).
			{"gemini-omni-1.2-flash", map[string]any{"input_tokens": float64(100000), "output_tokens": float64(10000), "video_tokens": float64(57920)}, "base", 467520},
			{"gemini-omni-1.1-flash-preview", map[string]any{"input_tokens": float64(100000), "output_tokens": float64(10000), "video_tokens": float64(57920)}, "base", 626800},
			{"gemini-omni-1.1-flash", map[string]any{"input_tokens": float64(100000), "output_tokens": float64(10000), "video_tokens": float64(57920)}, "base", 467520},
			// wan3.0-video at the current 7折 price: 5s of 1080P = 5 * 0.84 RMB / 8 = $0.525.
			{"wan3.0-video", map[string]any{"resolution": "1080P", "seconds": float64(5)}, "1080p", 262500},
			{"wan2.2-i2v-flash", map[string]any{"resolution": "1080P", "seconds": float64(5)}, "1080p", 150000},
			{"wan2.2-s2v", map[string]any{"resolution": "480P", "seconds": float64(5)}, "480p", 156250},
			{"wanx2.1-t2v-turbo", map[string]any{"resolution": "720P", "seconds": float64(5)}, "standard", 75000},
			{"wan2.2-t2i-plus", map[string]any{"image_count": float64(2)}, "standard", 25000},
			{"doubao-seedream-5-0-pro-260628", map[string]any{"layer_decomposition": false, "images_up_to_1_5k": float64(0), "images_above_1_5k": float64(1), "input_images": float64(3)}, "standard", 41250},
			// Seedance 2.5 4K and 2.5 flash, 1M tokens: 4K 31 / 19 RMB, flash 46 / 28 RMB, divided by 8.
			{"doubao-seedance-2-5-260628", map[string]any{"resolution": "4k", "video_input": "none", "tokens": float64(1000000)}, "4k", 1937500},
			{"doubao-seedance-2-5-260628", map[string]any{"resolution": "4k", "video_input": "video", "tokens": float64(1000000)}, "4k_video", 1187500},
			{"doubao-seedance-2-5-flash-261115", map[string]any{"resolution": "720p", "video_input": "none", "tokens": float64(1000000)}, "standard", 2875000},
			{"doubao-seedance-2-5-flash-261115", map[string]any{"resolution": "720p", "video_input": "video", "tokens": float64(1000000)}, "video", 1750000},
			// Seedance 2.6 and 2.6 flash list prices, 1M tokens in RMB divided by 8.
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "720p", "video_input": "none", "tokens": float64(1000000)}, "720p", 4375000},
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "720p", "video_input": "video", "tokens": float64(1000000)}, "720p_video", 2625000},
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "1080p", "video_input": "none", "tokens": float64(1000000)}, "1080p", 4812500},
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "1080p", "video_input": "video", "tokens": float64(1000000)}, "1080p_video", 2875000},
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "4k", "video_input": "none", "tokens": float64(1000000)}, "4k", 1937500},
			{"doubao-seedance-2-6-261215", map[string]any{"resolution": "4k", "video_input": "video", "tokens": float64(1000000)}, "4k_video", 1187500},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "480p", "video_input": "none", "tokens": float64(1000000)}, "480p", 1937500},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "480p", "video_input": "video", "tokens": float64(1000000)}, "480p_video", 1187500},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "720p", "video_input": "none", "tokens": float64(1000000)}, "720p", 1750000},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "720p", "video_input": "video", "tokens": float64(1000000)}, "720p_video", 1062500},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "1080p", "video_input": "none", "tokens": float64(1000000)}, "1080p", 1562500},
			{"doubao-seedance-2-6-flash-261215", map[string]any{"resolution": "1080p", "video_input": "video", "tokens": float64(1000000)}, "1080p_video", 937500},
			{"doubao-seedream-5-0-pro-260628", map[string]any{"layer_decomposition": true, "images_up_to_1_5k": float64(4), "images_above_1_5k": float64(1), "input_images": float64(1)}, "layers", 57500},
		} {
			expr, ok := billing_setting.GetBillingExpr(tc.model)
			require.True(t, ok, tc.model)
			res, err := billingexpr.ComputeTieredQuotaWithRequest(&billingexpr.BillingSnapshot{
				ExprString:       expr,
				ExprHash:         billingexpr.ExprHashString(expr),
				GroupRatio:       1,
				QuotaPerUnit:     500000,
				TaskUsageBilling: true,
			}, billingexpr.TokenParams{}, billingexpr.RequestInput{Usage: tc.facts})
			require.NoError(t, err, tc.model)
			assert.Equal(t, tc.wantTier, res.MatchedTier, tc.model)
			assert.Equal(t, tc.wantQuota, res.ActualQuotaAfterGroup, tc.model)
		}
	})

	t.Run("glm-4.7 and glm-4.5-air short_output vs standard vs long_context", func(t *testing.T) {
		expr, ok := billing_setting.GetBillingExpr("glm-4.7")
		require.True(t, ok)
		snap := &billingexpr.BillingSnapshot{ExprString: expr, ExprHash: billingexpr.ExprHashString(expr), GroupRatio: 1, QuotaPerUnit: 500000}

		shortRes, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{P: 1000, C: 100, Len: 1000})
		require.NoError(t, err)
		assert.Equal(t, "short_output", shortRes.MatchedTier)
		assert.Equal(t, 175, shortRes.ActualQuotaAfterGroup)

		stdRes, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{P: 1000, C: 200, Len: 1000})
		require.NoError(t, err)
		assert.Equal(t, "standard", stdRes.MatchedTier)
		assert.Equal(t, 363, stdRes.ActualQuotaAfterGroup)

		longRes, err := billingexpr.ComputeTieredQuota(snap, billingexpr.TokenParams{P: 40000, C: 100, Len: 40000})
		require.NoError(t, err)
		assert.Equal(t, "long_context", longRes.MatchedTier)
		assert.Equal(t, 10100, longRes.ActualQuotaAfterGroup)
	})

	t.Run("qwen-flash and doubao-seed-2.0-pro 3-tier context boundaries", func(t *testing.T) {
		qwenExpr, ok := billing_setting.GetBillingExpr("qwen-flash")
		require.True(t, ok)
		qwenSnap := &billingexpr.BillingSnapshot{ExprString: qwenExpr, ExprHash: billingexpr.ExprHashString(qwenExpr), GroupRatio: 1, QuotaPerUnit: 500000}
		for _, tc := range []struct {
			len      float64
			wantTier string
		}{
			{128000, "standard"},
			{128001, "mid_context"},
			{256000, "mid_context"},
			{256001, "long_context"},
		} {
			res, err := billingexpr.ComputeTieredQuota(qwenSnap, billingexpr.TokenParams{P: tc.len, C: 1000, Len: tc.len})
			require.NoError(t, err)
			assert.Equal(t, tc.wantTier, res.MatchedTier)
		}

		doubaoExpr, ok := billing_setting.GetBillingExpr("doubao-seed-2.0-pro")
		require.True(t, ok)
		doubaoSnap := &billingexpr.BillingSnapshot{ExprString: doubaoExpr, ExprHash: billingexpr.ExprHashString(doubaoExpr), GroupRatio: 1, QuotaPerUnit: 500000}
		for _, tc := range []struct {
			len      float64
			wantTier string
		}{
			{32000, "standard"},
			{32001, "mid_context"},
			{128000, "mid_context"},
			{128001, "long_context"},
		} {
			res, err := billingexpr.ComputeTieredQuota(doubaoSnap, billingexpr.TokenParams{P: tc.len, C: 1000, Len: tc.len})
			require.NoError(t, err)
			assert.Equal(t, tc.wantTier, res.MatchedTier)
		}
	})

	t.Run("MiniMax models pricing and context boundaries", func(t *testing.T) {
		// 1. MiniMax-M3.1-Flash: p: $0.125, c: $0.50, cr: $0.0125
		m31Expr, ok := billing_setting.GetBillingExpr("MiniMax-M3.1-Flash")
		require.True(t, ok)
		m31Snap := &billingexpr.BillingSnapshot{ExprString: m31Expr, ExprHash: billingexpr.ExprHashString(m31Expr), GroupRatio: 1, QuotaPerUnit: 500000}
		// 100k input ($0.0125 = 6250 quota), 10k output ($0.005 = 2500 quota), 50k cached ($0.000625 = 312.5 -> 313 quota)
		// Total cost: 0.125 * 0.1 + 0.5 * 0.01 + 0.0125 * 0.05 = 0.0125 + 0.005 + 0.000625 = $0.018125 -> Quota = 9062.5 -> 9063
		m31Res, err := billingexpr.ComputeTieredQuota(m31Snap, billingexpr.TokenParams{P: 100000, C: 10000, CR: 50000, Len: 100000})
		require.NoError(t, err)
		assert.Equal(t, "base", m31Res.MatchedTier)
		assert.Equal(t, 9063, m31Res.ActualQuotaAfterGroup)

		// 2. MiniMax-M3: <=512k standard (p 0.2625, c 1.05, cr 0.0525); >512k long_context (p 0.525, c 2.1, cr 0.105)
		m3Expr, ok := billing_setting.GetBillingExpr("MiniMax-M3")
		require.True(t, ok)
		m3Snap := &billingexpr.BillingSnapshot{ExprString: m3Expr, ExprHash: billingexpr.ExprHashString(m3Expr), GroupRatio: 1, QuotaPerUnit: 500000}
		stdRes, err := billingexpr.ComputeTieredQuota(m3Snap, billingexpr.TokenParams{P: 512000, C: 1000, Len: 512000})
		require.NoError(t, err)
		assert.Equal(t, "standard", stdRes.MatchedTier)

		longRes, err := billingexpr.ComputeTieredQuota(m3Snap, billingexpr.TokenParams{P: 512001, C: 1000, Len: 512001})
		require.NoError(t, err)
		assert.Equal(t, "long_context", longRes.MatchedTier)

		// 3. image-01: fixed 0.003125 USD/image = 1562.5 quota/image
		imageExpr, ok := billing_setting.GetBillingExpr("image-01")
		require.True(t, ok)
		count := 2
		cost, _, err := billingexpr.RunExprWithRequest(imageExpr, billingexpr.TokenParams{}, billingexpr.RequestInput{ImageCount: &count})
		require.NoError(t, err)
		assert.Equal(t, 6250.0, cost) // 2 images * $0.003125, in expression cost units (USD * 1e6)

		// 4. MiniMax-H3 video task: 2K vs 768P with input media
		h3Expr, ok := billing_setting.GetBillingExpr("MiniMax-H3")
		require.True(t, ok)
		h3Snap := &billingexpr.BillingSnapshot{
			ExprString:       h3Expr,
			ExprHash:         billingexpr.ExprHashString(h3Expr),
			GroupRatio:       1,
			QuotaPerUnit:     500000,
			TaskUsageBilling: true,
		}
		// 2K 5s with 7 images (all billable @ $0.025 = $0.175, no free quota) and 10s input video (@ $0.10/s = $1.00)
		// 5s output * $0.10/s = $0.50. Total = $1.675 -> Quota = 1.675 * 500000 = 837500
		h3Res, err := billingexpr.ComputeTieredQuotaWithRequest(h3Snap, billingexpr.TokenParams{}, billingexpr.RequestInput{
			Usage: map[string]any{
				"resolution":          "2K",
				"seconds":             float64(5),
				"input_images":        float64(7),
				"input_video_seconds": float64(10),
			},
		})
		require.NoError(t, err)
		assert.Equal(t, "2k", h3Res.MatchedTier)
		assert.Equal(t, 837500, h3Res.ActualQuotaAfterGroup)
	})
}
