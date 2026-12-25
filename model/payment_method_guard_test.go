package model

import (
	"math"
	"strconv"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func insertUserForPaymentGuardTest(t *testing.T, id int, quota int) *User {
	t.Helper()
	user := &User{
		Id:       id,
		Username: "payment_guard_user",
		Status:   common.UserStatusEnabled,
		Quota:    quota,
	}
	require.NoError(t, DB.Create(user).Error)
	return user
}

func insertSubscriptionPlanForPaymentGuardTest(t *testing.T, id int) *SubscriptionPlan {
	t.Helper()
	plan := &SubscriptionPlan{
		Id:            id,
		Title:         "Guard Plan",
		PriceAmount:   9.99,
		Currency:      "USD",
		DurationUnit:  SubscriptionDurationMonth,
		DurationValue: 1,
		Enabled:       true,
		TotalAmount:   1000,
	}
	require.NoError(t, DB.Create(plan).Error)
	return plan
}

func insertSubscriptionOrderForPaymentGuardTest(t *testing.T, tradeNo string, userID int, planID int, paymentProvider string) {
	t.Helper()
	order := &SubscriptionOrder{
		UserId:          userID,
		PlanId:          planID,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentProvider,
		PaymentProvider: paymentProvider,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, order.Insert())
}

func insertTopUpForPaymentGuardTest(t *testing.T, tradeNo string, userID int, paymentProvider string) {
	t.Helper()
	topUp := &TopUp{
		UserId:          userID,
		Amount:          2,
		Money:           9.99,
		TradeNo:         tradeNo,
		PaymentMethod:   paymentProvider,
		PaymentProvider: paymentProvider,
		Status:          common.TopUpStatusPending,
		CreateTime:      time.Now().Unix(),
	}
	require.NoError(t, topUp.Insert())
}

func getTopUpStatusForPaymentGuardTest(t *testing.T, tradeNo string) string {
	t.Helper()
	topUp := GetTopUpByTradeNo(tradeNo)
	require.NotNil(t, topUp)
	return topUp.Status
}

func countUserSubscriptionsForPaymentGuardTest(t *testing.T, userID int) int64 {
	t.Helper()
	var count int64
	require.NoError(t, DB.Model(&UserSubscription{}).Where("user_id = ?", userID).Count(&count).Error)
	return count
}

func getUserQuotaForPaymentGuardTest(t *testing.T, userID int) int {
	t.Helper()
	var user User
	require.NoError(t, DB.Select("quota").Where("id = ?", userID).First(&user).Error)
	return user.Quota
}

func TestRechargeWaffoPancake_RejectsMismatchedPaymentMethod(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 101, 0)
	insertTopUpForPaymentGuardTest(t, "waffo-pancake-guard", 101, PaymentProviderStripe)

	err := RechargeWaffoPancake("waffo-pancake-guard")
	require.Error(t, err)

	topUp := GetTopUpByTradeNo("waffo-pancake-guard")
	require.NotNil(t, topUp)
	assert.Equal(t, common.TopUpStatusPending, topUp.Status)
	assert.Equal(t, 0, getUserQuotaForPaymentGuardTest(t, 101))
}

func TestUpdatePendingTopUpStatus_RejectsMismatchedPaymentProvider(t *testing.T) {
	testCases := []struct {
		name                    string
		tradeNo                 string
		storedPaymentProvider   string
		expectedPaymentProvider string
		targetStatus            string
	}{
		{
			name:                    "stripe expire",
			tradeNo:                 "stripe-expire-guard",
			storedPaymentProvider:   PaymentProviderCreem,
			expectedPaymentProvider: PaymentProviderStripe,
			targetStatus:            common.TopUpStatusExpired,
		},
		{
			name:                    "waffo failed",
			tradeNo:                 "waffo-failed-guard",
			storedPaymentProvider:   PaymentProviderStripe,
			expectedPaymentProvider: PaymentProviderWaffo,
			targetStatus:            common.TopUpStatusFailed,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			insertUserForPaymentGuardTest(t, 150, 0)
			insertTopUpForPaymentGuardTest(t, tc.tradeNo, 150, tc.storedPaymentProvider)

			err := UpdatePendingTopUpStatus(tc.tradeNo, tc.expectedPaymentProvider, tc.targetStatus)
			require.ErrorIs(t, err, ErrPaymentMethodMismatch)
			assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, tc.tradeNo))
		})
	}
}

func TestCompleteSubscriptionOrder_RejectsMismatchedPaymentProvider(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 202, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 301)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-guard-order", 202, plan.Id, PaymentProviderStripe)

	err := CompleteSubscriptionOrder("sub-guard-order", `{"provider":"epay"}`, PaymentProviderEpay, "alipay")
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-guard-order")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
	assert.Zero(t, countUserSubscriptionsForPaymentGuardTest(t, 202))

	topUp := GetTopUpByTradeNo("sub-guard-order")
	assert.Nil(t, topUp)
}

func TestExpireSubscriptionOrder_RejectsMismatchedPaymentProvider(t *testing.T) {
	truncateTables(t)

	insertUserForPaymentGuardTest(t, 303, 0)
	plan := insertSubscriptionPlanForPaymentGuardTest(t, 401)
	insertSubscriptionOrderForPaymentGuardTest(t, "sub-expire-guard", 303, plan.Id, PaymentProviderStripe)

	err := ExpireSubscriptionOrder("sub-expire-guard", PaymentProviderCreem)
	require.ErrorIs(t, err, ErrPaymentMethodMismatch)

	order := GetSubscriptionOrderByTradeNo("sub-expire-guard")
	require.NotNil(t, order)
	assert.Equal(t, common.TopUpStatusPending, order.Status)
}

func createEpayTestOrder(t *testing.T, userId int, tradeNo string, provider string, status string) TopUp {
	t.Helper()
	topUp := TopUp{
		UserId:          userId,
		Amount:          2,
		Money:           10.0,
		TradeNo:         tradeNo,
		PaymentMethod:   "alipay",
		PaymentProvider: provider,
		CreateTime:      common.GetTimestamp(),
		Status:          status,
	}
	require.NoError(t, DB.Create(&topUp).Error)
	return topUp
}

func TestRechargeEpayCreditsQuotaExactlyOnce(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 501, 0)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTONCE", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	reloaded := GetTopUpByTradeNo(order.TradeNo)
	require.NotNil(t, reloaded)
	assert.Equal(t, common.TopUpStatusSuccess, reloaded.Status)
	assert.NotZero(t, reloaded.CompleteTime)

	alreadyDone, err = RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, alreadyDone)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeEpayKeepsRedisAndDatabaseCreditInSync(t *testing.T) {
	truncateTables(t)
	useUserCacheMiniRedis(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 5
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 502, 7)
	require.NoError(t, populateUserCache(*user))
	order := createEpayTestOrder(t, user.Id, "EPAYTESTREDISSYNC", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)
	assert.Equal(t, 17, getUserQuotaForPaymentGuardTest(t, user.Id))
	cached, err := cacheGetUserBase(user.Id)
	require.NoError(t, err)
	assert.Equal(t, 17, cached.Quota)

	alreadyDone, err = RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.NoError(t, err)
	assert.True(t, alreadyDone)
	cached, err = cacheGetUserBase(user.Id)
	require.NoError(t, err)
	assert.Equal(t, 17, cached.Quota)
}

func TestRechargeEpayUpdatesPaymentMethodToActual(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 503, 0)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTMETHOD", PaymentProviderEpay, common.TopUpStatusPending)

	alreadyDone, err := RechargeEpay(order.TradeNo, "wxpay", "127.0.0.1")
	require.NoError(t, err)
	assert.False(t, alreadyDone)

	reloaded := GetTopUpByTradeNo(order.TradeNo)
	require.NotNil(t, reloaded)
	assert.Equal(t, "wxpay", reloaded.PaymentMethod)
	assert.Equal(t, 2*500000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

func TestRechargeEpayRejectsForeignAndNonPendingOrders(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 504, 7)

	t.Run("order from another payment provider", func(t *testing.T) {
		order := createEpayTestOrder(t, user.Id, "EPAYTESTSTRIPE", PaymentProviderStripe, common.TopUpStatusPending)
		_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrPaymentMethodMismatch)
		assert.Equal(t, 7, getUserQuotaForPaymentGuardTest(t, user.Id))
	})

	t.Run("order that is not pending", func(t *testing.T) {
		order := createEpayTestOrder(t, user.Id, "EPAYTESTEXPIRED", PaymentProviderEpay, common.TopUpStatusExpired)
		_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrTopUpStatusInvalid)
		assert.Equal(t, 7, getUserQuotaForPaymentGuardTest(t, user.Id))
	})

	t.Run("missing order", func(t *testing.T) {
		_, err := RechargeEpay("EPAYTESTMISSING", "alipay", "127.0.0.1")
		assert.ErrorIs(t, err, ErrTopUpNotFound)
	})
}

func TestRechargeEpayRejectsQuotaOverflowBeforeCompletingOrder(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = float64(common.MaxWalletQuota + 1)
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 505, 3)
	order := createEpayTestOrder(t, user.Id, "EPAYTESTOVERFLOW", PaymentProviderEpay, common.TopUpStatusPending)

	_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
	require.Error(t, err)
	assert.Equal(t, 3, getUserQuotaForPaymentGuardTest(t, user.Id))
	assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, order.TradeNo))
}

func TestRechargeEpayEnforcesFinalWalletQuotaLimit(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	testCases := []struct {
		name         string
		currentQuota int
		wantErr      bool
		wantQuota    int
		wantStatus   string
	}{
		{
			name:         "allows exact highest representable wallet balance",
			currentQuota: common.MaxWalletQuota - 1_000_000,
			wantQuota:    common.MaxWalletQuota,
			wantStatus:   common.TopUpStatusSuccess,
		},
		{
			name:         "rejects balance above wallet quota domain",
			currentQuota: common.MaxWalletQuota - 999_999,
			wantErr:      true,
			wantQuota:    common.MaxWalletQuota - 999_999,
			wantStatus:   common.TopUpStatusPending,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			user := insertUserForPaymentGuardTest(t, 506, tc.currentQuota)
			order := createEpayTestOrder(t, user.Id, "EPAYTESTWALLETLIMIT", PaymentProviderEpay, common.TopUpStatusPending)

			_, err := RechargeEpay(order.TradeNo, "alipay", "127.0.0.1")
			if tc.wantErr {
				require.ErrorIs(t, err, ErrTopUpQuotaLimitExceeded)
			} else {
				require.NoError(t, err)
			}
			assert.Equal(t, tc.wantQuota, getUserQuotaForPaymentGuardTest(t, user.Id))
			assert.Equal(t, tc.wantStatus, getTopUpStatusForPaymentGuardTest(t, order.TradeNo))
		})
	}
}

// Manual completion must credit the same quota as the provider callback for
// each order shape, including orders created before PaymentProvider existed.
func TestManualCompleteTopUpCreditsProviderQuota(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	const quotaPerUnit = 500000.0
	testCases := []struct {
		name            string
		tradeNo         string
		paymentProvider string
		paymentMethod   string
		// [LLM Hub BEGIN: 充值金额浮点适配] -- LLM Hub
		// 原上游代码:
		// amount          int64
		amount float64
		// [LLM Hub END: 充值金额浮点适配] -- LLM Hub
		money        float64
		quotaPerUnit float64
		wantQuota    int
		wantErr      error
	}{
		{name: "creem amount is raw quota", tradeNo: "ref_creem", paymentProvider: PaymentProviderCreem, paymentMethod: PaymentMethodCreem, amount: 500000, money: 9.99, quotaPerUnit: quotaPerUnit, wantQuota: 500000},
		{name: "legacy creem amount is raw quota", tradeNo: "ref_legacy_creem", paymentMethod: PaymentMethodCreem, amount: 500000, money: 9.99, quotaPerUnit: quotaPerUnit, wantQuota: 500000},
		{name: "stripe uses money", tradeNo: "ref_stripe", paymentProvider: PaymentProviderStripe, paymentMethod: PaymentMethodStripe, amount: 2, money: 3.5, quotaPerUnit: quotaPerUnit, wantQuota: 1750000},
		{name: "legacy stripe uses money", tradeNo: "ref_legacy_stripe", paymentMethod: PaymentMethodStripe, amount: 2, money: 3.5, quotaPerUnit: quotaPerUnit, wantQuota: 1750000},
		{name: "epay uses amount units", tradeNo: "USR1NOepay", paymentProvider: PaymentProviderEpay, paymentMethod: "alipay", amount: 2, money: 14, quotaPerUnit: quotaPerUnit, wantQuota: 1000000},
		{name: "waffo uses amount units", tradeNo: "WAFFO1", paymentProvider: PaymentProviderWaffo, paymentMethod: PaymentMethodWaffo, amount: 3, money: 3, quotaPerUnit: quotaPerUnit, wantQuota: 1500000},
		{name: "legacy epay with stripe method uses amount units", tradeNo: "USR1NOstripe", paymentMethod: PaymentMethodStripe, amount: 2, money: 14, quotaPerUnit: quotaPerUnit, wantQuota: 1000000},
		{name: "legacy epay with creem method uses amount units", tradeNo: "USR1NOcreem", paymentMethod: PaymentMethodCreem, amount: 2, money: 14, quotaPerUnit: quotaPerUnit, wantQuota: 1000000},
		{name: "ambiguous legacy ref order fails closed", tradeNo: "ref_ambiguous", amount: 500000, money: 9.99, quotaPerUnit: quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "zero creem quota", tradeNo: "ref_zero", paymentProvider: PaymentProviderCreem, paymentMethod: PaymentMethodCreem, amount: 0, money: 9.99, quotaPerUnit: quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "negative epay amount", tradeNo: "USR1NOnegative", paymentProvider: PaymentProviderEpay, paymentMethod: "alipay", amount: -1, money: 7, quotaPerUnit: quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "oversized creem quota", tradeNo: "ref_oversized", paymentProvider: PaymentProviderCreem, paymentMethod: PaymentMethodCreem, amount: common.MaxWalletQuota + 1, money: 9.99, quotaPerUnit: quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "negative stripe money with negative quota per unit", tradeNo: "ref_negative", paymentProvider: PaymentProviderStripe, paymentMethod: PaymentMethodStripe, amount: 2, money: -3.5, quotaPerUnit: -quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "negative epay amount with negative quota per unit", tradeNo: "USR1NOdoubleneg", paymentProvider: PaymentProviderEpay, paymentMethod: "alipay", amount: -2, money: 14, quotaPerUnit: -quotaPerUnit, wantErr: ErrInvalidTopUpQuota},
		{name: "stripe with NaN quota per unit", tradeNo: "ref_nan_qpu", paymentProvider: PaymentProviderStripe, paymentMethod: PaymentMethodStripe, amount: 2, money: 3.5, quotaPerUnit: math.NaN(), wantErr: ErrInvalidTopUpQuota},
		{name: "epay with infinite quota per unit", tradeNo: "USR1NOinf", paymentProvider: PaymentProviderEpay, paymentMethod: "alipay", amount: 2, money: 14, quotaPerUnit: math.Inf(1), wantErr: ErrInvalidTopUpQuota},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			truncateTables(t)
			common.QuotaPerUnit = tc.quotaPerUnit
			user := insertUserForPaymentGuardTest(t, 601, 5)
			topUp := &TopUp{
				UserId:          user.Id,
				Amount:          tc.amount,
				Money:           tc.money,
				TradeNo:         tc.tradeNo,
				PaymentMethod:   tc.paymentMethod,
				PaymentProvider: tc.paymentProvider,
				CreateTime:      common.GetTimestamp(),
				Status:          common.TopUpStatusPending,
			}
			require.NoError(t, topUp.Insert())

			err := ManualCompleteTopUp(topUp.TradeNo, "127.0.0.1")
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				assert.Equal(t, 5, getUserQuotaForPaymentGuardTest(t, user.Id))
				assert.Equal(t, common.TopUpStatusPending, getTopUpStatusForPaymentGuardTest(t, topUp.TradeNo))
				return
			}
			require.NoError(t, err)
			assert.Equal(t, 5+tc.wantQuota, getUserQuotaForPaymentGuardTest(t, user.Id))
			assert.Equal(t, common.TopUpStatusSuccess, getTopUpStatusForPaymentGuardTest(t, topUp.TradeNo))
		})
	}
}

// Non-finite Money cannot round-trip through every database, so it is checked
// on the order value directly. decimal.NewFromFloat panics on these inputs.
func TestTopUpCreditedQuotaRejectsNonFiniteStripeMoney(t *testing.T) {
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	for _, money := range []float64{math.NaN(), math.Inf(1), math.Inf(-1)} {
		topUp := &TopUp{TradeNo: "ref_nonfinite", PaymentProvider: PaymentProviderStripe, PaymentMethod: PaymentMethodStripe, Money: money}
		require.NotPanics(t, func() {
			quota, err := topUp.creditedQuota()
			assert.ErrorIs(t, err, ErrInvalidTopUpQuota)
			assert.Zero(t, quota)
		})
	}
}

func TestRechargeCreemAndManualCompletionCreditSameQuota(t *testing.T) {
	truncateTables(t)

	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	user := insertUserForPaymentGuardTest(t, 602, 0)
	for _, tradeNo := range []string{"CREEMCALLBACK", "CREEMMANUAL"} {
		topUp := &TopUp{
			UserId:          user.Id,
			Amount:          500000,
			Money:           9.99,
			TradeNo:         tradeNo,
			PaymentMethod:   PaymentMethodCreem,
			PaymentProvider: PaymentProviderCreem,
			CreateTime:      common.GetTimestamp(),
			Status:          common.TopUpStatusPending,
		}
		require.NoError(t, topUp.Insert())
	}

	require.NoError(t, RechargeCreem("CREEMCALLBACK", "", "", "127.0.0.1"))
	assert.Equal(t, 500000, getUserQuotaForPaymentGuardTest(t, user.Id))

	require.NoError(t, ManualCompleteTopUp("CREEMMANUAL", "127.0.0.1"))
	assert.Equal(t, 1000000, getUserQuotaForPaymentGuardTest(t, user.Id))
}

// [LLM Hub BEGIN: Creem 美元与历史点数订单入账] -- LLM Hub
// Creem orders store the credited amount in USD; orders created before that
// change stored raw quota points in the same column. Neither may be credited in
// the other unit, whatever the order size.
func TestRechargeCreemCreditsUSDAndLegacyPointOrders(t *testing.T) {
	truncateTables(t)
	oldQuotaPerUnit := common.QuotaPerUnit
	common.QuotaPerUnit = 500000
	t.Cleanup(func() { common.QuotaPerUnit = oldQuotaPerUnit })

	for i, tc := range []struct {
		name          string
		amount, money float64
		want          int
	}{
		{"USD order", 1, 1, 500000},
		{"USD order paid in another currency", 10, 72, 5000000},
		{"USD order above 100000", 150000, 150000, 75000000000},
		{"legacy points order of a cheap product", 50000, 0.1, 50000},
		{"legacy points order at the old threshold", 100000, 0.2, 100000},
		{"legacy points order", 500000, 1, 500000},
	} {
		t.Run(tc.name, func(t *testing.T) {
			userID := 900 + i
			require.NoError(t, DB.Create(&User{Id: userID, Username: "creem_user_" + strconv.Itoa(i), Status: common.UserStatusEnabled, AffCode: "creem" + strconv.Itoa(i)}).Error)
			tradeNo := "CREEMTEST" + strconv.Itoa(i)
			require.NoError(t, DB.Create(&TopUp{UserId: userID, Amount: tc.amount, Money: tc.money, TradeNo: tradeNo,
				PaymentMethod: PaymentMethodCreem, PaymentProvider: PaymentProviderCreem,
				CreateTime: time.Now().Unix(), Status: common.TopUpStatusPending}).Error)

			require.NoError(t, RechargeCreem(tradeNo, "", "", "127.0.0.1"))
			assert.Equal(t, tc.want, getUserQuotaForPaymentGuardTest(t, userID))
		})
	}
}

// [LLM Hub END: Creem 美元与历史点数订单入账] -- LLM Hub
