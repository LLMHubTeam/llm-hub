package service

import (
	"fmt"
	"html"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/i18n"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/relaykit/dto"
	"github.com/QuantumNous/new-api/service/authz"
)

// Invoice notices. -- LLM Hub
//
// Administrators who handle invoices hear about new requests and titles that
// wait for review; users hear the result of their requests and titles. Each
// notice goes out through the recipient's own notification method, in their
// saved language. Text a user or administrator typed is escaped for email,
// which is sent as HTML, and left as is for webhook, Bark and Gotify.

const (
	// One type for every review notice, so a burst of submissions is capped
	// by the notification limit. Each notice carries the pending totals, so
	// one that gets through stands in for the ones that were held back.
	notifyTypeInvoiceReview = "invoice_review"
	notifyTypeInvoiceResult = "invoice_result"
	notifyTypeInvoiceTitle  = "invoice_title"

	invoiceAdminPath = "/invoices"
	invoiceUserPath  = "/wallet/invoices"
)

// invoiceNotice builds a notice for one recipient. Its text is rendered once
// the recipient's language and notification method are known.
type invoiceNotice struct {
	subject string
	lines   []invoiceNoticeLine
	path    string
}

type invoiceNoticeLine struct {
	key    string
	params map[string]any
}

func (n invoiceNotice) render(lang string, notifyType string) (string, string) {
	email := notifyType == "" || notifyType == dto.NotifyTypeEmail
	lines := make([]string, 0, len(n.lines)+1)
	for _, line := range n.lines {
		params := make(map[string]any, len(line.params))
		for name, value := range line.params {
			if text, ok := value.(string); ok && email {
				value = html.EscapeString(text)
			}
			params[name] = value
		}
		lines = append(lines, i18n.Translate(lang, line.key, params))
	}
	link := PaymentReturnURL(n.path)
	if email {
		escaped := html.EscapeString(link)
		link = "<a href='" + escaped + "'>" + escaped + "</a>"
	}
	lines = append(lines, i18n.Translate(lang, i18n.MsgInvoiceNotifyLink, map[string]any{"Link": link}))

	separator := "\n"
	if email {
		separator = "<br/>"
	}
	return i18n.Translate(lang, n.subject), strings.Join(lines, separator)
}

func formatInvoiceNoticeAmount(cents int64) string {
	return fmt.Sprintf("%d.%02d", cents/100, cents%100)
}

// NotifyInvoiceRequestSubmitted tells invoice reviewers that a user submitted
// an invoice request.
func NotifyInvoiceRequestSubmitted(username string, invoice *model.Invoice) {
	notifyInvoiceReviewers(invoiceNoticeLine{key: i18n.MsgInvoiceNotifyNewRequest, params: map[string]any{
		"Username":  username,
		"RequestNo": invoice.RequestNo,
		"Amount":    formatInvoiceNoticeAmount(invoice.AmountCents),
	}})
}

// NotifyInvoiceTitleSubmitted tells invoice reviewers that a title, new or
// sent back to review by an edit, waits for review.
func NotifyInvoiceTitleSubmitted(username string, title *model.InvoiceTitle) {
	notifyInvoiceReviewers(invoiceNoticeLine{key: i18n.MsgInvoiceNotifyNewTitle, params: map[string]any{
		"Username": username,
		"Name":     title.Name,
	}})
}

// notifyInvoiceReviewers sends a review notice to each enabled administrator
// who may handle invoices and receives these notices. Until they choose, the
// root user receives them and other administrators do not.
func notifyInvoiceReviewers(event invoiceNoticeLine) {
	stats, err := model.GetInvoiceAdminStats()
	if err != nil {
		common.SysLog(common.LogText("failed to count pending invoice work: %s", err.Error()))
		return
	}
	notice := invoiceNotice{
		subject: i18n.MsgInvoiceNotifyReviewSubject,
		lines: []invoiceNoticeLine{event, {key: i18n.MsgInvoiceNotifyPending, params: map[string]any{
			"Invoices": stats.PendingInvoices,
			"Titles":   stats.PendingTitles,
		}}},
		path: invoiceAdminPath,
	}

	var users []model.User
	if err := model.DB.
		Select("id", "email", "role", "status", "setting").
		Where("status = ? AND role >= ?", common.UserStatusEnabled, common.RoleAdminUser).
		Find(&users).Error; err != nil {
		common.SysLog(common.LogText("failed to query administrators to notify: %s", err.Error()))
		return
	}
	for _, user := range users {
		setting := user.GetSetting()
		if !receivesInvoiceReviewNotice(user.Id, user.Role, setting) {
			continue
		}
		subject, content := notice.render(setting.Language, setting.NotifyType)
		if err := NotifyUser(user.Id, user.Email, setting, dto.NewNotify(notifyTypeInvoiceReview, subject, content, nil)); err != nil {
			common.SysLog(common.LogText("failed to send notice %s to user %d: %s", notifyTypeInvoiceReview, user.Id, err.Error()))
		}
	}
}

func receivesInvoiceReviewNotice(userId int, role int, setting dto.UserSetting) bool {
	if setting.InvoiceNotifyEnabled != nil {
		if !*setting.InvoiceNotifyEnabled {
			return false
		}
	} else if role != common.RoleRootUser {
		return false
	}
	return authz.Can(userId, role, authz.InvoiceManage)
}

// NotifyInvoiceIssued tells the user their invoice was issued.
func NotifyInvoiceIssued(invoice *model.Invoice) {
	notifyInvoiceOwner(invoice.UserId, notifyTypeInvoiceResult, invoice.Id, invoiceNotice{
		subject: i18n.MsgInvoiceNotifyIssuedSubject,
		lines: []invoiceNoticeLine{{key: i18n.MsgInvoiceNotifyIssued, params: map[string]any{
			"RequestNo":     invoice.RequestNo,
			"InvoiceNumber": invoice.InvoiceNumber,
			"Amount":        formatInvoiceNoticeAmount(invoice.AmountCents),
			"Email":         invoice.ReceiveEmail,
		}}},
		path: invoiceUserPath,
	})
}

// NotifyInvoiceRejected tells the user their invoice request was rejected.
func NotifyInvoiceRejected(invoice *model.Invoice) {
	notifyInvoiceOwner(invoice.UserId, notifyTypeInvoiceResult, invoice.Id, invoiceNotice{
		subject: i18n.MsgInvoiceNotifyRejectedSubject,
		lines: []invoiceNoticeLine{{key: i18n.MsgInvoiceNotifyRejected, params: map[string]any{
			"RequestNo": invoice.RequestNo,
			"Reason":    invoice.RejectReason,
		}}},
		path: invoiceUserPath,
	})
}

// NotifyInvoiceVoided tells the user their issued invoice was voided.
func NotifyInvoiceVoided(invoice *model.Invoice) {
	notifyInvoiceOwner(invoice.UserId, notifyTypeInvoiceResult, invoice.Id, invoiceNotice{
		subject: i18n.MsgInvoiceNotifyVoidedSubject,
		lines: []invoiceNoticeLine{{key: i18n.MsgInvoiceNotifyVoided, params: map[string]any{
			"RequestNo":     invoice.RequestNo,
			"InvoiceNumber": invoice.InvoiceNumber,
			"Reason":        invoice.RejectReason,
		}}},
		path: invoiceUserPath,
	})
}

// NotifyInvoiceTitleRejected tells the user their invoice title was rejected,
// and how many of their pending requests were rejected with it.
func NotifyInvoiceTitleRejected(title *model.InvoiceTitle, rejectedRequests int) {
	notice := invoiceNotice{
		subject: i18n.MsgInvoiceNotifyTitleRejectedSubject,
		lines: []invoiceNoticeLine{{key: i18n.MsgInvoiceNotifyTitleRejected, params: map[string]any{
			"Name":   title.Name,
			"Reason": title.RejectReason,
		}}},
		path: invoiceUserPath,
	}
	if rejectedRequests > 0 {
		notice.lines = append(notice.lines, invoiceNoticeLine{key: i18n.MsgInvoiceNotifyTitleRequestsRejected, params: map[string]any{
			"Total": rejectedRequests,
		}})
	}
	notifyInvoiceOwner(title.UserId, notifyTypeInvoiceTitle, title.Id, notice)
}

// notifyInvoiceOwner sends a result notice to the user. The notice type names
// the request or title, so results for different ones are limited separately.
func notifyInvoiceOwner(userId int, notifyType string, objectId int, notice invoiceNotice) {
	user := &model.User{}
	if err := model.DB.Select("id", "email", "setting").Where("id = ?", userId).First(user).Error; err != nil {
		common.SysLog(common.LogText("failed to load user %d for an invoice notice: %s", userId, err.Error()))
		return
	}
	setting := user.GetSetting()
	subject, content := notice.render(setting.Language, setting.NotifyType)
	notifyType = fmt.Sprintf("%s_%d", notifyType, objectId)
	if err := NotifyUser(user.Id, user.Email, setting, dto.NewNotify(notifyType, subject, content, nil)); err != nil {
		common.SysLog(common.LogText("failed to send notice %s to user %d: %s", notifyType, user.Id, err.Error()))
	}
}
