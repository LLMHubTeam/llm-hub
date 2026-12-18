package model

import (
	"cmp"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
	"net/http"
	"path"
	"slices"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/shopspring/decimal"
	"gorm.io/gorm"
)

// Self-service invoice requests (数电发票) for orders paid through Epay.
// Buyers are organizations with a unified social credit code: companies,
// universities, public institutions and the like. An administrator verifies
// each buyer title before its first invoice is issued, against an uploaded
// business license or registration certificate when there is one, and
// against public registration records otherwise.

const (
	InvoiceTitleStatusPending  = "pending"
	InvoiceTitleStatusVerified = "verified"
	InvoiceTitleStatusRejected = "rejected"

	InvoiceStatusPending   = "pending"
	InvoiceStatusIssued    = "issued"
	InvoiceStatusRejected  = "rejected"
	InvoiceStatusCancelled = "cancelled"
	InvoiceStatusVoided    = "voided"

	InvoiceTypeNormal  = "normal"
	InvoiceTypeSpecial = "special"

	InvoiceSourceTopUp        = "topup"
	InvoiceSourceSubscription = "subscription"

	InvoiceAttachmentOwnerTitle  = "invoice_title"
	InvoiceAttachmentKindLicense = "license"

	InvoiceLicenseMaxBytes      = 2 << 20
	invoiceLicenseFileNameMax   = 100
	InvoiceMaxTitlesPerUser     = 20
	InvoiceMaxOrdersPerRequest  = 500
	invoiceRemarkMaxRunes       = 200
	invoiceTitleNameMaxRunes    = 100
	invoiceTitleAddressMaxRunes = 200
	invoiceTitleBankMaxRunes    = 100
	invoiceTitlePhoneMaxLength  = 32
	invoiceTitleAccountMaxLen   = 64
)

// invoiceLocation fixes calendar-year boundaries to Beijing time no matter
// which time zone the server runs in. China has no daylight saving time.
var invoiceLocation = time.FixedZone("Asia/Shanghai", 8*3600)

var (
	ErrInvoiceDisabled             error = common.NewMessage("Invoice feature is not enabled")
	ErrInvoiceTitleNameInvalid     error = common.NewMessage("Enter the organization name, up to 100 characters")
	ErrInvoiceTaxIdInvalid         error = common.NewMessage("Enter a valid 18-character unified social credit code")
	ErrInvoiceTitleFieldTooLong    error = common.NewMessage("Address, phone, bank name or bank account is too long")
	ErrInvoiceTitleDuplicated      error = common.NewMessage("An invoice title with this tax ID already exists")
	ErrInvoiceTitleLimit           error = common.NewMessage("You can save up to 20 invoice titles")
	ErrInvoiceTitleNotFound        error = common.NewMessage("Invoice title not found")
	ErrInvoiceTitleInUse           error = common.NewMessage("This invoice title has pending invoice requests and cannot be changed or deleted")
	ErrInvoiceTitleRejected        error = common.NewMessage("This invoice title was rejected. Correct it and save it to submit it for review again")
	ErrInvoiceLicenseMissing       error = common.NewMessage("No certificate was uploaded for this invoice title")
	ErrInvoiceLicenseInvalid       error = common.NewMessage("The certificate must be a JPG, PNG or PDF file no larger than 2 MB")
	ErrInvoiceTypeInvalid          error = common.NewMessage("Invalid invoice type")
	ErrInvoiceSpecialUnavailable   error = common.NewMessage("Special VAT invoices are not available")
	ErrInvoiceNoOrders             error = common.NewMessage("Select at least one order")
	ErrInvoiceTooManyOrders        error = common.NewMessage("Too many orders in one invoice request")
	ErrInvoiceOrdersUnavailable    error = common.NewMessage("Some orders can no longer be invoiced. Refresh the list and try again")
	ErrInvoiceRemarkTooLong        error = common.NewMessage("The remark can be up to 200 characters")
	ErrInvoiceEmailRequired        error = common.NewMessage("Bind an email address to your account before requesting an invoice")
	ErrInvoiceNotFound             error = common.NewMessage("Invoice request not found")
	ErrInvoiceNotCancellable       error = common.NewMessage("Only pending invoice requests can be cancelled")
	errInvoiceLicenseOwnerMismatch       = errors.New("invoice license attachment owner mismatch")
)

// InvoiceTitle is an organization buyer saved by a user. Name and TaxId are
// the identity an administrator verifies; changing either one, uploading a
// new certificate, or saving a rejected title sends the title back to review.
// The certificate (a business license or registration certificate) is
// optional, and LicenseAttachmentId is 0 without one.
type InvoiceTitle struct {
	Id                  int    `json:"id"`
	UserId              int    `json:"user_id" gorm:"not null;uniqueIndex:idx_invoice_title_user_tax"`
	Name                string `json:"name" gorm:"type:varchar(100);not null"`
	TaxId               string `json:"tax_id" gorm:"type:varchar(18);not null;uniqueIndex:idx_invoice_title_user_tax"`
	Address             string `json:"address" gorm:"type:varchar(255);not null;default:''"`
	Phone               string `json:"phone" gorm:"type:varchar(32);not null;default:''"`
	BankName            string `json:"bank_name" gorm:"type:varchar(100);not null;default:''"`
	BankAccount         string `json:"bank_account" gorm:"type:varchar(64);not null;default:''"`
	IsDefault           bool   `json:"is_default"`
	VerifyStatus        string `json:"verify_status" gorm:"type:varchar(16);not null;index"`
	VerifyMethod        string `json:"verify_method" gorm:"type:varchar(16);not null;default:''"`
	LicenseAttachmentId int    `json:"license_attachment_id"`
	VerifiedAt          int64  `json:"verified_at"`
	VerifiedBy          int    `json:"-"`
	RejectReason        string `json:"reject_reason" gorm:"type:varchar(255);not null;default:''"`
	CreatedAt           int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt           int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

// Invoice is one invoice request. Buyer fields are a snapshot taken at
// submission, so later title edits do not change a submitted request.
type Invoice struct {
	Id               int    `json:"id"`
	UserId           int    `json:"user_id" gorm:"not null;index"`
	RequestNo        string `json:"request_no" gorm:"type:varchar(64);not null;uniqueIndex"`
	Status           string `json:"status" gorm:"type:varchar(16);not null;index"`
	InvoiceType      string `json:"invoice_type" gorm:"type:varchar(16);not null"`
	TitleId          int    `json:"title_id" gorm:"not null;index"`
	BuyerName        string `json:"buyer_name" gorm:"type:varchar(100);not null"`
	BuyerTaxId       string `json:"buyer_tax_id" gorm:"type:varchar(18);not null"`
	BuyerAddress     string `json:"buyer_address" gorm:"type:varchar(255);not null;default:''"`
	BuyerPhone       string `json:"buyer_phone" gorm:"type:varchar(32);not null;default:''"`
	BuyerBankName    string `json:"buyer_bank_name" gorm:"type:varchar(100);not null;default:''"`
	BuyerBankAccount string `json:"buyer_bank_account" gorm:"type:varchar(64);not null;default:''"`
	ReceiveEmail     string `json:"receive_email" gorm:"type:varchar(255);not null;default:''"`
	AmountCents      int64  `json:"amount_cents" gorm:"not null"`
	ItemName         string `json:"item_name" gorm:"type:varchar(100);not null"`
	UserRemark       string `json:"user_remark" gorm:"type:varchar(255);not null;default:''"`
	RejectReason     string `json:"reject_reason" gorm:"type:varchar(255);not null;default:''"`
	InvoiceNumber    string `json:"invoice_number" gorm:"type:varchar(32);not null;default:''"`
	IssuedAt         int64  `json:"issued_at"`
	HandledBy        int    `json:"-"`
	HandledAt        int64  `json:"handled_at"`
	CreatedAt        int64  `json:"created_at" gorm:"autoCreateTime"`
	UpdatedAt        int64  `json:"updated_at" gorm:"autoUpdateTime"`
}

// InvoiceItem links a paid order to an invoice request. ActiveTradeNo holds
// the trade number while the request is pending or issued, and its unique
// index is the database-level guarantee that an order is invoiced at most
// once. Releasing an order sets it to NULL (all three databases allow many
// NULLs in a unique index) and keeps the row as history.
type InvoiceItem struct {
	Id            int     `json:"id"`
	InvoiceId     int     `json:"invoice_id" gorm:"not null;index"`
	UserId        int     `json:"user_id" gorm:"not null;index"`
	SourceType    string  `json:"source_type" gorm:"type:varchar(16);not null"`
	SourceTradeNo string  `json:"source_trade_no" gorm:"type:varchar(255);not null;index"`
	ActiveTradeNo *string `json:"-" gorm:"type:varchar(255);uniqueIndex"`
	AmountCents   int64   `json:"amount_cents" gorm:"not null"`
	PaidAt        int64   `json:"paid_at"`
}

type InvoiceAttachment struct {
	Id          int    `json:"id"`
	OwnerType   string `json:"owner_type" gorm:"type:varchar(16);not null;index:idx_invoice_attachment_owner"`
	OwnerId     int    `json:"owner_id" gorm:"not null;index:idx_invoice_attachment_owner"`
	Kind        string `json:"kind" gorm:"type:varchar(16);not null"`
	FileName    string `json:"file_name" gorm:"type:varchar(255);not null"`
	ContentType string `json:"content_type" gorm:"type:varchar(100);not null"`
	Size        int64  `json:"size"`
	Sha256      string `json:"sha256" gorm:"type:varchar(64);not null"`
	Data        []byte `json:"-" gorm:"not null"`
	CreatedAt   int64  `json:"created_at" gorm:"autoCreateTime"`
}

type InvoiceTitleInput struct {
	Name        string
	TaxId       string
	Address     string
	Phone       string
	BankName    string
	BankAccount string
	IsDefault   bool
}

// InvoiceLicenseFile is an uploaded business license built by
// NewInvoiceLicenseFile.
type InvoiceLicenseFile struct {
	FileName    string
	ContentType string
	Data        []byte
	Sha256      string
}

var invoiceLicenseExtensions = map[string]string{
	"image/jpeg":      ".jpg",
	"image/png":       ".png",
	"application/pdf": ".pdf",
}

// NewInvoiceLicenseFile validates an uploaded business license. The type is
// sniffed from the content; the client's file name only contributes a base
// name, and the stored extension always matches the sniffed type.
func NewInvoiceLicenseFile(fileName string, data []byte) (*InvoiceLicenseFile, error) {
	if len(data) == 0 || len(data) > InvoiceLicenseMaxBytes {
		return nil, ErrInvoiceLicenseInvalid
	}
	contentType := http.DetectContentType(data)
	extension, ok := invoiceLicenseExtensions[contentType]
	if !ok {
		return nil, ErrInvoiceLicenseInvalid
	}
	// Browsers may send Windows paths; treat both separators as path breaks.
	baseName := path.Base(strings.ReplaceAll(fileName, "\\", "/"))
	baseName = strings.TrimSpace(strings.TrimSuffix(baseName, path.Ext(baseName)))
	if baseName == "" || baseName == "." || baseName == "/" || !utf8.ValidString(baseName) {
		baseName = "license"
	}
	if utf8.RuneCountInString(baseName) > invoiceLicenseFileNameMax {
		baseName = string([]rune(baseName)[:invoiceLicenseFileNameMax])
	}
	digest := sha256.Sum256(data)
	return &InvoiceLicenseFile{
		FileName:    baseName + extension,
		ContentType: contentType,
		Data:        data,
		Sha256:      hex.EncodeToString(digest[:]),
	}, nil
}

type InvoiceableOrder struct {
	TradeNo       string `json:"trade_no"`
	SourceType    string `json:"source_type"`
	PaymentMethod string `json:"payment_method"`
	PlanTitle     string `json:"plan_title,omitempty"`
	AmountCents   int64  `json:"amount_cents"`
	PaidAt        int64  `json:"paid_at"`
	// Deadline is the last second at which the order can still be invoiced.
	Deadline int64 `json:"deadline"`
}

type InvoiceSummary struct {
	InvoiceableCents int64 `json:"invoiceable_cents"`
	InvoiceableCount int   `json:"invoiceable_count"`
	PendingCents     int64 `json:"pending_cents"`
	IssuedCents      int64 `json:"issued_cents"`
}

type InvoiceRequestInput struct {
	TradeNos    []string
	TitleId     int
	InvoiceType string
	Remark      string
}

type InvoiceDetail struct {
	*Invoice
	Items []InvoiceItem `json:"items"`
}

// NormalizeInvoiceTaxId removes whitespace and upper-cases a tax ID.
func NormalizeInvoiceTaxId(taxId string) string {
	return strings.ToUpper(strings.Join(strings.Fields(taxId), ""))
}

const unifiedCreditCodeCharset = "0123456789ABCDEFGHJKLMNPQRTUWXY"

var unifiedCreditCodeWeights = [17]int{1, 3, 9, 27, 19, 26, 16, 17, 20, 29, 25, 13, 8, 24, 10, 30, 28}

// IsValidUnifiedSocialCreditCode checks an 18-character unified social
// credit code against the GB 32100-2015 charset and check digit.
func IsValidUnifiedSocialCreditCode(code string) bool {
	if len(code) != 18 {
		return false
	}
	sum := 0
	for i := range 17 {
		value := strings.IndexByte(unifiedCreditCodeCharset, code[i])
		if value < 0 {
			return false
		}
		sum += value * unifiedCreditCodeWeights[i]
	}
	check := (31 - sum%31) % 31
	return code[17] == unifiedCreditCodeCharset[check]
}

func normalizeInvoiceTitleInput(input InvoiceTitleInput) (InvoiceTitleInput, error) {
	input.Name = strings.TrimSpace(input.Name)
	input.TaxId = NormalizeInvoiceTaxId(input.TaxId)
	input.Address = strings.TrimSpace(input.Address)
	input.Phone = strings.TrimSpace(input.Phone)
	input.BankName = strings.TrimSpace(input.BankName)
	input.BankAccount = strings.Join(strings.Fields(input.BankAccount), "")
	if input.Name == "" || utf8.RuneCountInString(input.Name) > invoiceTitleNameMaxRunes {
		return input, ErrInvoiceTitleNameInvalid
	}
	if !IsValidUnifiedSocialCreditCode(input.TaxId) {
		return input, ErrInvoiceTaxIdInvalid
	}
	if utf8.RuneCountInString(input.Address) > invoiceTitleAddressMaxRunes ||
		utf8.RuneCountInString(input.BankName) > invoiceTitleBankMaxRunes ||
		len(input.Phone) > invoiceTitlePhoneMaxLength ||
		len(input.BankAccount) > invoiceTitleAccountMaxLen {
		return input, ErrInvoiceTitleFieldTooLong
	}
	return input, nil
}

// invoiceDeadline returns the last second at which an order paid at paidAt
// can be invoiced: January 1 of the following year plus graceDays, minus one
// second, in Beijing time.
func invoiceDeadline(paidAt int64, graceDays int) int64 {
	year := time.Unix(paidAt, 0).In(invoiceLocation).Year()
	nextYear := time.Date(year+1, time.January, 1, 0, 0, 0, 0, invoiceLocation)
	return nextYear.AddDate(0, 0, graceDays).Unix() - 1
}

// invoiceEarliestPaidAt is the earliest payment time that is still inside
// the invoicing window at now. graceDays is capped at a year, so only the
// previous calendar year can still be open.
func invoiceEarliestPaidAt(now int64, graceDays int) int64 {
	year := time.Unix(now, 0).In(invoiceLocation).Year()
	previousYearStart := time.Date(year-1, time.January, 1, 0, 0, 0, 0, invoiceLocation).Unix()
	if now <= invoiceDeadline(previousYearStart, graceDays) {
		return previousYearStart
	}
	return time.Date(year, time.January, 1, 0, 0, 0, 0, invoiceLocation).Unix()
}

func invoiceAmountCents(money float64) int64 {
	return decimal.NewFromFloat(money).Round(2).Mul(decimal.NewFromInt(100)).IntPart()
}

// queryInvoiceableOrders lists a user's paid Epay wallet top-ups and
// subscription orders that are inside the invoicing window and not linked
// to any invoice request. A non-nil tradeNos restricts the result to those
// orders. Subscription payments also leave a mirror row in top_ups with an
// empty payment_provider, which the provider filter excludes.
func queryInvoiceableOrders(db *gorm.DB, userId int, tradeNos []string, now int64) ([]InvoiceableOrder, error) {
	setting := operation_setting.GetInvoiceSetting()
	if setting.EnabledAt <= 0 {
		return []InvoiceableOrder{}, nil
	}
	graceDays := min(max(setting.GraceDays, 0), operation_setting.InvoiceMaxGraceDays)
	minPaidAt := max(setting.EnabledAt, invoiceEarliestPaidAt(now, graceDays))
	// The IS NOT NULL filter matters: NOT IN over a set containing NULL
	// matches no rows at all.
	invoicedTradeNos := db.Model(&InvoiceItem{}).Select("active_trade_no").
		Where("user_id = ? AND active_trade_no IS NOT NULL", userId)

	topUpQuery := db.Model(&TopUp{}).
		Select("trade_no", "payment_method", "money", "complete_time").
		Where("user_id = ? AND status = ? AND payment_provider = ? AND complete_time >= ?",
			userId, common.TopUpStatusSuccess, PaymentProviderEpay, minPaidAt).
		Where("trade_no NOT IN (?)", invoicedTradeNos)
	orderQuery := db.Model(&SubscriptionOrder{}).
		Select("trade_no", "payment_method", "money", "complete_time", "plan_id").
		Where("user_id = ? AND status = ? AND payment_provider = ? AND complete_time >= ?",
			userId, common.TopUpStatusSuccess, PaymentProviderEpay, minPaidAt).
		Where("trade_no NOT IN (?)", invoicedTradeNos)
	if tradeNos != nil {
		topUpQuery = topUpQuery.Where("trade_no IN ?", tradeNos)
		orderQuery = orderQuery.Where("trade_no IN ?", tradeNos)
	}

	var topUps []TopUp
	if err := topUpQuery.Find(&topUps).Error; err != nil {
		return nil, err
	}
	var subscriptionOrders []SubscriptionOrder
	if err := orderQuery.Find(&subscriptionOrders).Error; err != nil {
		return nil, err
	}

	planTitles := make(map[int]string)
	planIds := make([]int, 0, len(subscriptionOrders))
	for _, order := range subscriptionOrders {
		planIds = append(planIds, order.PlanId)
	}
	if len(planIds) > 0 {
		var plans []SubscriptionPlan
		if err := db.Select("id", "title").Where("id IN ?", planIds).Find(&plans).Error; err != nil {
			return nil, err
		}
		for _, plan := range plans {
			planTitles[plan.Id] = plan.Title
		}
	}

	orders := make([]InvoiceableOrder, 0, len(topUps)+len(subscriptionOrders))
	seen := make(map[string]bool, cap(orders))
	for _, order := range subscriptionOrders {
		cents := invoiceAmountCents(order.Money)
		if cents <= 0 || seen[order.TradeNo] {
			continue
		}
		seen[order.TradeNo] = true
		orders = append(orders, InvoiceableOrder{
			TradeNo:       order.TradeNo,
			SourceType:    InvoiceSourceSubscription,
			PaymentMethod: order.PaymentMethod,
			PlanTitle:     planTitles[order.PlanId],
			AmountCents:   cents,
			PaidAt:        order.CompleteTime,
			Deadline:      invoiceDeadline(order.CompleteTime, graceDays),
		})
	}
	for _, topUp := range topUps {
		cents := invoiceAmountCents(topUp.Money)
		if cents <= 0 || seen[topUp.TradeNo] {
			continue
		}
		seen[topUp.TradeNo] = true
		orders = append(orders, InvoiceableOrder{
			TradeNo:       topUp.TradeNo,
			SourceType:    InvoiceSourceTopUp,
			PaymentMethod: topUp.PaymentMethod,
			AmountCents:   cents,
			PaidAt:        topUp.CompleteTime,
			Deadline:      invoiceDeadline(topUp.CompleteTime, graceDays),
		})
	}
	slices.SortFunc(orders, func(a, b InvoiceableOrder) int {
		if c := cmp.Compare(b.PaidAt, a.PaidAt); c != 0 {
			return c
		}
		return strings.Compare(a.TradeNo, b.TradeNo)
	})
	return orders, nil
}

func GetInvoiceableOrders(userId int, now int64) ([]InvoiceableOrder, error) {
	return queryInvoiceableOrders(DB, userId, nil, now)
}

func GetInvoiceSummary(userId int, now int64) (*InvoiceSummary, error) {
	orders, err := GetInvoiceableOrders(userId, now)
	if err != nil {
		return nil, err
	}
	summary := &InvoiceSummary{InvoiceableCount: len(orders)}
	for _, order := range orders {
		summary.InvoiceableCents += order.AmountCents
	}
	var invoices []Invoice
	if err := DB.Select("status", "amount_cents").
		Where("user_id = ? AND status IN ?", userId, []string{InvoiceStatusPending, InvoiceStatusIssued}).
		Find(&invoices).Error; err != nil {
		return nil, err
	}
	for _, invoice := range invoices {
		if invoice.Status == InvoiceStatusPending {
			summary.PendingCents += invoice.AmountCents
		} else {
			summary.IssuedCents += invoice.AmountCents
		}
	}
	return summary, nil
}

func GetUserInvoiceTitles(userId int) ([]InvoiceTitle, error) {
	var titles []InvoiceTitle
	err := DB.Where("user_id = ?", userId).Order("is_default DESC, id DESC").Find(&titles).Error
	return titles, err
}

func createInvoiceLicenseTx(tx *gorm.DB, titleId int, license *InvoiceLicenseFile) (int, error) {
	attachment := InvoiceAttachment{
		OwnerType:   InvoiceAttachmentOwnerTitle,
		OwnerId:     titleId,
		Kind:        InvoiceAttachmentKindLicense,
		FileName:    license.FileName,
		ContentType: license.ContentType,
		Size:        int64(len(license.Data)),
		Sha256:      license.Sha256,
		Data:        license.Data,
	}
	if err := tx.Create(&attachment).Error; err != nil {
		return 0, err
	}
	return attachment.Id, nil
}

// clearOtherDefaultInvoiceTitles keeps at most one default title per user.
func clearOtherDefaultInvoiceTitles(tx *gorm.DB, userId int, keepId int) error {
	return tx.Model(&InvoiceTitle{}).
		Where("user_id = ? AND id <> ? AND is_default = ?", userId, keepId, true).
		Update("is_default", false).Error
}

func invoiceTitleTaxIdTaken(tx *gorm.DB, userId int, taxId string, exceptId int) (bool, error) {
	var count int64
	err := tx.Model(&InvoiceTitle{}).
		Where("user_id = ? AND tax_id = ? AND id <> ?", userId, taxId, exceptId).
		Count(&count).Error
	return count > 0, err
}

func countPendingInvoicesForTitle(tx *gorm.DB, titleId int) (int64, error) {
	var count int64
	err := tx.Model(&Invoice{}).
		Where("title_id = ? AND status = ?", titleId, InvoiceStatusPending).
		Count(&count).Error
	return count, err
}

func CreateInvoiceTitle(userId int, input InvoiceTitleInput, license *InvoiceLicenseFile) (*InvoiceTitle, error) {
	input, err := normalizeInvoiceTitleInput(input)
	if err != nil {
		return nil, err
	}
	title := &InvoiceTitle{
		UserId:       userId,
		Name:         input.Name,
		TaxId:        input.TaxId,
		Address:      input.Address,
		Phone:        input.Phone,
		BankName:     input.BankName,
		BankAccount:  input.BankAccount,
		IsDefault:    input.IsDefault,
		VerifyStatus: InvoiceTitleStatusPending,
	}
	err = DB.Transaction(func(tx *gorm.DB) error {
		var count int64
		if err := tx.Model(&InvoiceTitle{}).Where("user_id = ?", userId).Count(&count).Error; err != nil {
			return err
		}
		if count >= InvoiceMaxTitlesPerUser {
			return ErrInvoiceTitleLimit
		}
		taken, err := invoiceTitleTaxIdTaken(tx, userId, input.TaxId, 0)
		if err != nil {
			return err
		}
		if taken {
			return ErrInvoiceTitleDuplicated
		}
		if count == 0 {
			title.IsDefault = true
		}
		if err := tx.Create(title).Error; err != nil {
			return err
		}
		if license != nil {
			attachmentId, err := createInvoiceLicenseTx(tx, title.Id, license)
			if err != nil {
				return err
			}
			title.LicenseAttachmentId = attachmentId
			if err := tx.Model(title).Update("license_attachment_id", attachmentId).Error; err != nil {
				return err
			}
		}
		if title.IsDefault {
			return clearOtherDefaultInvoiceTitles(tx, userId, title.Id)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	return title, nil
}

// UpdateInvoiceTitle edits a title and reports whether the edit sent it back
// to review: a change of name or tax ID, a new certificate, or any save of a
// rejected title does. Editing only the optional fields keeps verification.
func UpdateInvoiceTitle(userId int, titleId int, input InvoiceTitleInput, license *InvoiceLicenseFile) (*InvoiceTitle, bool, error) {
	input, err := normalizeInvoiceTitleInput(input)
	if err != nil {
		return nil, false, err
	}
	title := &InvoiceTitle{}
	resubmitted := false
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := lockForUpdate(tx).Where("id = ? AND user_id = ?", titleId, userId).First(title).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTitleNotFound
			}
			return err
		}
		identityChanged := input.Name != title.Name || input.TaxId != title.TaxId
		resubmitted = identityChanged || license != nil || title.VerifyStatus == InvoiceTitleStatusRejected
		if resubmitted {
			// Pending requests are issued only once this title is verified,
			// so it cannot go back to review under them.
			pending, err := countPendingInvoicesForTitle(tx, title.Id)
			if err != nil {
				return err
			}
			if pending > 0 {
				return ErrInvoiceTitleInUse
			}
		}
		if identityChanged {
			taken, err := invoiceTitleTaxIdTaken(tx, userId, input.TaxId, title.Id)
			if err != nil {
				return err
			}
			if taken {
				return ErrInvoiceTitleDuplicated
			}
		}
		updates := map[string]any{
			"name":         input.Name,
			"tax_id":       input.TaxId,
			"address":      input.Address,
			"phone":        input.Phone,
			"bank_name":    input.BankName,
			"bank_account": input.BankAccount,
			"is_default":   input.IsDefault || title.IsDefault,
		}
		if license != nil {
			if err := tx.Where("owner_type = ? AND owner_id = ?", InvoiceAttachmentOwnerTitle, title.Id).
				Delete(&InvoiceAttachment{}).Error; err != nil {
				return err
			}
			attachmentId, err := createInvoiceLicenseTx(tx, title.Id, license)
			if err != nil {
				return err
			}
			updates["license_attachment_id"] = attachmentId
		}
		if resubmitted {
			updates["verify_status"] = InvoiceTitleStatusPending
			updates["verify_method"] = ""
			updates["verified_at"] = 0
			updates["verified_by"] = 0
			updates["reject_reason"] = ""
		}
		if err := tx.Model(title).Updates(updates).Error; err != nil {
			return err
		}
		if input.IsDefault {
			return clearOtherDefaultInvoiceTitles(tx, userId, title.Id)
		}
		return nil
	})
	if err != nil {
		return nil, false, err
	}
	if err := DB.First(title, titleId).Error; err != nil {
		return nil, false, err
	}
	return title, resubmitted, nil
}

// DeleteInvoiceTitle removes a title and its certificate. Submitted requests keep
// their own buyer snapshot, but a title with pending requests stays until
// they are handled so the administrator can still review it.
func DeleteInvoiceTitle(userId int, titleId int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		title := &InvoiceTitle{}
		if err := lockForUpdate(tx).Where("id = ? AND user_id = ?", titleId, userId).First(title).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTitleNotFound
			}
			return err
		}
		pending, err := countPendingInvoicesForTitle(tx, title.Id)
		if err != nil {
			return err
		}
		if pending > 0 {
			return ErrInvoiceTitleInUse
		}
		if err := tx.Where("owner_type = ? AND owner_id = ?", InvoiceAttachmentOwnerTitle, title.Id).
			Delete(&InvoiceAttachment{}).Error; err != nil {
			return err
		}
		if err := tx.Delete(title).Error; err != nil {
			return err
		}
		if !title.IsDefault {
			return nil
		}
		var next InvoiceTitle
		err = tx.Where("user_id = ?", userId).Order("id DESC").First(&next).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil
		}
		if err != nil {
			return err
		}
		return tx.Model(&next).Update("is_default", true).Error
	})
}

func GetUserInvoiceTitleLicense(userId int, titleId int) (*InvoiceAttachment, error) {
	title := &InvoiceTitle{}
	if err := DB.Where("id = ? AND user_id = ?", titleId, userId).First(title).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceTitleNotFound
		}
		return nil, err
	}
	return loadInvoiceTitleLicense(title)
}

// loadInvoiceTitleLicense reads the certificate file of a title the caller
// has already been authorized to see.
func loadInvoiceTitleLicense(title *InvoiceTitle) (*InvoiceAttachment, error) {
	if title.LicenseAttachmentId == 0 {
		return nil, ErrInvoiceLicenseMissing
	}
	attachment := &InvoiceAttachment{}
	if err := DB.Where("id = ?", title.LicenseAttachmentId).First(attachment).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceLicenseMissing
		}
		return nil, err
	}
	if attachment.OwnerType != InvoiceAttachmentOwnerTitle || attachment.OwnerId != title.Id {
		return nil, errInvoiceLicenseOwnerMismatch
	}
	return attachment, nil
}

func newInvoiceRequestNo(now int64) string {
	timestamp := time.Unix(now, 0).In(invoiceLocation).Format("20060102150405")
	return fmt.Sprintf("INV%s%s", timestamp, strings.ToUpper(common.GetRandomString(6)))
}

// CreateInvoiceRequest links the selected orders to a new pending invoice.
// The amount is always recomputed from the orders on the server.
func CreateInvoiceRequest(userId int, input InvoiceRequestInput, now int64) (*Invoice, error) {
	setting := operation_setting.GetInvoiceSetting()
	if !setting.Enabled {
		return nil, ErrInvoiceDisabled
	}
	switch input.InvoiceType {
	case InvoiceTypeNormal:
	case InvoiceTypeSpecial:
		if !setting.SpecialInvoiceEnabled {
			return nil, ErrInvoiceSpecialUnavailable
		}
	default:
		return nil, ErrInvoiceTypeInvalid
	}
	remark := strings.TrimSpace(input.Remark)
	if utf8.RuneCountInString(remark) > invoiceRemarkMaxRunes {
		return nil, ErrInvoiceRemarkTooLong
	}
	tradeNos := make([]string, 0, len(input.TradeNos))
	for _, tradeNo := range input.TradeNos {
		tradeNo = strings.TrimSpace(tradeNo)
		if tradeNo != "" && !slices.Contains(tradeNos, tradeNo) {
			tradeNos = append(tradeNos, tradeNo)
		}
	}
	if len(tradeNos) == 0 {
		return nil, ErrInvoiceNoOrders
	}
	if len(tradeNos) > InvoiceMaxOrdersPerRequest {
		return nil, ErrInvoiceTooManyOrders
	}

	invoice := &Invoice{}
	err := DB.Transaction(func(tx *gorm.DB) error {
		// Serialize one user's submissions; the unique index on
		// invoice_items still guards SQLite, which has no row locks.
		user := &User{}
		if err := lockForUpdate(tx).Select("id", "email").Where("id = ?", userId).First(user).Error; err != nil {
			return err
		}
		if strings.TrimSpace(user.Email) == "" {
			return ErrInvoiceEmailRequired
		}
		// Locking the title orders this submission against a concurrent
		// rejection, which closes the title's pending requests.
		title := &InvoiceTitle{}
		if err := lockForUpdate(tx).Where("id = ? AND user_id = ?", input.TitleId, userId).First(title).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTitleNotFound
			}
			return err
		}
		if title.VerifyStatus == InvoiceTitleStatusRejected {
			return ErrInvoiceTitleRejected
		}
		orders, err := queryInvoiceableOrders(tx, userId, tradeNos, now)
		if err != nil {
			return err
		}
		if len(orders) != len(tradeNos) {
			return ErrInvoiceOrdersUnavailable
		}
		var amountCents int64
		for _, order := range orders {
			amountCents += order.AmountCents
		}
		*invoice = Invoice{
			UserId:           userId,
			RequestNo:        newInvoiceRequestNo(now),
			Status:           InvoiceStatusPending,
			InvoiceType:      input.InvoiceType,
			TitleId:          title.Id,
			BuyerName:        title.Name,
			BuyerTaxId:       title.TaxId,
			BuyerAddress:     title.Address,
			BuyerPhone:       title.Phone,
			BuyerBankName:    title.BankName,
			BuyerBankAccount: title.BankAccount,
			ReceiveEmail:     user.Email,
			AmountCents:      amountCents,
			ItemName:         setting.ItemName,
			UserRemark:       remark,
		}
		if err := tx.Create(invoice).Error; err != nil {
			return err
		}
		items := make([]InvoiceItem, 0, len(orders))
		for _, order := range orders {
			activeTradeNo := order.TradeNo
			items = append(items, InvoiceItem{
				InvoiceId:     invoice.Id,
				UserId:        userId,
				SourceType:    order.SourceType,
				SourceTradeNo: order.TradeNo,
				ActiveTradeNo: &activeTradeNo,
				AmountCents:   order.AmountCents,
				PaidAt:        order.PaidAt,
			})
		}
		return tx.Create(&items).Error
	})
	if err == nil {
		return invoice, nil
	}
	// A concurrent request that linked one of the orders first makes the
	// unique index reject this one; report it as the business conflict.
	var linked int64
	if countErr := DB.Model(&InvoiceItem{}).Where("active_trade_no IN ?", tradeNos).Count(&linked).Error; countErr == nil && linked > 0 {
		return nil, ErrInvoiceOrdersUnavailable
	}
	return nil, err
}

// CancelInvoiceRequest lets a user withdraw a pending request and releases
// its orders for a new request.
func CancelInvoiceRequest(userId int, invoiceId int) error {
	return DB.Transaction(func(tx *gorm.DB) error {
		invoice := &Invoice{}
		if err := lockForUpdate(tx).Where("id = ? AND user_id = ?", invoiceId, userId).First(invoice).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceNotFound
			}
			return err
		}
		result := tx.Model(&Invoice{}).
			Where("id = ? AND status = ?", invoice.Id, InvoiceStatusPending).
			Updates(map[string]any{"status": InvoiceStatusCancelled, "updated_at": common.GetTimestamp()})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvoiceNotCancellable
		}
		return releaseInvoiceItemsTx(tx, invoice.Id)
	})
}

// releaseInvoiceItemsTx frees the orders of a cancelled, rejected or voided
// request so they can be invoiced again, keeping the rows as history.
func releaseInvoiceItemsTx(tx *gorm.DB, invoiceId int) error {
	return tx.Model(&InvoiceItem{}).Where("invoice_id = ?", invoiceId).
		Update("active_trade_no", gorm.Expr("NULL")).Error
}

func GetUserInvoices(userId int, pageInfo *common.PageInfo) ([]Invoice, int64, error) {
	var invoices []Invoice
	var total int64
	query := DB.Model(&Invoice{}).Where("user_id = ?", userId)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	err := query.Order("id DESC").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).Find(&invoices).Error
	return invoices, total, err
}

func GetUserInvoiceDetail(userId int, invoiceId int) (*InvoiceDetail, error) {
	invoice := &Invoice{}
	if err := DB.Where("id = ? AND user_id = ?", invoiceId, userId).First(invoice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}
	items := []InvoiceItem{}
	if err := DB.Where("invoice_id = ?", invoice.Id).Order("paid_at DESC").Find(&items).Error; err != nil {
		return nil, err
	}
	return &InvoiceDetail{Invoice: invoice, Items: items}, nil
}
