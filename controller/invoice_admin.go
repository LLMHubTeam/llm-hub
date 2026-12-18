package controller

import (
	"mime"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"

	"github.com/bytedance/gopkg/util/gopool"
	"github.com/gin-gonic/gin"
)

// Administrator review of invoice titles and requests. These routes work
// whether or not the user-facing feature is enabled, so requests that were
// submitted before it was switched off can still be handled.

type invoiceIssuePayload struct {
	InvoiceNumber string `json:"invoice_number"`
}

type invoiceReasonPayload struct {
	Reason string `json:"reason"`
}

func invoiceAdminFilterFromQuery(c *gin.Context) model.InvoiceAdminFilter {
	userId, _ := strconv.Atoi(c.Query("user_id"))
	startTime, _ := strconv.ParseInt(c.Query("start_time"), 10, 64)
	endTime, _ := strconv.ParseInt(c.Query("end_time"), 10, 64)
	return model.InvoiceAdminFilter{
		Status:    c.Query("status"),
		Keyword:   c.Query("keyword"),
		UserId:    userId,
		StartTime: startTime,
		EndTime:   endTime,
	}
}

func GetInvoiceAdminStats(c *gin.Context) {
	stats, err := model.GetInvoiceAdminStats()
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, stats)
}

func GetAdminInvoices(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	invoices, total, err := model.GetAdminInvoices(invoiceAdminFilterFromQuery(c), pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(invoices)
	common.ApiSuccess(c, pageInfo)
}

func ExportAdminInvoices(c *gin.Context) {
	invoices, truncated, err := model.GetAdminInvoicesForExport(invoiceAdminFilterFromQuery(c))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, gin.H{"items": invoices, "truncated": truncated})
}

func GetAdminInvoiceDetail(c *gin.Context) {
	invoiceId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceNotFound)
		return
	}
	detail, err := model.GetAdminInvoiceDetail(invoiceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, detail)
}

func IssueAdminInvoice(c *gin.Context) {
	invoiceId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceNotFound)
		return
	}
	var payload invoiceIssuePayload
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	invoice, err := model.IssueInvoice(c.GetInt("id"), invoiceId, payload.InvoiceNumber, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, invoice.UserId, "invoice.issue", map[string]any{
		"id":             invoice.Id,
		"request_no":     invoice.RequestNo,
		"invoice_number": invoice.InvoiceNumber,
		"amount_cents":   invoice.AmountCents,
	})
	issued := *invoice
	gopool.Go(func() { service.NotifyInvoiceIssued(&issued) })
	common.ApiSuccess(c, invoice)
}

// closeAdminInvoice rejects or voids an invoice request with a reason.
func closeAdminInvoice(c *gin.Context, action string, apply func(adminId, invoiceId int, reason string, now int64) (*model.Invoice, error), notify func(*model.Invoice)) {
	invoiceId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceNotFound)
		return
	}
	var payload invoiceReasonPayload
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	invoice, err := apply(c.GetInt("id"), invoiceId, payload.Reason, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, invoice.UserId, action, map[string]any{
		"id":             invoice.Id,
		"request_no":     invoice.RequestNo,
		"invoice_number": invoice.InvoiceNumber,
		"amount_cents":   invoice.AmountCents,
		"reason":         invoice.RejectReason,
	})
	closed := *invoice
	gopool.Go(func() { notify(&closed) })
	common.ApiSuccess(c, invoice)
}

func RejectAdminInvoice(c *gin.Context) {
	closeAdminInvoice(c, "invoice.reject", model.RejectInvoice, service.NotifyInvoiceRejected)
}

func VoidAdminInvoice(c *gin.Context) {
	closeAdminInvoice(c, "invoice.void", model.VoidInvoice, service.NotifyInvoiceVoided)
}

func GetAdminInvoiceTitles(c *gin.Context) {
	pageInfo := common.GetPageQuery(c)
	userId, _ := strconv.Atoi(c.Query("user_id"))
	titles, total, err := model.GetAdminInvoiceTitles(model.InvoiceTitleAdminFilter{
		Status:  c.Query("status"),
		Keyword: c.Query("keyword"),
		UserId:  userId,
	}, pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(titles)
	common.ApiSuccess(c, pageInfo)
}

func GetAdminInvoiceTitleLicense(c *gin.Context) {
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	attachment, err := model.GetInvoiceTitleLicenseForAdmin(titleId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	writeInvoiceAttachment(c, attachment)
}

// writeInvoiceAttachment serves an uploaded file as a download that the
// browser must not sniff or run as a page.
func writeInvoiceAttachment(c *gin.Context, attachment *model.InvoiceAttachment) {
	c.Header("Content-Disposition", mime.FormatMediaType("attachment", map[string]string{"filename": attachment.FileName}))
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Security-Policy", "sandbox")
	c.Data(http.StatusOK, attachment.ContentType, attachment.Data)
}

func VerifyAdminInvoiceTitle(c *gin.Context) {
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	title, err := model.VerifyInvoiceTitle(c.GetInt("id"), titleId, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, title.UserId, "invoice.title_verify", map[string]any{
		"id":     title.Id,
		"name":   title.Name,
		"tax_id": title.TaxId,
	})
	common.ApiSuccess(c, title)
}

func RejectAdminInvoiceTitle(c *gin.Context) {
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	var payload invoiceReasonPayload
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	title, rejectedRequests, err := model.RejectInvoiceTitle(c.GetInt("id"), titleId, payload.Reason, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	recordManageAuditFor(c, title.UserId, "invoice.title_reject", map[string]any{
		"id":     title.Id,
		"name":   title.Name,
		"tax_id": title.TaxId,
		"total":  rejectedRequests,
		"reason": title.RejectReason,
	})
	rejected := *title
	gopool.Go(func() { service.NotifyInvoiceTitleRejected(&rejected, rejectedRequests) })
	common.ApiSuccess(c, gin.H{"title": title, "rejected_requests": rejectedRequests})
}
