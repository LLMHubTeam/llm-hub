package controller

import (
	"strconv"
	"strings"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
)

// GetChatwootIdentity returns the identity the signed-in user presents to the
// Chatwoot website widget. The hash is an HMAC of the identifier keyed with the
// inbox's identity validation token, so Chatwoot can trust the identifier.
//
// The email is left out on purpose: Chatwoot merges contacts that share an
// email, and a verified setUser marks the values it carries as verified.
func GetChatwootIdentity(c *gin.Context) {
	settings := system_setting.GetChatwootSettings()
	if !settings.IdentityEnabled() {
		common.ApiErrorT(c, "Customer support chat is not configured")
		return
	}
	user, err := model.GetUserById(c.GetInt("id"), false)
	if err != nil {
		common.ApiError(c, err)
		return
	}
	identifier := settings.IdentifierPrefix + ":" + strconv.Itoa(user.Id)
	name := strings.TrimSpace(user.DisplayName)
	if name == "" {
		name = user.Username
	}
	common.ApiSuccess(c, gin.H{
		"identifier":      identifier,
		"identifier_hash": common.GenerateHMACWithKey([]byte(settings.HMACSecret), identifier),
		"name":            name,
	})
}
