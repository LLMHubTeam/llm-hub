package middleware

import (
	"net/http"
	"runtime/debug"

	"github.com/QuantumNous/new-api/common"
	"github.com/gin-gonic/gin"
)

// [LLM Hub BEGIN: panic 响应使用本站提示，不引导到上游仓库] -- LLM Hub
// 原上游代码:
// const panicResponseMessage = "Internal server error. Please submit an issue here: https://github.com/Calcium-Ion/new-api"
// [LLM Hub END: panic 响应使用本站提示，不引导到上游仓库] -- LLM Hub

func RelayPanicRecover() gin.HandlerFunc {
	return func(c *gin.Context) {
		defer func() {
			if err := recover(); err != nil {
				common.SysLog(common.LogText("panic detected: %v", err))
				common.SysLog(common.LogText("stacktrace from panic: %s", string(debug.Stack())))
				c.JSON(http.StatusInternalServerError, gin.H{
					"error": gin.H{
						// [LLM Hub BEGIN: panic 响应不回显内部错误内容] -- LLM Hub
						// 原上游代码:
						// "message": fmt.Sprintf("Panic detected, error: %v. Please submit a issue here: https://github.com/Calcium-Ion/new-api", err),
						"message": "Internal server error, please contact administrator or support.",
						// [LLM Hub END: panic 响应不回显内部错误内容] -- LLM Hub
						"type": "llm_hub_panic", // -- LLM Hub
					},
				})
				c.Abort()
			}
		}()
		c.Next()
	}
}

// PanicRecover is the server-wide panic recovery. Gin logs the panic stack
// through common.ErrorLogWriter so it reaches the current log file.
func PanicRecover() gin.HandlerFunc {
	return gin.CustomRecoveryWithWriter(common.ErrorLogWriter, func(c *gin.Context, err any) {
		common.SysLog(common.LogText("panic detected: %v", err))
		c.JSON(http.StatusInternalServerError, gin.H{
			"error": gin.H{
				// [LLM Hub BEGIN: panic 响应不回显内部错误内容] -- LLM Hub
				// 原上游代码:
				// "message": fmt.Sprintf("Panic detected, error: %v. Please submit a issue here: https://github.com/Calcium-Ion/new-api", err),
				"message": "Internal server error, please contact administrator or support.",
				// [LLM Hub END: panic 响应不回显内部错误内容] -- LLM Hub
				"type": "llm_hub_panic", // -- LLM Hub
			},
		})
	})
}
