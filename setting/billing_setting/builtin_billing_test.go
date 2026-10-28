package billing_setting_test

import (
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/controller"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/pkg/billingexpr"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/billing_setting"
	"github.com/QuantumNous/new-api/setting/config"
	"github.com/QuantumNous/new-api/setting/ratio_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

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

	t.Run("claude-opus-5-5", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("claude-opus-5-5"))
		expr, ok := billing_setting.GetBillingExpr("claude-opus-5-5")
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

	t.Run("claude-sonnet-5-5", func(t *testing.T) {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("claude-sonnet-5-5"))
		expr, ok := billing_setting.GetBillingExpr("claude-sonnet-5-5")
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

	assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode("gemini-4-argon"))
	expr, ok := billing_setting.GetBillingExpr("gemini-4-argon")
	require.True(t, ok)

	for _, tc := range []struct {
		name                  string
		input, output, cached int
		wantQuota             int
		wantTier              string
	}{
		{"pure text without cache", 1000, 100, 0, 1500, "base"},
		{"with implicit context cache", 1000, 100, 200, 1310, "base"},
		{"large context with cache", 100000, 2000, 50000, 62500, "base"},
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

// DeepSeek prices are peak/off-peak expressions in USD per 1M tokens; peak is
// twice off-peak. The same usage settles to the same quota from a Chat,
// Responses or Anthropic response, and the Search/Fetch routing names cost
// $0.75 per 1,000 requests with no token price. Which tier runs depends on the clock; both are pinned here.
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
	quota := func(expression string, usage *dto.Usage) billingexpr.TieredResult {
		params := service.BuildTieredTokenParams(usage, usage.UsageSemantic == "anthropic", billingexpr.UsedVars(expression))
		result, err := billingexpr.ComputeTieredQuota(&billingexpr.BillingSnapshot{
			ExprString: expression, ExprHash: billingexpr.ExprHashString(expression), GroupRatio: 1, QuotaPerUnit: 500000,
		}, params)
		require.NoError(t, err)
		return result
	}
	for model, want := range map[string]map[string]int{
		// flash: 1000*0.15 + 2000*0.003 + 500*0.6 = $0.000456 off-peak.
		"deepseek-flash":               {"off_peak": 228, "peak": 456},
		"deepseek-v4-flash":            {"off_peak": 228, "peak": 456},
		"deepseek-v4-flash-vision-exp": {"off_peak": 228, "peak": 456},
		// pro: 1000*0.66 + 2000*0.022 + 500*1.98 = $0.001694 off-peak.
		"deepseek-v4-pro": {"off_peak": 847, "peak": 1694},
	} {
		t.Run(model, func(t *testing.T) {
			assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(model))
			expression, ok := billing_setting.GetBillingExpr(model)
			require.True(t, ok)
			for name, usage := range map[string]*dto.Usage{"chat": chat, "responses": responses, "anthropic": anthropic} {
				result := quota(expression, usage)
				require.Contains(t, want, result.MatchedTier, name)
				assert.Equal(t, want[result.MatchedTier], result.ActualQuotaAfterGroup, name)
			}
		})
	}
	for _, model := range []string{"deepseek-search", "deepseek-fetch"} {
		expression, ok := billing_setting.GetBillingExpr(model)
		require.True(t, ok, model)
		result := quota(expression, &dto.Usage{})
		assert.Equal(t, billingexpr.BillingUnitRequest, result.BillingUnit, model)
		assert.Equal(t, 375, result.ActualQuotaAfterGroup, model)
	}
}

func TestNewBuiltinBillingExpressions(t *testing.T) {
	for _, modelName := range []string{
		"kimi-k3", "kimi-k2.7-code", "kimi-k2.6",
		"qwen-max", "qwen-flash", "qwen-long", "qwen3.8-max", "qwen3.8-flash", "qwen3.8-omni-flash", "qwen3.7-max",
		"qwen3.7-plus", "qwen3.7-flash", "qwen3.6-plus", "qwen3.6-flash", "qwen3.5-plus", "qwen3.5-flash",
		"doubao-seed-evolving", "doubao-seed-2.1-pro", "doubao-seed-2.1-lite", "doubao-seed-2.0-pro", "doubao-seed-2.0-lite", "doubao-seed-2.0-mini", "doubao-seed-2.0-code", "doubao-seed-character", "doubao-seed-translation",
		"glm-5.3", "glm-5.3-flashx-legal", "glm-5.1", "glm-4.7", "glm-4.5-air", "glm-5v-turbo", "glm-4.6v", "glm-4.6v-flashx", "glm-4.5v", "glm-4v-plus-0111", "glm-4.1v-thinking-flashx", "embedding-3", "embedding-2",
		"grok-4.6", "grok-4.5", "grok-4.3", "grok-4.20-0309-reasoning", "grok-4.20-multi-agent-0309", "grok-build-0.1", "grok-4-fast-reasoning",
		"claude-mythos-5-1", "claude-mythos-5", "claude-sonnet-4-6", "claude-sonnet-4.6", "claude-sonnet-4-5", "claude-sonnet-4.5", "claude-opus-4-5", "claude-opus-4.5", "claude-opus-4.6", "claude-opus-4.7", "claude-opus-4.8", "claude-sonnet-5", "claude-sonnet-5.5", "claude-haiku-4.5",
		"gemini-2.5-pro", "gemini-3.8-flash", "gemini-3.6-flash", "gemini-3.5-flash-lite", "gemini-3.1-flash-lite", "gemini-3.1-pro-preview", "gemini-3.1-pro-preview-customtools", "gemini-3-flash-preview", "gemini-2.5-flash-lite", "gemini-omni-1.1-flash", "gemini-omni-flash-preview", "gemini-nano-banana-2.1", "gemini-3.1-flash-image", "gemini-3.1-flash-lite-image", "gemini-3-pro-image", "gemini-2.5-flash-image", "gemini-3.8-flash-tts", "gemini-3.8-flash-lite-tts", "gemini-3.1-flash-tts-preview", "gemini-3.5-transcribe", "gemini-3.5-transcribe-live", "gemini-3.5-live-translate-preview", "gemini-3.8-live", "gemini-3.8-live-extended-thinking", "gemini-3.1-flash-live-preview", "gemini-2.5-flash-native-audio-preview-12-2025", "gemini-embedding-2",
		"gpt-5.6-sol", "gpt-5.6-terra", "gpt-5.6-luna", "gpt-5.6-cyber", "gpt-5.5", "gpt-5.5-pro", "gpt-5.5-cyber", "gpt-5.4", "gpt-5.4-pro", "gpt-5.4-mini", "gpt-5.4-nano", "gpt-5.3-codex", "gpt-5.2", "gpt-5.2-pro", "gpt-5.1", "gpt-5-pro", "gpt-5-search-api", "gpt-rosalind-research", "gpt-rosalind-discovery", "chat-latest", "gpt-image-1.5", "chatgpt-image-latest", "gpt-image-1-mini",
	} {
		assert.Equal(t, billing_setting.BillingModeTieredExpr, billing_setting.GetBillingMode(modelName), modelName)
		expr, ok := billing_setting.GetBillingExpr(modelName)
		require.True(t, ok, modelName)
		require.NotEmpty(t, expr, modelName)

		snapshot := &billingexpr.BillingSnapshot{
			ExprString:   expr,
			ExprHash:     billingexpr.ExprHashString(expr),
			GroupRatio:   1,
			QuotaPerUnit: 500000,
		}
		params := billingexpr.TokenParams{
			P:   1000,
			C:   500,
			Len: 1000,
		}
		res, err := billingexpr.ComputeTieredQuota(snapshot, params)
		require.NoError(t, err, modelName)
		assert.Positive(t, res.ActualQuotaAfterGroup, modelName)
	}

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
}
