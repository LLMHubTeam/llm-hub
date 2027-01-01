package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJanttRelayCORS(t *testing.T) {
	const origin = "https://ahmadhassan-bted.github.io"
	router := gin.New()
	router.Use(CORS())
	for _, route := range []struct{ method, path string }{
		{http.MethodGet, "/v1/models"},
		{http.MethodPost, "/v1/chat/completions"},
	} {
		router.Handle(route.method, route.path, func(c *gin.Context) {
			if c.GetHeader("Authorization") != "Bearer test-only" {
				c.AbortWithStatus(http.StatusUnauthorized)
				return
			}
			c.Status(http.StatusOK)
		})
		t.Run(route.path, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodOptions, route.path, nil)
			req.Header.Set("Origin", origin)
			req.Header.Set("Access-Control-Request-Method", route.method)
			req.Header.Set("Access-Control-Request-Headers", "authorization,content-type")
			res := httptest.NewRecorder()
			router.ServeHTTP(res, req)
			require.Equal(t, http.StatusNoContent, res.Code)
			assert.Equal(t, origin, res.Header().Get("Access-Control-Allow-Origin"))
			assert.Empty(t, res.Header().Get("Access-Control-Allow-Credentials"))
			assert.Equal(t, route.method, res.Header().Get("Access-Control-Allow-Methods"))
			assert.Equal(t, "Authorization,Content-Type", res.Header().Get("Access-Control-Allow-Headers"))
			assert.Contains(t, res.Header().Values("Vary"), "Origin")

			for _, auth := range []struct {
				value  string
				status int
			}{
				{"", http.StatusUnauthorized},
				{"Bearer invalid", http.StatusUnauthorized},
				{"Bearer test-only", http.StatusOK},
			} {
				req := httptest.NewRequest(route.method, route.path, nil)
				req.Header.Set("Origin", origin)
				req.Header.Set("Authorization", auth.value)
				res := httptest.NewRecorder()
				router.ServeHTTP(res, req)
				require.Equal(t, auth.status, res.Code)
				assert.Equal(t, origin, res.Header().Get("Access-Control-Allow-Origin"))
				assert.Empty(t, res.Header().Get("Access-Control-Allow-Credentials"))
				assert.Contains(t, res.Header().Values("Vary"), "Origin")
			}
		})
	}
}

func TestJanttCORSDoesNotExtendToOtherOriginsOrRoutes(t *testing.T) {
	router := gin.New()
	router.Use(CORS())
	for _, tc := range []struct{ origin, path string }{
		{"https://ahmadhassan-bted.github.io.example.org", "/v1/models"},
		{"https://other.github.io", "/v1/chat/completions"},
		{"http://ahmadhassan-bted.github.io", "/v1/models"},
		{"https://ahmadhassan-bted.github.io", "/v1/models/other"},
		{"https://ahmadhassan-bted.github.io", "/v1/responses"},
	} {
		req := httptest.NewRequest(http.MethodOptions, tc.path, nil)
		req.Header.Set("Origin", tc.origin)
		req.Header.Set("Access-Control-Request-Method", http.MethodGet)
		req.Header.Set("Access-Control-Request-Headers", "authorization")
		res := httptest.NewRecorder()
		router.ServeHTTP(res, req)
		require.Equal(t, http.StatusNoContent, res.Code)
		assert.Equal(t, "*", res.Header().Get("Access-Control-Allow-Origin"))
		assert.Equal(t, "*", res.Header().Get("Access-Control-Allow-Headers"))
		if tc.path == "/v1/models" || tc.path == "/v1/chat/completions" {
			assert.Contains(t, res.Header().Values("Vary"), "Origin")
		}
	}
}
