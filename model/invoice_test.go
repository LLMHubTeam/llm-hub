package model

import (
	"os"
	"testing"
	"time"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"
	"github.com/glebarez/sqlite"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/mysql"
	"gorm.io/driver/postgres"
	"gorm.io/gorm"
	"gorm.io/gorm/schema"
)

// Real unified social credit codes (Huawei, Alibaba China, Tencent).
const (
	invoiceTestTaxIdA = "914403001922038216"
	invoiceTestTaxIdB = "91330100716105852F"
	invoiceTestTaxIdC = "9144030071526726XG"
)

func invoiceTestTime(year int, month time.Month, day, hour, minute, second int) int64 {
	return time.Date(year, month, day, hour, minute, second, 0, invoiceLocation).Unix()
}

func invoiceTestLicense() *InvoiceLicenseFile {
	return &InvoiceLicenseFile{FileName: "license.png", ContentType: "image/png", Data: []byte("\x89PNG\r\n\x1a\nlicense"), Sha256: "test"}
}

// withInvoiceDatabases runs fn against SQLite and, when TEST_MYSQL_DSN or
// TEST_POSTGRES_DSN is set, against MySQL and PostgreSQL. Each database uses
// prefixed tables, is migrated twice to prove idempotency, and becomes the
// package-level DB for the duration of fn.
func withInvoiceDatabases(t *testing.T, fn func(t *testing.T)) {
	for _, dialect := range []common.DatabaseType{common.DatabaseTypeSQLite, common.DatabaseTypeMySQL, common.DatabaseTypePostgreSQL} {
		t.Run(string(dialect), func(t *testing.T) {
			var driver gorm.Dialector
			switch dialect {
			case common.DatabaseTypeSQLite:
				driver = sqlite.Open(":memory:")
			case common.DatabaseTypeMySQL:
				dsn := os.Getenv("TEST_MYSQL_DSN")
				if dsn == "" {
					t.Skip("TEST_MYSQL_DSN is not configured")
				}
				driver = mysql.Open(dsn)
			case common.DatabaseTypePostgreSQL:
				dsn := os.Getenv("TEST_POSTGRES_DSN")
				if dsn == "" {
					t.Skip("TEST_POSTGRES_DSN is not configured")
				}
				driver = postgres.New(postgres.Config{DSN: dsn, PreferSimpleProtocol: true})
			}
			db, err := gorm.Open(driver, &gorm.Config{NamingStrategy: schema.NamingStrategy{TablePrefix: "invoice_test_"}})
			require.NoError(t, err)
			sqlDB, err := db.DB()
			require.NoError(t, err)
			if dialect == common.DatabaseTypeSQLite {
				sqlDB.SetMaxOpenConns(1)
			}
			models := []any{&User{}, &TopUp{}, &SubscriptionPlan{}, &SubscriptionOrder{}, &InvoiceTitle{}, &Invoice{}, &InvoiceItem{}, &InvoiceAttachment{}}
			require.NoError(t, db.Migrator().DropTable(models...))
			for range 2 {
				require.NoError(t, db.AutoMigrate(models...))
			}

			previousDB, previousMain, previousLog := DB, common.MainDatabaseType(), common.LogDatabaseType()
			previousSetting := *operation_setting.GetInvoiceSetting()
			DB = db
			common.SetDatabaseTypes(dialect, previousLog)
			*operation_setting.GetInvoiceSetting() = operation_setting.InvoiceSetting{
				Enabled:               true,
				EnabledAt:             invoiceTestTime(2026, time.March, 1, 0, 0, 0),
				GraceDays:             31,
				ItemName:              "*生产生活服务*技术服务费",
				SpecialInvoiceEnabled: true,
			}
			t.Cleanup(func() {
				DB = previousDB
				common.SetDatabaseTypes(previousMain, previousLog)
				*operation_setting.GetInvoiceSetting() = previousSetting
				assert.NoError(t, db.Migrator().DropTable(models...))
				assert.NoError(t, sqlDB.Close())
			})
			fn(t)
		})
	}
}

func createInvoiceTestUser(t *testing.T, email string) int {
	suffix := common.GetRandomString(10)
	user := User{Username: "invoice-" + suffix, AffCode: suffix, Password: "password123", Email: email, Status: common.UserStatusEnabled}
	require.NoError(t, DB.Create(&user).Error)
	return user.Id
}

func createInvoiceTestTopUp(t *testing.T, userId int, tradeNo string, provider string, status string, money float64, completedAt int64) {
	require.NoError(t, DB.Create(&TopUp{
		UserId: userId, Amount: 1, Money: money, TradeNo: tradeNo, PaymentMethod: "alipay",
		PaymentProvider: provider, Status: status, CreateTime: completedAt, CompleteTime: completedAt,
	}).Error)
}

func invoiceTradeNos(orders []InvoiceableOrder) []string {
	tradeNos := make([]string, 0, len(orders))
	for _, order := range orders {
		tradeNos = append(tradeNos, order.TradeNo)
	}
	return tradeNos
}

func TestIsValidUnifiedSocialCreditCode(t *testing.T) {
	tests := []struct {
		name  string
		input string
		want  bool
	}{
		{name: "real code with digit check", input: invoiceTestTaxIdA, want: true},
		{name: "real code with letter check", input: invoiceTestTaxIdB, want: true},
		{name: "lowercase and spaces normalized", input: " 9144030071526726xg ", want: true},
		{name: "wrong check character", input: "914403001922038217", want: false},
		{name: "letter outside charset", input: "91440300192203821I", want: false},
		{name: "legacy 15 character tax id", input: "440300192203821", want: false},
		{name: "empty", input: "", want: false},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, IsValidUnifiedSocialCreditCode(NormalizeInvoiceTaxId(tc.input)))
		})
	}
}

func TestInvoiceWindowUsesBeijingCalendarYear(t *testing.T) {
	paidLastSecondOfYear := invoiceTestTime(2026, time.December, 31, 23, 59, 59)
	assert.Equal(t, invoiceTestTime(2027, time.January, 31, 23, 59, 59), invoiceDeadline(paidLastSecondOfYear, 31))
	assert.Equal(t, invoiceTestTime(2026, time.December, 31, 23, 59, 59), invoiceDeadline(paidLastSecondOfYear, 0))
	// 2027-01-01 00:30 Beijing is still 2026 in UTC; the year must follow Beijing time.
	assert.Equal(t, invoiceTestTime(2028, time.January, 31, 23, 59, 59), invoiceDeadline(invoiceTestTime(2027, time.January, 1, 0, 30, 0), 31))

	tests := []struct {
		name string
		now  int64
		want int64
	}{
		{name: "grace period keeps previous year open", now: invoiceTestTime(2027, time.January, 31, 23, 59, 59), want: invoiceTestTime(2026, time.January, 1, 0, 0, 0)},
		{name: "previous year closes after grace", now: invoiceTestTime(2027, time.February, 1, 0, 0, 0), want: invoiceTestTime(2027, time.January, 1, 0, 0, 0)},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			assert.Equal(t, tc.want, invoiceEarliestPaidAt(tc.now, 31))
		})
	}
}

func TestInvoiceableOrdersOnlyCountEpayPaymentsInWindow(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2027, time.January, 20, 12, 0, 0)
		userId := createInvoiceTestUser(t, "buyer@example.com")
		otherUserId := createInvoiceTestUser(t, "other@example.com")
		paid := invoiceTestTime(2026, time.June, 1, 10, 0, 0)

		createInvoiceTestTopUp(t, userId, "epay-ok", PaymentProviderEpay, common.TopUpStatusSuccess, 19.9, paid)
		createInvoiceTestTopUp(t, userId, "epay-pending", PaymentProviderEpay, common.TopUpStatusPending, 10, paid)
		createInvoiceTestTopUp(t, userId, "stripe-ok", PaymentProviderStripe, common.TopUpStatusSuccess, 10, paid)
		createInvoiceTestTopUp(t, userId, "before-enabled", PaymentProviderEpay, common.TopUpStatusSuccess, 10, invoiceTestTime(2026, time.February, 28, 23, 59, 59))
		createInvoiceTestTopUp(t, otherUserId, "other-user", PaymentProviderEpay, common.TopUpStatusSuccess, 10, paid)

		plan := SubscriptionPlan{Title: "Pro", PriceAmount: 99, Currency: "CNY", DurationUnit: SubscriptionDurationMonth, DurationValue: 1}
		require.NoError(t, DB.Create(&plan).Error)
		require.NoError(t, DB.Create(&[]SubscriptionOrder{
			{UserId: userId, PlanId: plan.Id, Money: 99, TradeNo: "sub-epay", PaymentMethod: "wxpay", PaymentProvider: PaymentProviderEpay, Status: common.TopUpStatusSuccess, CreateTime: paid, CompleteTime: paid + 60},
			{UserId: userId, PlanId: plan.Id, Money: 99, TradeNo: "sub-balance", PaymentMethod: PaymentMethodBalance, PaymentProvider: PaymentProviderBalance, Status: common.TopUpStatusSuccess, CreateTime: paid, CompleteTime: paid + 120},
		}).Error)
		// The mirror row that a completed subscription writes into top_ups.
		createInvoiceTestTopUp(t, userId, "sub-epay", "", common.TopUpStatusSuccess, 99, paid+60)

		orders, err := GetInvoiceableOrders(userId, now)
		require.NoError(t, err)
		require.Equal(t, []string{"sub-epay", "epay-ok"}, invoiceTradeNos(orders))
		assert.Equal(t, InvoiceSourceSubscription, orders[0].SourceType)
		assert.Equal(t, "Pro", orders[0].PlanTitle)
		assert.Equal(t, int64(9900), orders[0].AmountCents)
		assert.Equal(t, int64(1990), orders[1].AmountCents)
		assert.Equal(t, invoiceTestTime(2027, time.January, 31, 23, 59, 59), orders[1].Deadline)

		closed, err := GetInvoiceableOrders(userId, invoiceTestTime(2027, time.February, 1, 0, 0, 0))
		require.NoError(t, err)
		assert.Empty(t, closed, "orders from 2026 close after the January grace period")
	})
}

func TestInvoiceRequestLinksEachOrderOnce(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2026, time.December, 17, 12, 0, 0)
		paid := invoiceTestTime(2026, time.May, 1, 9, 0, 0)
		userId := createInvoiceTestUser(t, "buyer@example.com")
		createInvoiceTestTopUp(t, userId, "order-1", PaymentProviderEpay, common.TopUpStatusSuccess, 100, paid)
		createInvoiceTestTopUp(t, userId, "order-2", PaymentProviderEpay, common.TopUpStatusSuccess, 50.5, paid+1)
		title, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试科技有限公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.NoError(t, err)

		input := InvoiceRequestInput{TradeNos: []string{"order-1", "order-2", "order-1"}, TitleId: title.Id, InvoiceType: InvoiceTypeSpecial}
		invoice, err := CreateInvoiceRequest(userId, input, now)
		require.NoError(t, err)
		assert.Equal(t, int64(15050), invoice.AmountCents)
		assert.Equal(t, InvoiceStatusPending, invoice.Status)
		assert.Equal(t, invoiceTestTaxIdA, invoice.BuyerTaxId)
		assert.Equal(t, "buyer@example.com", invoice.ReceiveEmail)
		assert.Equal(t, "*生产生活服务*技术服务费", invoice.ItemName)

		_, err = CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-2"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.ErrorIs(t, err, ErrInvoiceOrdersUnavailable)
		remaining, err := GetInvoiceableOrders(userId, now)
		require.NoError(t, err)
		assert.Empty(t, remaining)

		require.NoError(t, CancelInvoiceRequest(userId, invoice.Id))
		require.ErrorIs(t, CancelInvoiceRequest(userId, invoice.Id), ErrInvoiceNotCancellable)
		detail, err := GetUserInvoiceDetail(userId, invoice.Id)
		require.NoError(t, err)
		assert.Equal(t, InvoiceStatusCancelled, detail.Status)
		assert.Len(t, detail.Items, 2, "a cancelled request keeps its order history")

		second, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-2"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)
		require.NoError(t, CancelInvoiceRequest(userId, second.Id))
		// Two released rows for the same order: the unique index must allow NULLs.
		third, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-1", "order-2"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)
		assert.Equal(t, int64(15050), third.AmountCents)

		summary, err := GetInvoiceSummary(userId, now)
		require.NoError(t, err)
		assert.Equal(t, InvoiceSummary{InvoiceableCents: 0, InvoiceableCount: 0, PendingCents: 15050}, *summary)
	})
}

func TestInvoiceRequestRejectsInvalidInput(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2026, time.December, 17, 12, 0, 0)
		paid := invoiceTestTime(2026, time.May, 1, 9, 0, 0)
		userId := createInvoiceTestUser(t, "buyer@example.com")
		noEmailUserId := createInvoiceTestUser(t, "")
		otherUserId := createInvoiceTestUser(t, "other@example.com")
		createInvoiceTestTopUp(t, userId, "mine", PaymentProviderEpay, common.TopUpStatusSuccess, 10, paid)
		createInvoiceTestTopUp(t, otherUserId, "theirs", PaymentProviderEpay, common.TopUpStatusSuccess, 10, paid)
		createInvoiceTestTopUp(t, noEmailUserId, "no-email", PaymentProviderEpay, common.TopUpStatusSuccess, 10, paid)
		title, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试科技有限公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.NoError(t, err)
		noEmailTitle, err := CreateInvoiceTitle(noEmailUserId, InvoiceTitleInput{Name: "测试科技有限公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.NoError(t, err)
		rejected, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "另一家公司", TaxId: invoiceTestTaxIdB}, invoiceTestLicense())
		require.NoError(t, err)
		require.NoError(t, DB.Model(rejected).Update("verify_status", InvoiceTitleStatusRejected).Error)

		tests := []struct {
			name    string
			userId  int
			input   InvoiceRequestInput
			special bool
			wantErr error
		}{
			{name: "order of another user", userId: userId, input: InvoiceRequestInput{TradeNos: []string{"theirs"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, special: true, wantErr: ErrInvoiceOrdersUnavailable},
			{name: "title of another user", userId: userId, input: InvoiceRequestInput{TradeNos: []string{"mine"}, TitleId: noEmailTitle.Id, InvoiceType: InvoiceTypeNormal}, special: true, wantErr: ErrInvoiceTitleNotFound},
			{name: "rejected title", userId: userId, input: InvoiceRequestInput{TradeNos: []string{"mine"}, TitleId: rejected.Id, InvoiceType: InvoiceTypeNormal}, special: true, wantErr: ErrInvoiceTitleRejected},
			{name: "account without email", userId: noEmailUserId, input: InvoiceRequestInput{TradeNos: []string{"no-email"}, TitleId: noEmailTitle.Id, InvoiceType: InvoiceTypeNormal}, special: true, wantErr: ErrInvoiceEmailRequired},
			{name: "special invoice disabled", userId: userId, input: InvoiceRequestInput{TradeNos: []string{"mine"}, TitleId: title.Id, InvoiceType: InvoiceTypeSpecial}, special: false, wantErr: ErrInvoiceSpecialUnavailable},
			{name: "unknown invoice type", userId: userId, input: InvoiceRequestInput{TradeNos: []string{"mine"}, TitleId: title.Id, InvoiceType: "paper"}, special: true, wantErr: ErrInvoiceTypeInvalid},
			{name: "no orders", userId: userId, input: InvoiceRequestInput{TradeNos: []string{" "}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, special: true, wantErr: ErrInvoiceNoOrders},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				operation_setting.GetInvoiceSetting().SpecialInvoiceEnabled = tc.special
				_, err := CreateInvoiceRequest(tc.userId, tc.input, now)
				require.ErrorIs(t, err, tc.wantErr)
			})
		}
	})
}

func TestInvoiceTitleReviewRules(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2026, time.December, 17, 12, 0, 0)
		userId := createInvoiceTestUser(t, "buyer@example.com")
		createInvoiceTestTopUp(t, userId, "order-1", PaymentProviderEpay, common.TopUpStatusSuccess, 10, invoiceTestTime(2026, time.May, 1, 9, 0, 0))

		_, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试大学", TaxId: "914403001922038217"}, nil)
		require.ErrorIs(t, err, ErrInvoiceTaxIdInvalid)

		// A university has a credit code but no business license to upload.
		first, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试大学", TaxId: invoiceTestTaxIdA}, nil)
		require.NoError(t, err)
		assert.True(t, first.IsDefault, "the first title becomes the default")
		assert.Equal(t, InvoiceTitleStatusPending, first.VerifyStatus, "a title without a certificate is still reviewed")
		assert.Zero(t, first.LicenseAttachmentId)
		_, err = GetUserInvoiceTitleLicense(userId, first.Id)
		require.ErrorIs(t, err, ErrInvoiceLicenseMissing)
		_, err = CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "重复公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.ErrorIs(t, err, ErrInvoiceTitleDuplicated)
		second, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdB, IsDefault: true}, invoiceTestLicense())
		require.NoError(t, err)

		license, err := GetUserInvoiceTitleLicense(userId, second.Id)
		require.NoError(t, err)
		assert.Equal(t, invoiceTestLicense().Data, license.Data, "license bytes survive the round trip")

		var licenses int64
		for _, tc := range []struct {
			name        string
			status      string
			input       InvoiceTitleInput
			license     *InvoiceLicenseFile
			resubmitted bool
		}{
			{name: "editing optional fields keeps verification", status: InvoiceTitleStatusVerified, input: InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdB, Address: "深圳市南山区"}},
			{name: "changing the tax ID goes back to review without a new certificate", status: InvoiceTitleStatusVerified, input: InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdC}, resubmitted: true},
			{name: "a new certificate goes back to review", status: InvoiceTitleStatusVerified, input: InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdC}, license: invoiceTestLicense(), resubmitted: true},
			{name: "saving a rejected title submits it again", status: InvoiceTitleStatusRejected, input: InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdC, Phone: "0755-12345678"}, resubmitted: true},
		} {
			t.Run(tc.name, func(t *testing.T) {
				require.NoError(t, DB.Model(second).Updates(map[string]any{"verify_status": tc.status, "verified_at": now, "reject_reason": "名称有误"}).Error)
				updated, resubmitted, err := UpdateInvoiceTitle(userId, second.Id, tc.input, tc.license)
				require.NoError(t, err)
				assert.Equal(t, tc.resubmitted, resubmitted)
				if !tc.resubmitted {
					assert.Equal(t, tc.status, updated.VerifyStatus)
					return
				}
				assert.Equal(t, InvoiceTitleStatusPending, updated.VerifyStatus)
				assert.Zero(t, updated.VerifiedAt)
				assert.Empty(t, updated.RejectReason)
				require.NoError(t, DB.Model(&InvoiceAttachment{}).Where("owner_type = ? AND owner_id = ?", InvoiceAttachmentOwnerTitle, second.Id).Count(&licenses).Error)
				assert.Equal(t, int64(1), licenses, "the certificate is kept, or replaced by the new one")
			})
		}

		titles, err := GetUserInvoiceTitles(userId)
		require.NoError(t, err)
		require.Len(t, titles, 2)
		assert.Equal(t, second.Id, titles[0].Id)
		assert.True(t, titles[0].IsDefault)
		assert.False(t, titles[1].IsDefault, "only one title stays default")

		invoice, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-1"}, TitleId: second.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)
		_, _, err = UpdateInvoiceTitle(userId, second.Id, InvoiceTitleInput{Name: "第二家公司", TaxId: invoiceTestTaxIdC}, invoiceTestLicense())
		require.ErrorIs(t, err, ErrInvoiceTitleInUse)
		_, _, err = UpdateInvoiceTitle(userId, second.Id, InvoiceTitleInput{Name: "第二家科技公司", TaxId: invoiceTestTaxIdC}, nil)
		require.ErrorIs(t, err, ErrInvoiceTitleInUse, "a title cannot go back to review under pending requests")
		require.ErrorIs(t, DeleteInvoiceTitle(userId, second.Id), ErrInvoiceTitleInUse)

		require.NoError(t, CancelInvoiceRequest(userId, invoice.Id))
		require.NoError(t, DeleteInvoiceTitle(userId, second.Id))
		titles, err = GetUserInvoiceTitles(userId)
		require.NoError(t, err)
		require.Len(t, titles, 1)
		assert.True(t, titles[0].IsDefault, "deleting the default promotes another title")
		require.NoError(t, DB.Model(&InvoiceAttachment{}).Where("owner_id = ?", second.Id).Count(&licenses).Error)
		assert.Zero(t, licenses)
	})
}

func TestNewInvoiceLicenseFileSniffsContent(t *testing.T) {
	png := []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR")
	tests := []struct {
		name         string
		fileName     string
		data         []byte
		wantErr      error
		wantFileName string
		wantType     string
	}{
		{name: "png keeps base name", fileName: "营业执照.PNG", data: png, wantFileName: "营业执照.png", wantType: "image/png"},
		{name: "pdf", fileName: "license.pdf", data: []byte("%PDF-1.7\n"), wantFileName: "license.pdf", wantType: "application/pdf"},
		{name: "extension follows content not name", fileName: `C:\fakepath\..\scan.exe`, data: png, wantFileName: "scan.png", wantType: "image/png"},
		{name: "empty name falls back", fileName: "", data: png, wantFileName: "license.png", wantType: "image/png"},
		{name: "html disguised as png", fileName: "x.png", data: []byte("<html><script>alert(1)</script>"), wantErr: ErrInvoiceLicenseInvalid},
		{name: "gif not accepted", fileName: "x.gif", data: []byte("GIF89a"), wantErr: ErrInvoiceLicenseInvalid},
		{name: "empty file", fileName: "x.png", data: nil, wantErr: ErrInvoiceLicenseInvalid},
		{name: "over 2 MB", fileName: "x.png", data: append(png, make([]byte, InvoiceLicenseMaxBytes)...), wantErr: ErrInvoiceLicenseInvalid},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			license, err := NewInvoiceLicenseFile(tc.fileName, tc.data)
			if tc.wantErr != nil {
				require.ErrorIs(t, err, tc.wantErr)
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tc.wantFileName, license.FileName)
			assert.Equal(t, tc.wantType, license.ContentType)
			assert.Len(t, license.Sha256, 64)
		})
	}
}

func TestAdminInvoiceIssueRejectAndVoid(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2026, time.December, 17, 12, 0, 0)
		paid := invoiceTestTime(2026, time.May, 1, 9, 0, 0)
		const adminId = 1
		userId := createInvoiceTestUser(t, "buyer@example.com")
		createInvoiceTestTopUp(t, userId, "order-1", PaymentProviderEpay, common.TopUpStatusSuccess, 100, paid)
		createInvoiceTestTopUp(t, userId, "order-2", PaymentProviderEpay, common.TopUpStatusSuccess, 20, paid+1)
		// The buyer uploaded no certificate; review and issuing work the same.
		title, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试_科技有限公司", TaxId: invoiceTestTaxIdA}, nil)
		require.NoError(t, err)
		first, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-1"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)
		second, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"order-2"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)

		_, err = IssueInvoice(adminId, first.Id, "26442000000012345678", now)
		require.ErrorIs(t, err, ErrInvoiceTitleNotVerified, "the license must be checked before issuing")
		verified, err := VerifyInvoiceTitle(adminId, title.Id, now)
		require.NoError(t, err)
		assert.Equal(t, InvoiceTitleStatusVerified, verified.VerifyStatus)
		assert.Equal(t, now, verified.VerifiedAt)
		_, err = VerifyInvoiceTitle(adminId, title.Id, now)
		require.ErrorIs(t, err, ErrInvoiceTitleNotPending)

		for _, number := range []string{"", "2644200000001234567", "2644200000001234567X"} {
			_, err = IssueInvoice(adminId, first.Id, number, now)
			require.ErrorIs(t, err, ErrInvoiceNumberInvalid, number)
		}
		issued, err := IssueInvoice(adminId, first.Id, " 2644 2000 0000 1234 5678 ", now)
		require.NoError(t, err)
		assert.Equal(t, InvoiceStatusIssued, issued.Status)
		assert.Equal(t, "26442000000012345678", issued.InvoiceNumber)
		assert.Equal(t, now, issued.IssuedAt)
		_, err = IssueInvoice(adminId, first.Id, "26442000000012345679", now)
		require.ErrorIs(t, err, ErrInvoiceNotPending)
		require.ErrorIs(t, CancelInvoiceRequest(userId, first.Id), ErrInvoiceNotCancellable)
		_, err = IssueInvoice(adminId, second.Id, "26442000000012345678", now)
		require.ErrorIs(t, err, ErrInvoiceNumberDuplicated)

		_, err = RejectInvoice(adminId, second.Id, "  ", now)
		require.ErrorIs(t, err, ErrInvoiceReasonInvalid)
		rejected, err := RejectInvoice(adminId, second.Id, "金额有误", now)
		require.NoError(t, err)
		assert.Equal(t, InvoiceStatusRejected, rejected.Status)
		assert.Equal(t, "金额有误", rejected.RejectReason)
		_, err = VoidInvoice(adminId, second.Id, "重复", now)
		require.ErrorIs(t, err, ErrInvoiceNotVoidable, "only issued invoices can be voided")
		orders, err := GetInvoiceableOrders(userId, now)
		require.NoError(t, err)
		assert.Equal(t, []string{"order-2"}, invoiceTradeNos(orders), "a rejected request releases its orders")

		voided, err := VoidInvoice(adminId, first.Id, "抬头填写错误，已红冲", now)
		require.NoError(t, err)
		assert.Equal(t, InvoiceStatusVoided, voided.Status)
		assert.Equal(t, "26442000000012345678", voided.InvoiceNumber, "a voided invoice keeps its number")
		orders, err = GetInvoiceableOrders(userId, now)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"order-1", "order-2"}, invoiceTradeNos(orders), "a voided invoice releases its orders")

		tests := []struct {
			name   string
			filter InvoiceAdminFilter
			want   []int
		}{
			{name: "status", filter: InvoiceAdminFilter{Status: InvoiceStatusVoided}, want: []int{first.Id}},
			{name: "request number", filter: InvoiceAdminFilter{Keyword: second.RequestNo}, want: []int{second.Id}},
			{name: "invoice number", filter: InvoiceAdminFilter{Keyword: "26442000000012345678"}, want: []int{first.Id}},
			{name: "tax id typed with spaces", filter: InvoiceAdminFilter{Keyword: "9144030019220382 16"}, want: []int{second.Id, first.Id}},
			{name: "part of the company name", filter: InvoiceAdminFilter{Keyword: "_科技"}, want: []int{second.Id, first.Id}},
			{name: "wildcards match literally", filter: InvoiceAdminFilter{Keyword: "%"}, want: []int{}},
			{name: "another user", filter: InvoiceAdminFilter{UserId: userId + 1000}, want: []int{}},
		}
		for _, tc := range tests {
			t.Run(tc.name, func(t *testing.T) {
				invoices, total, err := GetAdminInvoices(tc.filter, &common.PageInfo{Page: 1, PageSize: 10})
				require.NoError(t, err)
				ids := []int{}
				for _, invoice := range invoices {
					ids = append(ids, invoice.Id)
				}
				assert.Equal(t, tc.want, ids)
				assert.Equal(t, int64(len(tc.want)), total)
			})
		}

		detail, err := GetAdminInvoiceDetail(first.Id)
		require.NoError(t, err)
		assert.Equal(t, "buyer@example.com", detail.UserEmail)
		assert.NotEmpty(t, detail.Username)
		assert.Equal(t, InvoiceTitleStatusVerified, detail.TitleVerifyStatus)
		require.NotNil(t, detail.Title)
		require.Len(t, detail.Items, 1)
		assert.Equal(t, "order-1", detail.Items[0].SourceTradeNo)

		stats, err := GetInvoiceAdminStats()
		require.NoError(t, err)
		assert.Equal(t, InvoiceAdminStats{}, *stats)
	})
}

func TestRejectInvoiceTitleClosesItsPendingRequests(t *testing.T) {
	withInvoiceDatabases(t, func(t *testing.T) {
		now := invoiceTestTime(2026, time.December, 17, 12, 0, 0)
		paid := invoiceTestTime(2026, time.May, 1, 9, 0, 0)
		const adminId = 1
		userId := createInvoiceTestUser(t, "buyer@example.com")
		for _, tradeNo := range []string{"issued", "pending-1", "pending-2"} {
			createInvoiceTestTopUp(t, userId, tradeNo, PaymentProviderEpay, common.TopUpStatusSuccess, 10, paid)
		}
		title, err := CreateInvoiceTitle(userId, InvoiceTitleInput{Name: "测试科技有限公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.NoError(t, err)
		_, err = VerifyInvoiceTitle(adminId, title.Id, now)
		require.NoError(t, err)
		issued, err := CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{"issued"}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
		require.NoError(t, err)
		_, err = IssueInvoice(adminId, issued.Id, "26442000000012345678", now)
		require.NoError(t, err)
		for _, tradeNo := range []string{"pending-1", "pending-2"} {
			_, err = CreateInvoiceRequest(userId, InvoiceRequestInput{TradeNos: []string{tradeNo}, TitleId: title.Id, InvoiceType: InvoiceTypeNormal}, now)
			require.NoError(t, err)
		}
		stats, err := GetInvoiceAdminStats()
		require.NoError(t, err)
		assert.Equal(t, InvoiceAdminStats{PendingInvoices: 2}, *stats)

		_, _, err = RejectInvoiceTitle(adminId, title.Id, "", now)
		require.ErrorIs(t, err, ErrInvoiceReasonInvalid)
		rejectedTitle, closed, err := RejectInvoiceTitle(adminId, title.Id, "营业执照与公司名称不一致", now)
		require.NoError(t, err)
		assert.Equal(t, 2, closed)
		assert.Equal(t, InvoiceTitleStatusRejected, rejectedTitle.VerifyStatus)
		assert.Zero(t, rejectedTitle.VerifiedAt)
		_, _, err = RejectInvoiceTitle(adminId, title.Id, "again", now)
		require.ErrorIs(t, err, ErrInvoiceTitleNotRejecting)

		invoices, _, err := GetAdminInvoices(InvoiceAdminFilter{}, &common.PageInfo{Page: 1, PageSize: 10})
		require.NoError(t, err)
		statuses := map[string]int{}
		for _, invoice := range invoices {
			statuses[invoice.Status]++
			assert.Equal(t, InvoiceTitleStatusRejected, invoice.TitleVerifyStatus)
			if invoice.Status == InvoiceStatusRejected {
				assert.Equal(t, "营业执照与公司名称不一致", invoice.RejectReason)
			}
		}
		assert.Equal(t, map[string]int{InvoiceStatusIssued: 1, InvoiceStatusRejected: 2}, statuses, "issued invoices are not affected")
		orders, err := GetInvoiceableOrders(userId, now)
		require.NoError(t, err)
		assert.ElementsMatch(t, []string{"pending-1", "pending-2"}, invoiceTradeNos(orders))

		// The user can now replace the license, which sends the title back to review.
		updated, _, err := UpdateInvoiceTitle(userId, title.Id, InvoiceTitleInput{Name: "测试科技有限公司", TaxId: invoiceTestTaxIdA}, invoiceTestLicense())
		require.NoError(t, err)
		assert.Equal(t, InvoiceTitleStatusPending, updated.VerifyStatus)
		assert.Empty(t, updated.RejectReason)
		titles, total, err := GetAdminInvoiceTitles(InvoiceTitleAdminFilter{Status: InvoiceTitleStatusPending}, &common.PageInfo{Page: 1, PageSize: 10})
		require.NoError(t, err)
		assert.Equal(t, int64(1), total)
		require.Len(t, titles, 1)
		assert.NotEmpty(t, titles[0].Username)
		license, err := GetInvoiceTitleLicenseForAdmin(title.Id)
		require.NoError(t, err)
		assert.Equal(t, invoiceTestLicense().Data, license.Data)
	})
}
