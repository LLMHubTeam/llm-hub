package model

import (
	"errors"
	"strings"
	"unicode/utf8"

	"github.com/QuantumNous/new-api/common"

	"gorm.io/gorm"
)

// Administrator review of invoice titles and invoice requests. Phase 1 issues
// invoices by hand in the tax bureau system; these functions record the
// outcome. Every state change is a conditional update on the current status,
// so two administrators handling the same row cannot both succeed.

const (
	invoiceReasonMaxRunes = 200
	// InvoiceExportMaxRows bounds one export; narrow the filter for more.
	InvoiceExportMaxRows = 5000
	// invoiceNumberLength is the length of a digital (数电) invoice number.
	invoiceNumberLength = 20
)

var (
	ErrInvoiceReasonInvalid     error = common.NewMessage("Enter a reason, up to 200 characters")
	ErrInvoiceNumberInvalid     error = common.NewMessage("Enter the 20-digit digital invoice number")
	ErrInvoiceNumberDuplicated  error = common.NewMessage("This invoice number is already recorded on another request")
	ErrInvoiceTitleNotVerified  error = common.NewMessage("Verify the invoice title before marking the invoice as issued")
	ErrInvoiceNotPending        error = common.NewMessage("This invoice request has already been handled")
	ErrInvoiceNotVoidable       error = common.NewMessage("Only issued invoices can be voided")
	ErrInvoiceTitleNotPending   error = common.NewMessage("This invoice title has already been reviewed")
	ErrInvoiceTitleNotRejecting error = common.NewMessage("This invoice title has already been rejected")
)

type InvoiceAdminFilter struct {
	Status  string
	Keyword string
	UserId  int
	// StartTime and EndTime bound created_at; zero leaves a side open.
	StartTime int64
	EndTime   int64
}

type InvoiceTitleAdminFilter struct {
	Status  string
	Keyword string
	UserId  int
}

// AdminInvoice is an invoice request with the context an administrator needs
// in a list: the requesting account and the current review state of the
// title it was filed against.
type AdminInvoice struct {
	Invoice
	Username          string `json:"username"`
	TitleVerifyStatus string `json:"title_verify_status"`
}

type AdminInvoiceDetail struct {
	AdminInvoice
	UserEmail string        `json:"user_email"`
	Title     *InvoiceTitle `json:"title"`
	Items     []InvoiceItem `json:"items"`
}

type AdminInvoiceTitle struct {
	InvoiceTitle
	Username string `json:"username"`
}

type InvoiceAdminStats struct {
	PendingInvoices int64 `json:"pending_invoices"`
	PendingTitles   int64 `json:"pending_titles"`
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

func invoiceUsernames(userIds []int) (map[int]string, error) {
	usernames := make(map[int]string, len(userIds))
	if len(userIds) == 0 {
		return usernames, nil
	}
	var users []User
	if err := DB.Select("id", "username").Where("id IN ?", userIds).Find(&users).Error; err != nil {
		return nil, err
	}
	for _, user := range users {
		usernames[user.Id] = user.Username
	}
	return usernames, nil
}

// withInvoiceAdminContext adds the account name and the current title review
// state to each invoice.
func withInvoiceAdminContext(invoices []Invoice) ([]AdminInvoice, error) {
	userIds := make([]int, 0, len(invoices))
	titleIds := make([]int, 0, len(invoices))
	for _, invoice := range invoices {
		userIds = append(userIds, invoice.UserId)
		titleIds = append(titleIds, invoice.TitleId)
	}
	usernames, err := invoiceUsernames(userIds)
	if err != nil {
		return nil, err
	}
	titleStatuses := make(map[int]string, len(titleIds))
	if len(titleIds) > 0 {
		var titles []InvoiceTitle
		if err := DB.Select("id", "verify_status").Where("id IN ?", titleIds).Find(&titles).Error; err != nil {
			return nil, err
		}
		for _, title := range titles {
			titleStatuses[title.Id] = title.VerifyStatus
		}
	}
	result := make([]AdminInvoice, 0, len(invoices))
	for _, invoice := range invoices {
		result = append(result, AdminInvoice{
			Invoice:           invoice,
			Username:          usernames[invoice.UserId],
			TitleVerifyStatus: titleStatuses[invoice.TitleId],
		})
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
	result, err := withInvoiceAdminContext(invoices)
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
	result, err := withInvoiceAdminContext(invoices)
	return result, truncated, err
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
	title := &InvoiceTitle{}
	err = DB.Where("id = ?", invoice.TitleId).First(title).Error
	switch {
	case err == nil:
		detail.Title = title
		detail.TitleVerifyStatus = title.VerifyStatus
	case !errors.Is(err, gorm.ErrRecordNotFound):
		return nil, err
	}
	if err := DB.Where("invoice_id = ?", invoice.Id).Order("paid_at DESC").Find(&detail.Items).Error; err != nil {
		return nil, err
	}
	return detail, nil
}

func GetAdminInvoiceTitles(filter InvoiceTitleAdminFilter, pageInfo *common.PageInfo) ([]AdminInvoiceTitle, int64, error) {
	query := DB.Model(&InvoiceTitle{})
	if filter.Status != "" {
		query = query.Where("verify_status = ?", filter.Status)
	}
	if filter.UserId > 0 {
		query = query.Where("user_id = ?", filter.UserId)
	}
	if keyword := strings.TrimSpace(filter.Keyword); keyword != "" {
		query = query.Where("tax_id = ? OR name LIKE ? ESCAPE '!'",
			NormalizeInvoiceTaxId(keyword), invoiceContainsPattern(keyword))
	}
	var total int64
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var titles []InvoiceTitle
	if err := query.Order("id DESC").Limit(pageInfo.GetPageSize()).Offset(pageInfo.GetStartIdx()).
		Find(&titles).Error; err != nil {
		return nil, 0, err
	}
	userIds := make([]int, 0, len(titles))
	for _, title := range titles {
		userIds = append(userIds, title.UserId)
	}
	usernames, err := invoiceUsernames(userIds)
	if err != nil {
		return nil, 0, err
	}
	result := make([]AdminInvoiceTitle, 0, len(titles))
	for _, title := range titles {
		result = append(result, AdminInvoiceTitle{InvoiceTitle: title, Username: usernames[title.UserId]})
	}
	return result, total, nil
}

func GetInvoiceAdminStats() (*InvoiceAdminStats, error) {
	stats := &InvoiceAdminStats{}
	if err := DB.Model(&Invoice{}).Where("status = ?", InvoiceStatusPending).Count(&stats.PendingInvoices).Error; err != nil {
		return nil, err
	}
	if err := DB.Model(&InvoiceTitle{}).Where("verify_status = ?", InvoiceTitleStatusPending).Count(&stats.PendingTitles).Error; err != nil {
		return nil, err
	}
	return stats, nil
}

func GetInvoiceTitleLicenseForAdmin(titleId int) (*InvoiceAttachment, error) {
	title := &InvoiceTitle{}
	if err := DB.Where("id = ?", titleId).First(title).Error; err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return nil, ErrInvoiceTitleNotFound
		}
		return nil, err
	}
	return loadInvoiceTitleLicense(title)
}

// VerifyInvoiceTitle approves a title under review after the administrator
// has checked its business license.
func VerifyInvoiceTitle(adminId int, titleId int, now int64) (*InvoiceTitle, error) {
	title := &InvoiceTitle{}
	err := DB.Transaction(func(tx *gorm.DB) error {
		if err := tx.Where("id = ?", titleId).First(title).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTitleNotFound
			}
			return err
		}
		result := tx.Model(&InvoiceTitle{}).
			Where("id = ? AND verify_status = ?", title.Id, InvoiceTitleStatusPending).
			Updates(map[string]any{
				"verify_status": InvoiceTitleStatusVerified,
				"verify_method": "manual",
				"verified_at":   now,
				"verified_by":   adminId,
				"reject_reason": "",
				"updated_at":    now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvoiceTitleNotPending
		}
		return tx.Where("id = ?", title.Id).First(title).Error
	})
	if err != nil {
		return nil, err
	}
	return title, nil
}

// RejectInvoiceTitle rejects a title under review, or withdraws an earlier
// approval. Its pending requests are rejected with the same reason and their
// orders released, because the user cannot replace the license while they
// are open. Issued invoices are not affected. It returns the title and the
// number of requests it rejected.
func RejectInvoiceTitle(adminId int, titleId int, reason string, now int64) (*InvoiceTitle, int, error) {
	reason, err := normalizeInvoiceReason(reason)
	if err != nil {
		return nil, 0, err
	}
	title := &InvoiceTitle{}
	rejected := 0
	err = DB.Transaction(func(tx *gorm.DB) error {
		if err := lockForUpdate(tx).Where("id = ?", titleId).First(title).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return ErrInvoiceTitleNotFound
			}
			return err
		}
		result := tx.Model(&InvoiceTitle{}).
			Where("id = ? AND verify_status IN ?", title.Id,
				[]string{InvoiceTitleStatusPending, InvoiceTitleStatusVerified}).
			Updates(map[string]any{
				"verify_status": InvoiceTitleStatusRejected,
				"verify_method": "manual",
				"verified_at":   0,
				"verified_by":   adminId,
				"reject_reason": reason,
				"updated_at":    now,
			})
		if result.Error != nil {
			return result.Error
		}
		if result.RowsAffected != 1 {
			return ErrInvoiceTitleNotRejecting
		}
		var invoiceIds []int
		if err := tx.Model(&Invoice{}).
			Where("title_id = ? AND status = ?", title.Id, InvoiceStatusPending).
			Pluck("id", &invoiceIds).Error; err != nil {
			return err
		}
		for _, invoiceId := range invoiceIds {
			changed, err := closeInvoiceTx(tx, invoiceId, InvoiceStatusPending, InvoiceStatusRejected, reason, adminId, now)
			if err != nil {
				return err
			}
			if changed {
				rejected++
			}
		}
		return tx.Where("id = ?", title.Id).First(title).Error
	})
	if err != nil {
		return nil, 0, err
	}
	return title, rejected, nil
}

// closeInvoiceTx moves an invoice from one status to a closed one and
// releases its orders. It reports false when the invoice was no longer in
// the expected status.
func closeInvoiceTx(tx *gorm.DB, invoiceId int, from string, to string, reason string, adminId int, now int64) (bool, error) {
	result := tx.Model(&Invoice{}).
		Where("id = ? AND status = ?", invoiceId, from).
		Updates(map[string]any{
			"status":        to,
			"reject_reason": reason,
			"handled_by":    adminId,
			"handled_at":    now,
			"updated_at":    now,
		})
	if result.Error != nil {
		return false, result.Error
	}
	if result.RowsAffected != 1 {
		return false, nil
	}
	return true, releaseInvoiceItemsTx(tx, invoiceId)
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
// The title must be verified, and an invoice number can be recorded once.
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
		title := &InvoiceTitle{}
		err = tx.Where("id = ?", invoice.TitleId).First(title).Error
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return ErrInvoiceTitleNotVerified
		}
		if err != nil {
			return err
		}
		// The license proves the title's company; it must still be the
		// company this request was filed for.
		if title.VerifyStatus != InvoiceTitleStatusVerified || title.TaxId != invoice.BuyerTaxId {
			return ErrInvoiceTitleNotVerified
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
	if err != nil {
		return nil, err
	}
	return invoice, nil
}

// RejectInvoice turns down a pending request and releases its orders.
func RejectInvoice(adminId int, invoiceId int, reason string, now int64) (*Invoice, error) {
	return closeInvoice(adminId, invoiceId, reason, now, InvoiceStatusPending, InvoiceStatusRejected, ErrInvoiceNotPending)
}

// VoidInvoice records that an issued invoice was reversed (红冲) and releases
// its orders, so the user can request a corrected invoice while the orders
// are still inside the invoicing window.
func VoidInvoice(adminId int, invoiceId int, reason string, now int64) (*Invoice, error) {
	return closeInvoice(adminId, invoiceId, reason, now, InvoiceStatusIssued, InvoiceStatusVoided, ErrInvoiceNotVoidable)
}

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
		changed, err := closeInvoiceTx(tx, invoice.Id, from, to, reason, adminId, now)
		if err != nil {
			return err
		}
		if !changed {
			return wrongStatus
		}
		return tx.Where("id = ?", invoice.Id).First(invoice).Error
	})
	if err != nil {
		return nil, err
	}
	return invoice, nil
}
