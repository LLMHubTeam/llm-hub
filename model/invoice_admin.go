package model

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

// Administrator handling of invoice requests. Phase 1 issues invoices by
// hand in the tax bureau system; these functions record the outcome. Every
// state change is a conditional update on the current status, so two
// administrators handling the same request cannot both succeed.

const (
	invoiceReasonMaxRunes = 200
	// InvoiceExportMaxRows bounds one export; narrow the filter for more.
	InvoiceExportMaxRows = 5000
	// invoiceNumberLength is the length of a digital (数电) invoice number.
	invoiceNumberLength = 20
)

var (
	ErrInvoiceReasonInvalid    error = common.NewMessage("Enter a reason, up to 200 characters")
	ErrInvoiceNumberInvalid    error = common.NewMessage("Enter the 20-digit digital invoice number")
	ErrInvoiceNumberDuplicated error = common.NewMessage("This invoice number is already recorded on another request")
	ErrInvoiceNotPending       error = common.NewMessage("This invoice request has already been handled")
	ErrInvoiceNotVoidable      error = common.NewMessage("Only issued invoices can be voided")
)

type InvoiceAdminFilter struct {
	Status  string
	Keyword string
	UserId  int
	// StartTime and EndTime bound created_at; zero leaves a side open.
	StartTime int64
	EndTime   int64
}

// AdminInvoice is an invoice request with the account that filed it.
type AdminInvoice struct {
	Invoice
	Username string `json:"username"`
}

type AdminInvoiceDetail struct {
	AdminInvoice
	UserEmail string `json:"user_email"`
	// Title is the title the request was filed against, for its certificate.
	// It is nil once the user has deleted the title or changed its name or
	// tax ID, because its certificate no longer belongs to this buyer.
	Title *InvoiceTitle `json:"title"`
	Items []InvoiceItem `json:"items"`
}

// invoiceContainsPattern builds a LIKE pattern that matches value anywhere,
// escaping wildcards with '!' so it works the same on every database.
func invoiceContainsPattern(value string) string {
	value = strings.ReplaceAll(value, "!", "!!")
	value = strings.ReplaceAll(value, "%", "!%")
	value = strings.ReplaceAll(value, "_", "!_")
	return "%" + value + "%"
}

func normalizeInvoiceReason(reason string) (string, error) {
	reason = strings.TrimSpace(reason)
	if reason == "" || utf8.RuneCountInString(reason) > invoiceReasonMaxRunes {
		return "", ErrInvoiceReasonInvalid
	}
	return reason, nil
}

func applyInvoiceAdminFilter(query *gorm.DB, filter InvoiceAdminFilter) *gorm.DB {
	if filter.Status != "" {
		query = query.Where("status = ?", filter.Status)
	}
	if filter.UserId > 0 {
		query = query.Where("user_id = ?", filter.UserId)
	}
	if filter.StartTime > 0 {
		query = query.Where("created_at >= ?", filter.StartTime)
	}
	if filter.EndTime > 0 {
		query = query.Where("created_at <= ?", filter.EndTime)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		taxId := NormalizeInvoiceTaxId(keyword)
		query = query.Where(
			"request_no = ? OR invoice_number = ? OR buyer_tax_id = ? OR buyer_name LIKE ? ESCAPE '!'",
			keyword, keyword, taxId, invoiceContainsPattern(keyword),
		)
	}
	return query
}

// withInvoiceUsernames adds the account name to each invoice.
func withInvoiceUsernames(invoices []Invoice) ([]AdminInvoice, error) {
	userIds := make([]int, 0, len(invoices))
	for _, invoice := range invoices {
		userIds = append(userIds, invoice.UserId)
	}
	usernames := make(map[int]string, len(userIds))
	if len(userIds) > 0 {
		var users []User
		if err := DB.Select("id", "username").Where("id IN ?", userIds).Find(&users).Error; err != nil {
			return nil, err
		}
		for _, user := range users {
			usernames[user.Id] = user.Username
		}
	}
	result := make([]AdminInvoice, 0, len(invoices))
	for _, invoice := range invoices {
		result = append(result, AdminInvoice{Invoice: invoice, Username: usernames[invoice.UserId]})
	}
	return result, nil
}

func GetAdminInvoices(filter InvoiceAdminFilter, pageInfo *common.PageInfo) ([]AdminInvoice, int64, error) {
	var total int64
	query := applyInvoiceAdminFilter(DB.Model(&Invoice{}), filter)
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var invoices []Invoice
	if err := query.Order("id DESC").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).
		Find(&invoices).Error; err != nil {
		return nil, 0, err
	}
	result, err := withInvoiceUsernames(invoices)
	return result, total, err
}

// GetAdminInvoicesForExport returns up to InvoiceExportMaxRows matching
// invoices, newest first, and whether more rows matched.
func GetAdminInvoicesForExport(filter InvoiceAdminFilter) ([]AdminInvoice, bool, error) {
	var invoices []Invoice
	if err := applyInvoiceAdminFilter(DB.Model(&Invoice{}), filter).
		Order("id DESC").Limit(InvoiceExportMaxRows + 1).Find(&invoices).Error; err != nil {
		return nil, false, err
	}
	truncated := len(invoices) > InvoiceExportMaxRows
	if truncated {
		invoices = invoices[:InvoiceExportMaxRows]
	}
	result, err := withInvoiceUsernames(invoices)
	return result, truncated, err
}

// invoiceBuyerTitle returns the title an invoice was filed against while it
// still names the invoice's buyer, or nil once it was deleted or renamed.
func invoiceBuyerTitle(invoice *Invoice) (*InvoiceTitle, error) {
	title := &InvoiceTitle{}
	err := DB.Where("id = ?", invoice.TitleId).First(title).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if title.Name != invoice.BuyerName || title.TaxId != invoice.BuyerTaxId {
		return nil, nil
	}
	return title, nil
}

func GetAdminInvoiceDetail(invoiceId int) (*AdminInvoiceDetail, error) {
	invoice := Invoice{}
	if err := DB.Where("id = ?", invoiceId).First(&invoice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}
	detail := &AdminInvoiceDetail{AdminInvoice: AdminInvoice{Invoice: invoice}, Items: []InvoiceItem{}}
	user := User{}
	err := DB.Select("id", "username", "email").Where("id = ?", invoice.UserId).First(&user).Error
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}
	detail.Username = user.Username
	detail.UserEmail = user.Email
	if detail.Title, err = invoiceBuyerTitle(&invoice); err != nil {
		return nil, err
	}
	if err := DB.Where("invoice_id = ?", invoice.Id).Order("paid_at DESC").Find(&detail.Items).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

// GetInvoiceLicenseForAdmin returns the certificate of an invoice request's
// buyer, read from the title the request was filed against.
func GetInvoiceLicenseForAdmin(invoiceId int) (*InvoiceAttachment, error) {
	invoice := &Invoice{}
	if err := DB.Where("id = ?", invoiceId).First(invoice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}
	title, err := invoiceBuyerTitle(invoice)
	if err != nil {
		return nil, err
	}
	if title == nil {
		return nil, ErrInvoiceLicenseMissing
	}
	return loadInvoiceTitleLicense(title)
}

func CountPendingInvoices() (int64, error) {
	var count int64
	err := DB.Model(&Invoice{}).Where("status = ?", InvoiceStatusPending).Count(&count).Error
	return count, err
}

func findInvoiceForAdminTx(tx *gorm.DB, invoiceId int) (*Invoice, error) {
	invoice := &Invoice{}
	if err := lockForUpdate(tx).Where("id = ?", invoiceId).First(invoice).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceNotFound
		}
		return nil, err
	}
	return invoice, nil
}

// IssueInvoice records that the invoice was issued in the tax bureau system.
// An invoice number can be recorded on one request only.
func IssueInvoice(adminId int, invoiceId int, invoiceNumber string, now int64) (*Invoice, error) {
	invoiceNumber = strings.Join(strings.Fields(invoiceNumber), "")
	if len(invoiceNumber) != invoiceNumberLength || strings.Trim(invoiceNumber, "0123456789") != "" {
		return nil, ErrInvoiceNumberInvalid
	}
	var invoice *Invoice
	err := DB.Transaction(func(tx *gorm.DB) error {
		var err error
		invoice, err = findInvoiceForAdminTx(tx, invoiceId)
		if err != nil {
			return err
		}
		if invoice.Status != InvoiceStatusPending {
			return ErrInvoiceNotPending
		}
		var used int64
		if err := tx.Model(&Invoice{}).
			Where("invoice_number = ? AND id <> ?", invoiceNumber, invoice.Id).
			Count(&used).Error; err != nil {
			return err
		}
		if used > 0 {
			return ErrInvoiceNumberDuplicated
		}
		result := tx.Model(&Invoice{}).
			Where("id = ? AND status = ?", invoice.Id, InvoiceStatusPending).
			Updates(map[string]any{
				"status":         InvoiceStatusIssued,
				"invoice_number": invoiceNumber,
				"issued_at":      now,
				"handled_by":     adminId,
				"handled_at":     now,
				"updated_at":     now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvoiceNotPending
		}
		return tx.Where("id = ?", invoice.Id).First(invoice).Error
	})
	if err == nil {
		return invoice, nil
	}
	// Another administrator who recorded the same number first makes the
	// unique index reject this write; report it as the business conflict.
	var used int64
	if countErr := DB.Model(&Invoice{}).Where("invoice_number = ? AND id <> ?", invoiceNumber, invoiceId).
		Count(&used).Error; countErr == nil && used > 0 {
		return nil, ErrInvoiceNumberDuplicated
	}
	return nil, err
}

// RejectInvoice turns down a pending request and releases its orders.
func RejectInvoice(adminId int, invoiceId int, reason string, now int64) (*Invoice, error) {
	return closeInvoice(adminId, invoiceId, reason, now, InvoiceStatusPending, InvoiceStatusRejected, ErrInvoiceNotPending)
}

// VoidInvoice records that an issued invoice was reversed (红冲) and releases
// its orders, so the user can request a corrected invoice while the orders
// are still inside the invoicing window. The invoice keeps its number.
func VoidInvoice(adminId int, invoiceId int, reason string, now int64) (*Invoice, error) {
	return closeInvoice(adminId, invoiceId, reason, now, InvoiceStatusIssued, InvoiceStatusVoided, ErrInvoiceNotVoidable)
}

// closeInvoice moves an invoice from one status to a closed one with a
// reason and releases its orders.
func closeInvoice(adminId int, invoiceId int, reason string, now int64, from string, to string, wrongStatus error) (*Invoice, error) {
	reason, err := normalizeInvoiceReason(reason)
	if err != nil {
		return nil, err
	}
	var invoice *Invoice
	err = DB.Transaction(func(tx *gorm.DB) error {
		var err error
		invoice, err = findInvoiceForAdminTx(tx, invoiceId)
		if err != nil {
			return err
		}
		result := tx.Model(&Invoice{}).
			Where("id = ? AND status = ?", invoice.Id, from).
			Updates(map[string]any{
				"status":        to,
				"reject_reason": reason,
				"handled_by":    adminId,
				"handled_at":    now,
				"updated_at":    now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return wrongStatus
		}
		if err := releaseInvoiceItemsTx(tx, invoice.Id); err != nil {
			return err
		}
		return tx.Where("id = ?", invoice.Id).First(invoice).Error
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}
