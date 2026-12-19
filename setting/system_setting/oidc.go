package system_setting

import (
	"net/url" // -- LLM Hub
	"strings"

	"github.com/QuantumNous/new-api/common" // -- LLM Hub
	"github.com/QuantumNous/new-api/setting/config"
)

type OIDCSettings struct {
	Enabled               bool   `json:"enabled"`
	DisplayName           string `json:"display_name"`
	ClientId              string `json:"client_id"`
	ClientSecret          string `json:"client_secret"`
	WellKnown             string `json:"well_known"`
	AuthorizationEndpoint string `json:"authorization_endpoint"`
	TokenEndpoint         string `json:"token_endpoint"`
	UserInfoEndpoint      string `json:"user_info_endpoint"`
	// [LLM Hub BEGIN: Casdoor 地址] -- LLM Hub
	// CasdoorURL is the Casdoor site behind this OIDC provider, for example
	// https://auth.example.com. When OIDC is enabled and it is set, users
	// linked to OIDC change their password in Casdoor instead of LLM Hub.
	CasdoorURL string `json:"casdoor_url"`
	// [LLM Hub END: Casdoor 地址] -- LLM Hub
}

// 默认配置
var defaultOIDCSettings = OIDCSettings{}

func init() {
	// 注册到全局配置管理器
	config.GlobalConfig.Register("oidc", &defaultOIDCSettings)
}

func GetOIDCSettings() *OIDCSettings {
	return &defaultOIDCSettings
}

// GetEffectiveDisplayName returns the admin-configured display name, or the
// literal "OIDC" when none has been set. Centralizing this fallback keeps the
// default in one place for both the OAuth provider name and the public
// status payload.
func (s *OIDCSettings) GetEffectiveDisplayName() string {
	if trimmed := strings.TrimSpace(s.DisplayName); trimmed != "" {
		return trimmed
	}
	return "OIDC"
}

// [LLM Hub BEGIN: Casdoor 地址] -- LLM Hub

// NormalizeCasdoorURL validates an administrator-entered Casdoor address and
// returns it without a trailing slash. An empty value clears the setting. The
// address is opened in users' browsers, so only https is accepted (http only
// for localhost) and credentials, query strings and fragments are rejected.
func NormalizeCasdoorURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	invalid := common.NewMessage("The Casdoor URL must be an https:// address without a query string or fragment")
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return "", invalid
	}
	hostname := parsed.Hostname()
	localhost := hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1"
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !localhost) {
		return "", invalid
	}
	return strings.TrimRight(parsed.Scheme+"://"+parsed.Host+parsed.EscapedPath(), "/"), nil
}

// CasdoorAccountURL is the Casdoor account page where OIDC-linked users change
// their password, or "" when OIDC is disabled or no Casdoor URL is set.
func (s *OIDCSettings) CasdoorAccountURL() string {
	base, err := NormalizeCasdoorURL(s.CasdoorURL)
	if !s.Enabled || err != nil || base == "" {
		return ""
	}
	return base + "/account"
}

// [LLM Hub END: Casdoor 地址] -- LLM Hub
