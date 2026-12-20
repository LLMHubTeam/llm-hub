package controller

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/QuantumNous/new-api/model"
	"github.com/QuantumNous/new-api/setting/system_setting"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var configuredChatwoot = system_setting.ChatwootSettings{
	Enabled:          true,
	BaseURL:          "https://chat.example.com",
	WebsiteToken:     "public-website-token",
	IdentifierPrefix: "llmhub",
	HMACSecret:       "test-hmac-token",
}

func useChatwootSettings(t *testing.T, settings system_setting.ChatwootSettings) {
	t.Helper()
	current := system_setting.GetChatwootSettings()
	previous := *current
	*current = settings
	t.Cleanup(func() { *current = previous })
}

func callChatwootTestHandler(t *testing.T, handler gin.HandlerFunc, userID int) *httptest.ResponseRecorder {
	t.Helper()
	recorder := httptest.NewRecorder()
	context, _ := gin.CreateTestContext(recorder)
	context.Request = httptest.NewRequest(http.MethodGet, "/", nil)
	context.Set("id", userID)
	handler(context)
	return recorder
}

func TestGetChatwootIdentity(t *testing.T) {
	db, _ := newAuditTestDatabase(t, "sqlite", "")
	previousDB := model.DB
	model.DB = db
	t.Cleanup(func() { model.DB = previousDB })
	require.NoError(t, db.AutoMigrate(&model.User{}))
	require.NoError(t, db.Create(&model.User{Id: 42, Username: "alice", DisplayName: "Alice Liu", AffCode: "aff42"}).Error)
	require.NoError(t, db.Create(&model.User{Id: 43, Username: "bob", AffCode: "aff43"}).Error)

	withoutSecret := configuredChatwoot
	withoutSecret.HMACSecret = ""
	withoutPrefix := configuredChatwoot
	withoutPrefix.IdentifierPrefix = ""
	disabled := configuredChatwoot
	disabled.Enabled = false

	for _, tc := range []struct {
		name     string
		settings system_setting.ChatwootSettings
		userID   int
		want     map[string]any // nil when no identity may be issued
	}{
		{
			name:     "signed identifier with display name",
			settings: configuredChatwoot,
			userID:   42,
			want: map[string]any{
				"identifier": "llmhub:42",
				// HMAC-SHA256 of "llmhub:42" keyed with "test-hmac-token", computed with openssl.
				"identifier_hash": "62c8e0db7ee607629b774822e899b91abad79430804035a9da09434b527a25ae",
				"name":            "Alice Liu",
			},
		},
		{
			name:     "username when display name is empty",
			settings: configuredChatwoot,
			userID:   43,
			want: map[string]any{
				"identifier":      "llmhub:43",
				"identifier_hash": "6eb638b7300fd4f211f2843f1fb12beac4c7e24ead51ce858ae4fb40171322eb",
				"name":            "bob",
			},
		},
		{name: "no identity without the inbox secret", settings: withoutSecret, userID: 42},
		{name: "no identity without the identifier prefix", settings: withoutPrefix, userID: 42},
		{name: "no identity while the widget is disabled", settings: disabled, userID: 42},
	} {
		t.Run(tc.name, func(t *testing.T) {
			useChatwootSettings(t, tc.settings)
			var payload struct {
				Success bool           `json:"success"`
				Data    map[string]any `json:"data"`
			}
			recorder := callChatwootTestHandler(t, GetChatwootIdentity, tc.userID)
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &payload))
			assert.Equal(t, tc.want != nil, payload.Success)
			assert.Equal(t, tc.want, payload.Data)
		})
	}
}

func TestChatwootSecretStaysOnServer(t *testing.T) {
	useChatwootSettings(t, configuredChatwoot)
	previousOptionMap := common.OptionMap
	t.Cleanup(func() { common.OptionMap = previousOptionMap })
	common.OptionMap = map[string]string{
		"chatwoot.enabled":       "true",
		"chatwoot.base_url":      configuredChatwoot.BaseURL,
		"chatwoot.website_token": configuredChatwoot.WebsiteToken,
		"chatwoot.hmac_secret":   configuredChatwoot.HMACSecret,
	}

	status := callChatwootTestHandler(t, GetStatus, 0)
	var payload struct {
		Data map[string]any `json:"data"`
	}
	require.NoError(t, common.Unmarshal(status.Body.Bytes(), &payload))
	assert.Equal(t, "https://chat.example.com", payload.Data["chatwoot_base_url"])
	assert.Equal(t, "public-website-token", payload.Data["chatwoot_website_token"])
	assert.Equal(t, true, payload.Data["chatwoot_identity_enabled"])
	assert.NotContains(t, status.Body.String(), configuredChatwoot.HMACSecret)

	options := callChatwootTestHandler(t, GetOptions, 0)
	assert.Contains(t, options.Body.String(), "chatwoot.website_token")
	assert.NotContains(t, options.Body.String(), configuredChatwoot.HMACSecret)
}

func TestNormalizeChatwootBaseURL(t *testing.T) {
	for _, tc := range []struct {
		raw  string
		want string
		ok   bool
	}{
		{raw: "", want: "", ok: true},
		{raw: " https://chat.llmhub.com.cn/ ", want: "https://chat.llmhub.com.cn", ok: true},
		{raw: "http://localhost:3000", want: "http://localhost:3000", ok: true},
		{raw: "http://chat.llmhub.com.cn"},
		{raw: "https://chat.llmhub.com.cn/widget"},
		{raw: "https://chat.llmhub.com.cn/?a=1"},
		{raw: "https://user@chat.llmhub.com.cn"},
		{raw: "chat.llmhub.com.cn"},
	} {
		got, err := system_setting.NormalizeChatwootBaseURL(tc.raw)
		if !tc.ok {
			assert.Error(t, err, tc.raw)
			continue
		}
		require.NoError(t, err, tc.raw)
		assert.Equal(t, tc.want, got, tc.raw)
	}
}
