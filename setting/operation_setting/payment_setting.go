package operation_setting

import "github.com/QuantumNous/new-api/setting/config"

type PaymentSetting struct {
	// [LLM Hub BEGIN: 充值金额选项与折扣小数支持] -- LLM Hub
	// 原上游代码:
	// 	AmountOptions  []int           `json:"amount_options"`
	// 	AmountDiscount map[int]float64 `json:"amount_discount"` // 充值金额对应的折扣，例如 100 元 0.9 表示 100 元充值享受 9 折优惠
	AmountOptions  []float64          `json:"amount_options"`
	AmountDiscount map[string]float64 `json:"amount_discount"` // 充值金额对应的折扣，key 为 USD 金额字符串（如 "1.25"、"100"），value 为折扣率
	// [LLM Hub END: 充值金额选项与折扣小数支持] -- LLM Hub

	ComplianceConfirmed    bool   `json:"compliance_confirmed"`
	ComplianceTermsVersion string `json:"compliance_terms_version"`
	ComplianceConfirmedAt  int64  `json:"compliance_confirmed_at"`
	ComplianceConfirmedBy  int    `json:"compliance_confirmed_by"`
	ComplianceConfirmedIP  string `json:"compliance_confirmed_ip"`
}

const CurrentComplianceTermsVersion = "v1"

// 默认配置
// [LLM Hub BEGIN: 默认充值选项浮点支持] -- LLM Hub
// 原上游代码:
//
//	var paymentSetting = PaymentSetting{
//		AmountOptions:  []int{10, 20, 50, 100, 200, 500},
//		AmountDiscount: map[int]float64{},
//	}
var paymentSetting = PaymentSetting{
	AmountOptions:  []float64{10, 20, 50, 100, 200, 500},
	AmountDiscount: map[string]float64{},
}

// [LLM Hub END: 默认充值选项浮点支持] -- LLM Hub

func init() {
	// 注册到全局配置管理器
	config.GlobalConfig.Register("payment_setting", &paymentSetting)
}

func GetPaymentSetting() *PaymentSetting {
	return &paymentSetting
}

func IsPaymentComplianceConfirmed() bool {
	return paymentSetting.ComplianceConfirmed &&
		paymentSetting.ComplianceTermsVersion == CurrentComplianceTermsVersion
}
