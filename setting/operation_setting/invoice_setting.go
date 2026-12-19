package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

// InvoiceSetting configures self-service invoice requests (数电发票).
type InvoiceSetting struct {
	Enabled bool `json:"enabled"`
	// EnabledAt is recorded by the server the first time the feature is
	// enabled. Only orders paid at or after it can be invoiced by users.
	EnabledAt int64 `json:"enabled_at"`
	// GraceDays extends the calendar-year window: an order paid in year Y can
	// be invoiced until January 1 of Y+1 (Asia/Shanghai) plus GraceDays.
	GraceDays             int    `json:"grace_days"`
	ItemName              string `json:"item_name"`
	SpecialInvoiceEnabled bool   `json:"special_invoice_enabled"`
}

const (
	InvoiceEnabledOptionKey   = "invoice_setting.enabled"
	InvoiceEnabledAtOptionKey = "invoice_setting.enabled_at"
	InvoiceGraceDaysOptionKey = "invoice_setting.grace_days"
	InvoiceItemNameOptionKey  = "invoice_setting.item_name"

	InvoiceMaxGraceDays    = 365
	InvoiceItemNameMaxRune = 100
)

var invoiceSetting = InvoiceSetting{
	Enabled:               false,
	GraceDays:             31,
	ItemName:              "*生产生活服务*技术服务费",
	SpecialInvoiceEnabled: true,
}

func init() {
	config.GlobalConfig.Register("invoice_setting", &invoiceSetting)
}

func GetInvoiceSetting() *InvoiceSetting {
	return &invoiceSetting
}
