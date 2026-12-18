package service

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/constant"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/relaykit/types"
	"github.com/QuantumNous/new-api/service/authz"
	"github.com/QuantumNous/new-api/setting/system_setting"

	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/gorm"
)

// A low-balance reminder goes out once, on the charge that takes a wallet or
// subscription balance below the threshold. A balance already below it earns
// nothing more until a top-up lifts it back above the line. The site switch
// and the user's switch both turn reminders off; a user who never chose gets
// them.
func TestQuotaReminderFiresOncePerDrop(t *testing.T) {
	previousEnabled, previousThreshold := common.QuotaRemindEnabled, common.QuotaRemindThreshold
	t.Cleanup(func() {
		common.QuotaRemindEnabled, common.QuotaRemindThreshold = previousEnabled, previousThreshold
	})
	common.QuotaRemindThreshold = 1000
	on, off := true, false
	// changes move the balance from start: negative ones are charges, which
	// may remind; positive ones are top-ups. want holds one entry per charge.
	for _, tc := range []struct {
		name        string
		siteEnabled bool
		setting     dto.UserSetting
		start       int64
		changes     []int64
		want        []bool
	}{
		{
			name:        "never chosen: one reminder per drop, again after a top-up",
			siteEnabled: true,
			start:       1500,
			changes:     []int64{-400, -200, -300, +1500, -1200},
			want:        []bool{false, true, false, true},
		},
		{
			name:        "switched on with its own threshold",
			siteEnabled: true,
			setting:     dto.UserSetting{QuotaWarningEnabled: &on, QuotaWarningThreshold: 5000},
			start:       6000,
			changes:     []int64{-500, -600, -2000},
			want:        []bool{false, true, false},
		},
		{
			name:        "a charge that lands exactly on the threshold does not remind",
			siteEnabled: true,
			start:       1200,
			changes:     []int64{-200, -1},
			want:        []bool{false, true},
		},
		{
			name:        "user switched off",
			siteEnabled: true,
			setting:     dto.UserSetting{QuotaWarningEnabled: &off},
			start:       1500,
			changes:     []int64{-600},
			want:        []bool{false},
		},
		{
			name:    "site switched off",
			setting: dto.UserSetting{QuotaWarningEnabled: &on},
			start:   1500,
			changes: []int64{-600},
			want:    []bool{false},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			common.QuotaRemindEnabled = tc.siteEnabled
			got := make([]bool, 0, len(tc.want))
			balance := tc.start
			for _, change := range tc.changes {
				if change < 0 {
					got = append(got, quotaReminderDue(tc.setting, balance, balance+change))
				}
				balance += change
			}
			assert.Equal(t, tc.want, got)
		})
	}
}

// Channel notices go to every enabled administrator whose channel switch is
// on, in that administrator's saved language. Until an administrator chooses,
// root receives them and other administrators do not; other users never do.
func TestChannelNoticesFollowEachAdministratorsSwitch(t *testing.T) {
	previousDB := model.DB
	previousCache, previousRedis := common.MemoryCacheEnabled, common.RedisEnabled
	previousNotifyLimit := constant.NotifyLimitCount
	previousClient, previousWorker := httpClient, system_setting.WorkerUrl
	fetch := system_setting.GetFetchSetting()
	previousFetch := *fetch
	t.Cleanup(func() {
		model.DB = previousDB
		common.MemoryCacheEnabled, common.RedisEnabled = previousCache, previousRedis
		constant.NotifyLimitCount = previousNotifyLimit
		httpClient, system_setting.WorkerUrl = previousClient, previousWorker
		*fetch = previousFetch
	})
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, database.AutoMigrate(&model.Channel{}, &model.Ability{}, &model.User{}))
	model.DB = database
	common.MemoryCacheEnabled, common.RedisEnabled = false, false
	constant.NotifyLimitCount = 100

	var mutex sync.Mutex
	received := map[string][]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload WebhookPayload
		if err := common.DecodeJson(r.Body, &payload); err == nil {
			mutex.Lock()
			recipient := strings.TrimPrefix(r.URL.Path, "/")
			received[recipient] = append(received[recipient], payload.Type+" "+payload.Title)
			mutex.Unlock()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	httpClient, system_setting.WorkerUrl = server.Client(), ""
	fetch.EnableSSRFProtection = false

	on, off := true, false
	for _, user := range []struct {
		name     string
		role     int
		status   int
		receives *bool
		language string
	}{
		{"root-never-chose", common.RoleRootUser, common.UserStatusEnabled, nil, ""},
		{"root-turned-off", common.RoleRootUser, common.UserStatusEnabled, &off, ""},
		{"admin-never-chose", common.RoleAdminUser, common.UserStatusEnabled, nil, ""},
		{"admin-turned-on", common.RoleAdminUser, common.UserStatusEnabled, &on, "zhCN"},
		{"disabled-admin-turned-on", common.RoleAdminUser, common.UserStatusDisabled, &on, ""},
		{"user-with-switch-stored-on", common.RoleCommonUser, common.UserStatusEnabled, &on, ""},
	} {
		setting, err := common.Marshal(dto.UserSetting{
			NotifyType:           dto.NotifyTypeWebhook,
			WebhookUrl:           server.URL + "/" + user.name,
			ChannelNotifyEnabled: user.receives,
			Language:             user.language,
		})
		require.NoError(t, err)
		require.NoError(t, database.Create(&model.User{Username: user.name, Role: user.role, Status: user.status, Setting: string(setting), AffCode: user.name}).Error)
	}
	channel := &model.Channel{Name: "notice-review", Key: "fixture-key", Type: 1, Status: common.ChannelStatusEnabled, Group: "default", Models: "test-model"}
	require.NoError(t, channel.Insert())

	DisableChannel(types.ChannelError{ChannelId: channel.Id, ChannelName: channel.Name, AutoBan: true}, "upstream failed")
	EnableChannel(channel.Id, "", channel.Name)
	NotifyChannelWatchers(dto.NotifyTypeChannelTest, func(lang string) (string, string) {
		return i18n.Translate(lang, i18n.MsgChannelTestCompletedSubject), i18n.Translate(lang, i18n.MsgChannelTestCompletedContent)
	})

	disabledType := formatNotifyType(channel.Id, common.ChannelStatusAutoDisabled)
	enabledType := formatNotifyType(channel.Id, common.ChannelStatusEnabled)
	assert.Equal(t, map[string][]string{
		"root-never-chose": {
			fmt.Sprintf(`%s Channel "notice-review" (#%d) has been disabled`, disabledType, channel.Id),
			fmt.Sprintf(`%s Channel "notice-review" (#%d) has been enabled`, enabledType, channel.Id),
			"channel_test Channel test completed",
		},
		"admin-turned-on": {
			fmt.Sprintf("%s 通道「notice-review」（#%d）已被禁用", disabledType, channel.Id),
			fmt.Sprintf("%s 通道「notice-review」（#%d）已被启用", enabledType, channel.Id),
			"channel_test 通道测试完成",
		},
	}, received)
}

// [LLM Hub BEGIN: 发票通知]

// Review notices go to enabled administrators who may handle invoices and
// whose invoice switch is on; until they choose, only root receives them.
// Result notices go to the owner of the request or title. Text that users or
// administrators typed is escaped for email and sent as is elsewhere.
func TestInvoiceNoticesReachReviewersAndOwners(t *testing.T) {
	previousDB := model.DB
	previousCache, previousRedis := common.MemoryCacheEnabled, common.RedisEnabled
	previousNotifyLimit := constant.NotifyLimitCount
	previousClient, previousWorker := httpClient, system_setting.WorkerUrl
	previousAddress, previousMaster := system_setting.ServerAddress, common.IsMasterNode
	fetch := system_setting.GetFetchSetting()
	previousFetch := *fetch
	t.Cleanup(func() {
		model.DB = previousDB
		common.MemoryCacheEnabled, common.RedisEnabled = previousCache, previousRedis
		constant.NotifyLimitCount = previousNotifyLimit
		httpClient, system_setting.WorkerUrl = previousClient, previousWorker
		system_setting.ServerAddress, common.IsMasterNode = previousAddress, previousMaster
		*fetch = previousFetch
	})
	database, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)
	sqlDB, err := database.DB()
	require.NoError(t, err)
	sqlDB.SetMaxOpenConns(1)
	t.Cleanup(func() { require.NoError(t, sqlDB.Close()) })
	require.NoError(t, database.AutoMigrate(&model.User{}, &model.Invoice{}, &model.InvoiceTitle{}, &model.CasbinRule{}, &model.AuthzRole{}))
	model.DB = database
	common.MemoryCacheEnabled, common.RedisEnabled, common.IsMasterNode = false, false, true
	constant.NotifyLimitCount = 100
	system_setting.ServerAddress = "https://hub.example/"
	require.NoError(t, authz.Init(database))

	var mutex sync.Mutex
	received := map[string][]string{}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var payload WebhookPayload
		if err := common.DecodeJson(r.Body, &payload); err == nil {
			mutex.Lock()
			recipient := strings.TrimPrefix(r.URL.Path, "/")
			received[recipient] = append(received[recipient], payload.Type+" | "+payload.Title+" | "+payload.Content)
			mutex.Unlock()
		}
		w.WriteHeader(http.StatusNoContent)
	}))
	t.Cleanup(server.Close)
	httpClient, system_setting.WorkerUrl = server.Client(), ""
	fetch.EnableSSRFProtection = false

	on, off := true, false
	users := map[string]*model.User{}
	for _, user := range []struct {
		name     string
		role     int
		status   int
		receives *bool
		language string
	}{
		{"root-never-chose", common.RoleRootUser, common.UserStatusEnabled, nil, ""},
		{"root-turned-off", common.RoleRootUser, common.UserStatusEnabled, &off, ""},
		{"admin-never-chose", common.RoleAdminUser, common.UserStatusEnabled, nil, ""},
		{"admin-turned-on", common.RoleAdminUser, common.UserStatusEnabled, &on, "zhCN"},
		{"admin-turned-on-without-permission", common.RoleAdminUser, common.UserStatusEnabled, &on, ""},
		{"disabled-admin-turned-on", common.RoleAdminUser, common.UserStatusDisabled, &on, ""},
		{"owner", common.RoleCommonUser, common.UserStatusEnabled, &on, ""},
	} {
		setting, err := common.Marshal(dto.UserSetting{
			NotifyType:           dto.NotifyTypeWebhook,
			WebhookUrl:           server.URL + "/" + user.name,
			InvoiceNotifyEnabled: user.receives,
			Language:             user.language,
		})
		require.NoError(t, err)
		created := &model.User{Username: user.name, Role: user.role, Status: user.status, Setting: string(setting), AffCode: user.name}
		require.NoError(t, database.Create(created).Error)
		users[user.name] = created
	}
	require.NoError(t, authz.SetUserPermissions(users["admin-turned-on-without-permission"].Id, authz.PermissionsMap{
		authz.ResourceInvoice: {authz.ActionRead: true, authz.ActionManage: false},
	}))

	owner := users["owner"].Id
	title := &model.InvoiceTitle{UserId: owner, Name: "Acme <b>Ltd</b>", TaxId: "91110000MA0000000X", VerifyStatus: model.InvoiceTitleStatusPending}
	require.NoError(t, database.Create(title).Error)
	invoice := &model.Invoice{UserId: owner, RequestNo: "INV-1", Status: model.InvoiceStatusPending, TitleId: title.Id, BuyerName: title.Name, BuyerTaxId: title.TaxId, ReceiveEmail: "owner@example.com", AmountCents: 123456, ItemName: "service"}
	require.NoError(t, database.Create(invoice).Error)

	NotifyInvoiceTitleSubmitted("owner", title)
	NotifyInvoiceRequestSubmitted("owner", invoice)
	invoice.InvoiceNumber = "12345678901234567890"
	NotifyInvoiceIssued(invoice)
	invoice.RejectReason = "Wrong <amount>"
	NotifyInvoiceRejected(invoice)
	NotifyInvoiceVoided(invoice)
	title.RejectReason = "Blurry license"
	NotifyInvoiceTitleRejected(title, 2)

	adminLink := "Open: https://hub.example/invoices"
	userLink := "Open: https://hub.example/wallet/invoices"
	pending := "Pending invoice requests: 1. Invoice titles to review: 1."
	resultType := fmt.Sprintf("invoice_result_%d", invoice.Id)
	assert.Equal(t, map[string][]string{
		"root-never-chose": {
			"invoice_review | Invoice work waiting for review | owner submitted the invoice title \"Acme <b>Ltd</b>\" for review.\n" + pending + "\n" + adminLink,
			"invoice_review | Invoice work waiting for review | owner submitted invoice request INV-1 for CNY 1234.56.\n" + pending + "\n" + adminLink,
		},
		"admin-turned-on": {
			"invoice_review | 有新的开票事项待处理 | 用户 owner 提交了发票抬头「Acme <b>Ltd</b>」，等待审核。\n当前待处理：开票申请 1 个，待审核抬头 1 个。\n前往查看：https://hub.example/invoices",
			"invoice_review | 有新的开票事项待处理 | 用户 owner 提交了开票申请 INV-1，金额 ¥1234.56。\n当前待处理：开票申请 1 个，待审核抬头 1 个。\n前往查看：https://hub.example/invoices",
		},
		"owner": {
			resultType + " | Your invoice has been issued | Invoice request INV-1 has been issued. Invoice number: 12345678901234567890, amount: CNY 1234.56. The invoice file will be sent to owner@example.com.\n" + userLink,
			resultType + " | Your invoice request was rejected | Invoice request INV-1 was rejected. Reason: Wrong <amount>. Its orders are available again, so you can submit a new request.\n" + userLink,
			resultType + " | Your invoice has been voided | Invoice 12345678901234567890 (request INV-1) has been voided. Reason: Wrong <amount>. Its orders are available again, so you can submit a new request.\n" + userLink,
			fmt.Sprintf("invoice_title_%d", title.Id) + " | Your invoice title was rejected | The invoice title \"Acme <b>Ltd</b>\" did not pass review. Reason: Blurry license. Correct the title and save it to submit it for review again.\nPending invoice requests using this title were rejected with it: 2.\n" + userLink,
		},
	}, received)

	subject, content := invoiceNotice{
		subject: i18n.MsgInvoiceNotifyRejectedSubject,
		lines:   []invoiceNoticeLine{{key: i18n.MsgInvoiceNotifyRejected, params: map[string]any{"RequestNo": "INV-1", "Reason": "<script>x</script>"}}},
		path:    invoiceUserPath,
	}.render("en", dto.NotifyTypeEmail)
	assert.Equal(t, "Your invoice request was rejected", subject)
	assert.Equal(t, "Invoice request INV-1 was rejected. Reason: &lt;script&gt;x&lt;/script&gt;. Its orders are available again, so you can submit a new request.<br/>Open: <a href='https://hub.example/wallet/invoices'>https://hub.example/wallet/invoices</a>", content)
}

// [LLM Hub END: 发票通知]
