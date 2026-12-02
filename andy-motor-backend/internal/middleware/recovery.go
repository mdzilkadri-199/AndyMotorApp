package middleware

import (
	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"

	"github.com/gin-gonic/gin"
)

// Recovery mencegah panic menghentikan server. Client menerima respons error standar;
// panic beserta stack trace hanya ditulis ke log server oleh Gin.
func Recovery() gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, _ any) {
		response.Error(c, apperror.Internal(nil))
	})
}
