package controller

import (
	"errors"
	"io"
	"net/http"
	"strconv"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/service"
	"github.com/QuantumNous/new-api/setting/operation_setting"

	"github.com/bytedance/gopkg/util/gopool"
	"github.com/gin-gonic/gin"
)

// Self-service invoice requests. See model/invoice.go for the rules.

const (
	invoiceLicenseFormField    = "license"
	invoiceMultipartOverhead   = 64 << 10
	invoiceMultipartMemoryHint = 1 << 20
)

type invoiceRequestPayload struct {
	TradeNos    []string `json:"trade_nos"`
	TitleId     int      `json:"title_id"`
	InvoiceType string   `json:"invoice_type"`
	Remark      string   `json:"remark"`
}

func requireInvoiceEnabled(c *gin.Context) bool {
	if !operation_setting.GetInvoiceSetting().Enabled {
		common.ApiError(c, model.ErrInvoiceDisabled)
		return false
	}
	return true
}

func GetInvoiceOverview(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	userId := c.GetInt("id")
	summary, err := model.GetInvoiceSummary(userId, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	user, err := model.GetUserById(userId, false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	setting := operation_setting.GetInvoiceSetting()
	common.ApiSuccess(c, gin.H{
		"summary":                 summary,
		"email":                   user.Email,
		"item_name":               setting.ItemName,
		"grace_days":              setting.GraceDays,
		"special_invoice_enabled": setting.SpecialInvoiceEnabled,
	})
}

func GetInvoiceableOrders(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	orders, err := model.GetInvoiceableOrders(c.GetInt("id"), common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, orders)
}

func GetInvoiceTitles(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	titles, err := model.GetUserInvoiceTitles(c.GetInt("id"))
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, titles)
}

// parseInvoiceTitleForm reads the multipart title form. The license file is
// optional here; the model decides when one is required.
func parseInvoiceTitleForm(c *gin.Context) (model.InvoiceTitleInput, *model.InvoiceLicenseFile, error) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, model.InvoiceLicenseMaxBytes+invoiceMultipartOverhead)
	if err := c.Request.ParseMultipartForm(invoiceMultipartMemoryHint); err != nil {
		var maxBytesErr *http.MaxBytesError
		if errors.As(err, &maxBytesErr) {
			return model.InvoiceTitleInput{}, nil, model.ErrInvoiceLicenseInvalid
		}
		return model.InvoiceTitleInput{}, nil, common.NewMessage("Invalid parameters")
	}
	input := model.InvoiceTitleInput{
		Name:        c.PostForm("name"),
		TaxId:       c.PostForm("tax_id"),
		Address:     c.PostForm("address"),
		Phone:       c.PostForm("phone"),
		BankName:    c.PostForm("bank_name"),
		BankAccount: c.PostForm("bank_account"),
		IsDefault:   c.PostForm("is_default") == "true",
	}
	header, err := c.FormFile(invoiceLicenseFormField)
	if errors.Is(err, http.ErrMissingFile) {
		return input, nil, nil
	}
	if err != nil {
		return input, nil, model.ErrInvoiceLicenseInvalid
	}
	file, err := header.Open()
	if err != nil {
		return input, nil, model.ErrInvoiceLicenseInvalid
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, model.InvoiceLicenseMaxBytes+1))
	if err != nil {
		return input, nil, model.ErrInvoiceLicenseInvalid
	}
	license, err := model.NewInvoiceLicenseFile(header.Filename, data)
	return input, license, err
}

func CreateInvoiceTitle(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	input, license, err := parseInvoiceTitleForm(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	title, err := model.CreateInvoiceTitle(c.GetInt("id"), input, license)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	notifyInvoiceTitleSubmitted(c, title)
	common.ApiSuccess(c, title)
}

func UpdateInvoiceTitle(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	input, license, err := parseInvoiceTitleForm(c)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	title, err := model.UpdateInvoiceTitle(c.GetInt("id"), titleId, input, license)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	// Only a new business license puts the title back in review.
	if license != nil {
		notifyInvoiceTitleSubmitted(c, title)
	}
	common.ApiSuccess(c, title)
}

func notifyInvoiceTitleSubmitted(c *gin.Context, title *model.InvoiceTitle) {
	if title.VerifyStatus != model.InvoiceTitleStatusPending {
		return
	}
	username, submitted := c.GetString("username"), *title
	gopool.Go(func() {
		service.NotifyInvoiceTitleSubmitted(username, &submitted)
	})
}

func DeleteInvoiceTitle(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	if err := model.DeleteInvoiceTitle(c.GetInt("id"), titleId); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}

func GetInvoiceTitleLicense(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	titleId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceTitleNotFound)
		return
	}
	attachment, err := model.GetUserInvoiceTitleLicense(c.GetInt("id"), titleId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	writeInvoiceAttachment(c, attachment)
}

func CreateInvoiceRequest(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	var payload invoiceRequestPayload
	if err := common.DecodeJson(c.Request.Body, &payload); err != nil {
		common.ApiErrorT(c, "Invalid parameters")
		return
	}
	invoice, err := model.CreateInvoiceRequest(c.GetInt("id"), model.InvoiceRequestInput{
		TradeNos:    payload.TradeNos,
		TitleId:     payload.TitleId,
		InvoiceType: payload.InvoiceType,
		Remark:      payload.Remark,
	}, common.GetTimestamp())
	if err != nil {
		common.ApiError(c, err)
		return
	}
	username, submitted := c.GetString("username"), *invoice
	gopool.Go(func() {
		service.NotifyInvoiceRequestSubmitted(username, &submitted)
	})
	common.ApiSuccess(c, invoice)
}

func GetUserInvoices(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	pageInfo := common.GetPageQuery(c)
	invoices, total, err := model.GetUserInvoices(c.GetInt("id"), pageInfo)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	pageInfo.SetTotal(int(total))
	pageInfo.SetItems(invoices)
	common.ApiSuccess(c, pageInfo)
}

func GetUserInvoiceDetail(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	invoiceId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceNotFound)
		return
	}
	detail, err := model.GetUserInvoiceDetail(c.GetInt("id"), invoiceId)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, detail)
}

func CancelInvoiceRequest(c *gin.Context) {
	if !requireInvoiceEnabled(c) {
		return
	}
	invoiceId, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		common.ApiError(c, model.ErrInvoiceNotFound)
		return
	}
	if err := model.CancelInvoiceRequest(c.GetInt("id"), invoiceId); err != nil {
		common.ApiError(c, err)
		return
	}
	common.ApiSuccess(c, nil)
}
