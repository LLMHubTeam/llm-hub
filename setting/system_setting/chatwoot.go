package system_setting

import (
	"net/url"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/setting/config"
)

// ChatwootSettings connects the site to one Chatwoot website inbox.
// The website token is public; HMACSecret is the inbox's identity validation
// token and never leaves the server.
type ChatwootSettings struct {
	Enabled      bool   `json:"enabled"`
	BaseURL      string `json:"base_url"`
	WebsiteToken string `json:"website_token"`
	// IdentifierPrefix keeps contact identifiers of sites that share one
	// Chatwoot account apart, e.g. "llmhub:42" and "omninode:42".
	IdentifierPrefix string `json:"identifier_prefix"`
	HMACSecret       string `json:"hmac_secret"`
}

var chatwootSettings = ChatwootSettings{}

func init() {
	config.GlobalConfig.Register("chatwoot", &chatwootSettings)
}

func GetChatwootSettings() *ChatwootSettings {
	return &chatwootSettings
}

// WidgetEnabled reports whether visitors get the website widget.
func (s *ChatwootSettings) WidgetEnabled() bool {
	return s.Enabled && s.BaseURL != "" && strings.TrimSpace(s.WebsiteToken) != ""
}

// IdentityEnabled reports whether signed-in users can be identified to Chatwoot.
func (s *ChatwootSettings) IdentityEnabled() bool {
	return s.WidgetEnabled() && s.HMACSecret != "" && s.IdentifierPrefix != ""
}

// NormalizeChatwootBaseURL accepts the https:// origin of a Chatwoot
// installation and returns it without a trailing slash.
func NormalizeChatwootBaseURL(raw string) (string, error) {
	trimmed := strings.TrimSpace(raw)
	if trimmed == "" {
		return "", nil
	}
	invalid := common.NewMessage("The Chatwoot URL must be an https:// address without a path, query string or fragment")
	parsed, err := url.Parse(trimmed)
	if err != nil || parsed.Host == "" || parsed.User != nil || parsed.RawQuery != "" || parsed.Fragment != "" || parsed.Opaque != "" {
		return "", invalid
	}
	if strings.Trim(parsed.Path, "/") != "" {
		return "", invalid
	}
	hostname := parsed.Hostname()
	localhost := hostname == "localhost" || hostname == "127.0.0.1" || hostname == "::1"
	if parsed.Scheme != "https" && (parsed.Scheme != "http" || !localhost) {
		return "", invalid
	}
	return parsed.Scheme + "://" + parsed.Host, nil
}
