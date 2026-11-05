package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPanicRecoverersDoNotEchoPanicValue(t *testing.T) {
	gin.SetMode(gin.TestMode)
	for name, recoverer := range map[string]gin.HandlerFunc{
		"relay recovery":       RelayPanicRecover(),
		"server-wide recovery": PanicRecover(),
	} {
		t.Run(name, func(t *testing.T) {
			router := gin.New()
			router.Use(recoverer)
			router.GET("/boom", func(c *gin.Context) {
				panic("secret internal detail: db password=hunter2")
			})

			recorder := httptest.NewRecorder()
			router.ServeHTTP(recorder, httptest.NewRequest(http.MethodGet, "/boom", nil))

			require.Equal(t, http.StatusInternalServerError, recorder.Code)
			var response struct {
				Error struct {
					Message string `json:"message"`
					Type    string `json:"type"`
				} `json:"error"`
			}
			require.NoError(t, common.Unmarshal(recorder.Body.Bytes(), &response))
			assert.Equal(t, "llm_hub_panic", response.Error.Type)
			assert.Equal(t, "Internal server error, please contact administrator or support.", response.Error.Message)
			assert.NotContains(t, recorder.Body.String(), "hunter2")
			assert.NotContains(t, recorder.Body.String(), "secret internal detail")
			assert.NotContains(t, recorder.Body.String(), "new-api")
		})
	}
}
