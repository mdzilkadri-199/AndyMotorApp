package middleware

import (
	"fmt"
	"strings"

	"github.com/gin-gonic/gin"
)

// Logger mencetak satu baris per request beserta Request ID dan error internal
// (yang dilampirkan response.Error lewat c.Error). Query string sengaja tidak
// dicetak karena nanti bisa memuat data sensitif.
func Logger() gin.HandlerFunc {
	return gin.LoggerWithFormatter(func(p gin.LogFormatterParams) string {
		requestID, _ := p.Keys[RequestIDKey].(string)
		path, _, _ := strings.Cut(p.Path, "?")

		line := fmt.Sprintf("[API] %s | %3d | %12v | %-15s | %-7s %s | rid=%s",
			p.TimeStamp.Format("2006/01/02 15:04:05"),
			p.StatusCode, p.Latency, p.ClientIP, p.Method, path, requestID)
		if msg := strings.TrimSpace(p.ErrorMessage); msg != "" {
			line += " | " + msg
		}
		return line + "\n"
	})
}
