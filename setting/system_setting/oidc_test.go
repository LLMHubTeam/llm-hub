package system_setting

import (
	"testing"

	"github.com/QuantumNous/new-api/setting/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestOIDCSettings_GetEffectiveDisplayName(t *testing.T) {
	tests := []struct {
		name        string
		displayName string
		want        string
	}{
		{name: "blank falls back to OIDC", displayName: "", want: "OIDC"},
		{name: "custom name is returned verbatim", displayName: "Acme SSO", want: "Acme SSO"},
		{name: "whitespace-only falls back to OIDC", displayName: "   ", want: "OIDC"},
		{name: "surrounding whitespace is trimmed", displayName: "  Acme SSO  ", want: "Acme SSO"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := &OIDCSettings{DisplayName: tt.displayName}
			assert.Equal(t, tt.want, s.GetEffectiveDisplayName())
		})
	}
}

func TestOIDCSettings_DisplayNamePersistenceRoundTrip(t *testing.T) {
	settings := &OIDCSettings{DisplayName: "  Acme SSO  "}
	manager := config.NewConfigManager()
	manager.Register("oidc", settings)

	saved := make(map[string]string)
	require.NoError(t, manager.SaveToDB(func(key, value string) error {
		saved[key] = value
		return nil
	}))
	require.Equal(t, "  Acme SSO  ", saved["oidc.display_name"])

	settings.DisplayName = ""
	require.NoError(t, manager.LoadFromDB(saved))
	assert.Equal(t, "  Acme SSO  ", settings.DisplayName)
	assert.Equal(t, "Acme SSO", settings.GetEffectiveDisplayName())
}

// [LLM Hub BEGIN: Casdoor 地址] -- LLM Hub
func TestNormalizeCasdoorURL(t *testing.T) {
	tests := []struct {
		raw     string
		want    string
		wantErr bool
	}{
		{raw: "", want: ""},
		{raw: "  https://auth.example.com/  ", want: "https://auth.example.com"},
		{raw: "https://example.com/casdoor/", want: "https://example.com/casdoor"},
		{raw: "https://auth.example.com:8443", want: "https://auth.example.com:8443"},
		{raw: "http://localhost:8000", want: "http://localhost:8000"},
		{raw: "http://auth.example.com", wantErr: true},
		{raw: "javascript:alert(1)", wantErr: true},
		{raw: "auth.example.com", wantErr: true},
		{raw: "https://user:secret@auth.example.com", wantErr: true},
		{raw: "https://auth.example.com/?next=https://evil.example", wantErr: true},
		{raw: "https://auth.example.com/#fragment", wantErr: true},
	}
	for _, tt := range tests {
		t.Run(tt.raw, func(t *testing.T) {
			got, err := NormalizeCasdoorURL(tt.raw)
			if tt.wantErr {
				require.EqualError(t, err, "The Casdoor URL must be an https:// address without a query string or fragment")
				return
			}
			require.NoError(t, err)
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestOIDCSettings_CasdoorAccountURL(t *testing.T) {
	tests := []struct {
		name     string
		settings OIDCSettings
		want     string
	}{
		{name: "enabled OIDC with a Casdoor URL", settings: OIDCSettings{Enabled: true, CasdoorURL: "https://auth.example.com/"}, want: "https://auth.example.com/account"},
		{name: "disabled OIDC", settings: OIDCSettings{CasdoorURL: "https://auth.example.com"}, want: ""},
		{name: "no Casdoor URL", settings: OIDCSettings{Enabled: true}, want: ""},
		{name: "invalid stored URL", settings: OIDCSettings{Enabled: true, CasdoorURL: "http://auth.example.com"}, want: ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			assert.Equal(t, tt.want, tt.settings.CasdoorAccountURL())
		})
	}
}

// [LLM Hub END: Casdoor 地址] -- LLM Hub
