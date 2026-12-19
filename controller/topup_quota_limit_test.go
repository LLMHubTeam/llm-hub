package controller

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/gin-gonic/gin"
	"github.com/glebarez/sqlite"
	"github.com/shopspring/decimal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

func TestTopUpQuotaValidation(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	common.QuotaPerUnit = 500000
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
	})

	testCases := []struct {
		name        string
		displayType string
		// [LLM Hub BEGIN: 充值额度测试浮点参数适配] -- LLM Hub
		// 原上游代码:
		// amount      int64
		amount float64
		// [LLM Hub END: 充值额度测试浮点参数适配] -- LLM Hub
		wantQuota int
		wantErr   bool
	}{
		{
			name:        "currency amount below limit",
			displayType: operation_setting.QuotaDisplayTypeUSD,
			amount:      4294,
			wantQuota:   2_147_000_000,
		},
		{
			name:        "currency amount above limit",
			displayType: operation_setting.QuotaDisplayTypeUSD,
			amount:      4295,
			wantQuota:   2_147_500_000,
		},
		{
			name:        "token amount converts at QuotaPerUnit",
			displayType: operation_setting.QuotaDisplayTypeTokens,
			amount:      2_147_500_000,
			wantQuota:   2_147_500_000,
		},
		{
			name:        "token amount above legacy int32 range",
			displayType: operation_setting.QuotaDisplayTypeTokens,
			amount:      4_294_500_000,
			wantQuota:   4_294_500_000,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			operation_setting.GetGeneralSetting().QuotaDisplayType = tc.displayType
			quota, err := getTopUpQuota(tc.amount)
			if tc.wantErr {
				require.Error(t, err)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, quota)
		})
	}
}

func TestValidateTopUpQuotaReturnsMaximumAmount(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
	})

	// [LLM Hub BEGIN: 最大充值金额测试浮点计算与断言适配] -- LLM Hub
	// 原上游代码:
	// maxAmount := decimal.NewFromInt(common.MaxWalletQuota).
	// 	Div(decimal.NewFromFloat(common.QuotaPerUnit)).
	// 	Floor().IntPart()
	//
	// _, err := validateTopUpQuota(maxAmount)
	// require.NoError(t, err)
	// _, err = validateTopUpQuota(maxAmount + 1)
	// require.EqualError(t, err, fmt.Sprintf("单笔充值数量不能大于 %d", maxAmount))
	maxAmount := decimal.NewFromInt(common.MaxWalletQuota).
		Div(decimal.NewFromFloat(common.QuotaPerUnit)).
		Floor().InexactFloat64()

	_, err := validateTopUpQuota(maxAmount)
	require.NoError(t, err)
	_, err = validateTopUpQuota(maxAmount + 1)
	require.EqualError(t, err, fmt.Sprintf("Top-up amount cannot exceed %v", maxAmount))
	// [LLM Hub END: 最大充值金额测试浮点计算与断言适配] -- LLM Hub
}

func TestRequestAmountRejectsTopUpThatCannotBeSettled(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
	})

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	// [LLM Hub BEGIN: 充值上限拒绝测试浮点计算与断言适配] -- LLM Hub
	// 原上游代码:
	// maxAmount := decimal.NewFromInt(common.MaxWalletQuota).
	// 	Div(decimal.NewFromFloat(common.QuotaPerUnit)).
	// 	Floor().IntPart()
	// ctx.Request = httptest.NewRequest(
	// 	http.MethodPost,
	// 	"/api/user/amount",
	// 	strings.NewReader(fmt.Sprintf(`{"amount":%d}`, maxAmount+1)),
	// )
	// ctx.Request.Header.Set("Content-Type", "application/json")
	//
	// RequestAmount(ctx)
	//
	// assert.Equal(t, http.StatusOK, recorder.Code)
	// assert.JSONEq(t, fmt.Sprintf(`{"message":"error","data":"单笔充值数量不能大于 %d"}`, maxAmount), recorder.Body.String())
	maxAmount := decimal.NewFromInt(common.MaxWalletQuota).
		Div(decimal.NewFromFloat(common.QuotaPerUnit)).
		Floor().InexactFloat64()
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		strings.NewReader(fmt.Sprintf(`{"amount":%v}`, maxAmount+1)),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, fmt.Sprintf(`{"message":"error","data":"Top-up amount cannot exceed %v","message_key":"Top-up amount cannot exceed {{max}}","message_params":{"max":%v}}`, maxAmount, maxAmount), recorder.Body.String())
	// [LLM Hub END: 充值上限拒绝测试浮点计算与断言适配] -- LLM Hub
}

func TestRequestAmountRejectsTopUpThatWouldOverflowWallet(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	oldDB := model.DB
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}))
	model.DB = db
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
		model.DB = oldDB
		sqlDB, dbErr := db.DB()
		if dbErr == nil {
			require.NoError(t, sqlDB.Close())
		}
	})

	require.NoError(t, model.DB.Create(&model.User{
		Id:       42,
		Username: "topup_capacity_user",
		Quota:    common.MaxWalletQuota - 100_000,
		Status:   common.UserStatusEnabled,
	}).Error)

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 42)
	ctx.Request = httptest.NewRequest(
		http.MethodPost,
		"/api/user/amount",
		strings.NewReader(`{"amount":1}`),
	)
	ctx.Request.Header.Set("Content-Type", "application/json")

	RequestAmount(ctx)

	assert.Equal(t, http.StatusOK, recorder.Code)
	assert.JSONEq(t, `{"message":"error","data":"Top-up quota limit exceeded","message_key":"Top-up quota limit exceeded"}`, recorder.Body.String())
}

func TestValidateCreditedQuotaRejectsOverflow(t *testing.T) {
	_, err := validateCreditedQuota(decimal.NewFromInt(int64(common.MaxWalletQuota / 2)))
	require.NoError(t, err)
	_, err = validateCreditedQuota(decimal.Zero)
	require.EqualError(t, err, "Top-up quota must be greater than 0")
	_, err = validateCreditedQuota(decimal.NewFromInt(common.MaxWalletQuota + 1))
	require.EqualError(
		t,
		err,
		"Top-up quota exceeds the range the system can represent",
	)
}

func TestStripeCreditedQuotaIncludesGroupRatio(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldTopupGroupRatio := common.TopupGroupRatio2JSONString()
	common.QuotaPerUnit = 500000
	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"vip":2}`))
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		require.NoError(t, common.UpdateTopupGroupRatioByJSONString(oldTopupGroupRatio))
	})

	_, err := validateCreditedQuota(getStripeCreditedQuota(2147, "vip"))
	require.NoError(t, err)
	_, err = validateCreditedQuota(getStripeCreditedQuota(2148, "vip"))
	require.NoError(t, err)
	_, err = validateCreditedQuota(getStripeCreditedQuota(int64(common.MaxWalletQuota), "vip"))
	require.Error(t, err)

	require.NoError(t, common.UpdateTopupGroupRatioByJSONString(`{"free":0}`))
	assert.True(t, decimal.NewFromInt(500000).Equal(getStripeCreditedQuota(1, "free")))
}

// [LLM Hub BEGIN: 充值金额定价、存储与入账一致] -- LLM Hub
// top_ups.amount keeps model.TopUpAmountDecimalPlaces decimal places on MySQL
// and PostgreSQL, and the Epay callback credits the stored amount *
// QuotaPerUnit. The amount that is priced, validated and stored must therefore
// be the same rounded value. Price 8 matches a CNY site at 8 CNY per USD.
func TestTopUpAmountIsPricedStoredAndCreditedAtTheSameAmount(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	oldPrice := operation_setting.Price
	common.QuotaPerUnit = 500000
	operation_setting.Price = 8
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
		operation_setting.Price = oldPrice
	})

	testCases := []struct {
		name        string
		displayType string
		amount      float64
		wantStored  float64
		wantQuota   int
		wantPay     float64
	}{
		{name: "whole USD amount is unchanged", displayType: operation_setting.QuotaDisplayTypeUSD, amount: 10, wantStored: 10, wantQuota: 5_000_000, wantPay: 80},
		{name: "typed 15 CNY is charged exactly 15 CNY", displayType: operation_setting.QuotaDisplayTypeCNY, amount: 1.875, wantStored: 1.875, wantQuota: 937_500, wantPay: 15},
		{name: "typed 25 CNY is charged exactly 25 CNY", displayType: operation_setting.QuotaDisplayTypeCNY, amount: 3.125, wantStored: 3.125, wantQuota: 1_562_500, wantPay: 25},
		{name: "four-decimal USD from a CNY cent amount is kept", displayType: operation_setting.QuotaDisplayTypeCNY, amount: 0.1263, wantStored: 0.1263, wantQuota: 63_150, wantPay: 1.0104},
		{name: "fifth decimal rounds to four places", displayType: operation_setting.QuotaDisplayTypeUSD, amount: 10.00005, wantStored: 10.0001, wantQuota: 5_000_050, wantPay: 80.0008},
		{name: "token amount rounds to four places of USD", displayType: operation_setting.QuotaDisplayTypeTokens, amount: 1_234_567, wantStored: 2.4691, wantQuota: 1_234_550, wantPay: 19.7528},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			operation_setting.GetGeneralSetting().QuotaDisplayType = tc.displayType

			stored := topUpUSDAmount(tc.amount).InexactFloat64()
			assert.Equal(t, tc.wantStored, stored)

			validatedQuota, err := validateTopUpQuota(tc.amount)
			require.NoError(t, err)
			assert.Equal(t, tc.wantQuota, validatedQuota)

			// The Epay callback credits the stored amount (model.RechargeEpay).
			creditedQuota, err := common.WalletQuotaFromDecimalStrict(
				decimal.NewFromFloat(stored).Mul(decimal.NewFromFloat(common.QuotaPerUnit)),
			)
			require.NoError(t, err)
			assert.Equal(t, validatedQuota, creditedQuota)

			assert.InDelta(t, tc.wantPay, getPayMoney(tc.amount, "default"), 1e-9)
		})
	}
}

func TestValidateTopUpQuotaRejectsAmountThatRoundsToZero(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldDisplayType := operation_setting.GetGeneralSetting().QuotaDisplayType
	common.QuotaPerUnit = 500000
	operation_setting.GetGeneralSetting().QuotaDisplayType = operation_setting.QuotaDisplayTypeUSD
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		operation_setting.GetGeneralSetting().QuotaDisplayType = oldDisplayType
	})

	_, err := validateTopUpQuota(0.00004)
	require.EqualError(t, err, "Invalid top-up amount")
}

func TestCreemRequestPayRejectsProductQuotaThatCannotBeStoredExactly(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	oldProducts := setting.CreemProducts
	oldDB := model.DB
	common.QuotaPerUnit = 500000

	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	require.NoError(t, db.AutoMigrate(&model.User{}, &model.TopUp{}))
	model.DB = db
	t.Cleanup(func() {
		common.QuotaPerUnit = oldQuotaPerUnit
		setting.CreemProducts = oldProducts
		model.DB = oldDB
		sqlDB, dbErr := db.DB()
		if dbErr == nil {
			require.NoError(t, sqlDB.Close())
		}
	})
	require.NoError(t, model.DB.Create(&model.User{
		Id:       43,
		Username: "creem_exact_user",
		Status:   common.UserStatusEnabled,
	}).Error)
	// 1,234,567 quota is 2.469134 USD, which needs more decimal places than
	// top_ups.amount keeps.
	setting.CreemProducts = `[{"productId":"prod_odd","name":"Odd","price":3,"currency":"USD","quota":1234567}]`

	gin.SetMode(gin.TestMode)
	recorder := httptest.NewRecorder()
	ctx, _ := gin.CreateTestContext(recorder)
	ctx.Set("id", 43)
	ctx.Request = httptest.NewRequest(http.MethodPost, "/api/user/creem/pay", nil)

	(&CreemAdaptor{}).RequestPay(ctx, &CreemPayRequest{PaymentMethod: model.PaymentMethodCreem, ProductId: "prod_odd"})

	assert.JSONEq(t, `{"message":"error","data":"This product's quota cannot be recorded exactly. Please contact the administrator.","message_key":"This product's quota cannot be recorded exactly. Please contact the administrator."}`, recorder.Body.String())
	var orders int64
	require.NoError(t, model.DB.Model(&model.TopUp{}).Count(&orders).Error)
	assert.Zero(t, orders)
}

// [LLM Hub END: 充值金额定价、存储与入账一致] -- LLM Hub
