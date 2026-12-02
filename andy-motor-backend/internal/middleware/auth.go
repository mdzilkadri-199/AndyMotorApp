package middleware

import (
	"context"
	"slices"
	"strings"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/auth"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/response"

	"github.com/gin-gonic/gin"
)

type Authenticator interface {
	Authenticate(ctx context.Context, token string) (auth.Principal, error)
}

const contextKeyPrincipal = "principal"

func Auth(authenticator Authenticator) gin.HandlerFunc {
	return func(c *gin.Context) {
		authHeader := c.GetHeader("Authorization")
		if authHeader == "" {
			response.Error(c, apperror.Unauthorized("Token autentikasi tidak ditemukan"))
			c.Abort()
			return
		}

		parts := strings.SplitN(authHeader, " ", 2)
		// Pastikan format benar dan token tidak kosong setelah 'Bearer '
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
			response.Error(c, apperror.Unauthorized("Format token Authorization salah"))
			c.Abort()
			return
		}

		principal, err := authenticator.Authenticate(c.Request.Context(), parts[1])
		if err != nil {
			response.Error(c, err)
			c.Abort()
			return
		}

		c.Set(contextKeyPrincipal, principal)
		c.Next()
	}
}

func RequireRole(allowedRoles ...model.Role) gin.HandlerFunc {
	return func(c *gin.Context) {
		principal, ok := CurrentUser(c)
		if !ok {
			response.Error(c, apperror.Unauthorized("Autentikasi diperlukan"))
			c.Abort()
			return
		}

		if len(allowedRoles) > 0 && !slices.Contains(allowedRoles, principal.Role) {
			response.Error(c, apperror.Forbidden("Anda tidak memiliki izin untuk mengakses resource ini"))
			c.Abort()
			return
		}

		c.Next()
	}
}

func CurrentUser(c *gin.Context) (auth.Principal, bool) {
	p, ok := c.Get(contextKeyPrincipal)
	if !ok {
		return auth.Principal{}, false
	}
	principal, ok := p.(auth.Principal)
	return principal, ok
}
