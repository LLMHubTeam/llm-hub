package service

// [LLM Hub BEGIN: Casdoor 管理的账号] -- LLM Hub

import (
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/oauth"
	"github.com/QuantumNous/new-api/setting/system_setting"
)

// CasdoorManagesAccount reports whether the account's password and email are
// managed in Casdoor: OIDC is enabled with a Casdoor URL and the account is
// linked to OIDC. Such accounts change them in Casdoor, not in LLM Hub.
func CasdoorManagesAccount(user *model.User) bool {
	return user != nil && user.OidcId != "" && system_setting.GetOIDCSettings().CasdoorAccountURL() != ""
}

// CasdoorEmailToSync returns the email an OIDC login should copy from Casdoor
// to the existing account, or "" when nothing should change. Only an address
// Casdoor reports as verified is copied, and only while Casdoor manages the
// account.
func CasdoorEmailToSync(providerUserIDColumn string, oauthUser *oauth.OAuthUser, user *model.User) string {
	if providerUserIDColumn != "oidc_id" || oauthUser == nil || !CasdoorManagesAccount(user) {
		return ""
	}
	if verified, _ := oauthUser.Extra[oauth.OIDCEmailVerifiedKey].(bool); !verified {
		return ""
	}
	email := model.NormalizeEmail(oauthUser.Email)
	if email == "" || email == model.NormalizeEmail(user.Email) {
		return ""
	}
	return email
}

// [LLM Hub END: Casdoor 管理的账号] -- LLM Hub
