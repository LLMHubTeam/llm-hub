package middleware

import (
	"net/http"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-contrib/cors"
	"github.com/gin-gonic/gin"
)

func CORS() gin.HandlerFunc {
	config := cors.DefaultConfig()
	config.AllowAllOrigins = true
	config.AllowCredentials = true
	config.AllowMethods = []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"}
	config.AllowHeaders = []string{"*"}
	standard := cors.New(config)

	// Browsers require an explicit Authorization header for bearer requests.
	// Jantt uses a user-supplied key, so it needs no cross-origin cookies.
	const janttOrigin = "https://ahmadhassan-bted.github.io"
	jantt := cors.Config{
		AllowOrigins: []string{janttOrigin},
		AllowHeaders: []string{"Authorization", "Content-Type"},
		AllowMethods: []string{http.MethodGet},
		MaxAge:       config.MaxAge,
	}
	models := cors.New(jantt)
	jantt.AllowMethods = []string{http.MethodPost}
	chat := cors.New(jantt)

	return func(c *gin.Context) {
		var handler gin.HandlerFunc
		switch c.Request.URL.Path {
		case "/v1/models":
			handler = models
		case "/v1/chat/completions":
			handler = chat
		default:
			standard(c)
			return
		}
		if c.GetHeader("Origin") == janttOrigin {
			handler(c)
			return
		}
		// Keep shared caches from reusing the wildcard response for Jantt.
		c.Writer.Header().Add("Vary", "Origin")
		standard(c)
	}
}

func Version() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Header("X-New-Api-Version", common.Version)
		c.Next()
	}
}
