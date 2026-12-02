package middleware

import (
	"context"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/auth"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"

	"github.com/gin-gonic/gin"
)

type fakeAuthenticator struct {
	principal auth.Principal
	err       error
}

func (f fakeAuthenticator) Authenticate(context.Context, string) (auth.Principal, error) {
	return f.principal, f.err
}

func newAuthTestRouter(a Authenticator, roles ...model.Role) *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	handlers := []gin.HandlerFunc{Auth(a)}
	if len(roles) > 0 {
		handlers = append(handlers, RequireRole(roles...))
	}
	handlers = append(handlers, func(c *gin.Context) { c.Status(http.StatusOK) })
	r.GET("/protected", handlers...)
	return r
}

func doRequest(r *gin.Engine, authHeader string) int {
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	if authHeader != "" {
		req.Header.Set("Authorization", authHeader)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w.Code
}

func TestAuthMiddleware(t *testing.T) {
	ok := fakeAuthenticator{principal: auth.Principal{UserID: 1, Role: model.RoleKasir}}
	bad := fakeAuthenticator{err: apperror.Unauthorized("")}

	tests := []struct {
		name   string
		authn  fakeAuthenticator
		header string
		want   int
	}{
		{"tanpa header", ok, "", http.StatusUnauthorized},
		{"skema salah", ok, "Basic abc", http.StatusUnauthorized},
		{"token kosong", ok, "Bearer ", http.StatusUnauthorized},
		{"token ditolak", bad, "Bearer abc", http.StatusUnauthorized},
		{"token valid", ok, "Bearer abc", http.StatusOK},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := doRequest(newAuthTestRouter(tt.authn), tt.header); got != tt.want {
				t.Fatalf("status = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	kasir := fakeAuthenticator{principal: auth.Principal{UserID: 1, Role: model.RoleKasir}}
	admin := fakeAuthenticator{principal: auth.Principal{UserID: 2, Role: model.RoleAdmin}}

	if got := doRequest(newAuthTestRouter(kasir, model.RoleAdmin), "Bearer abc"); got != http.StatusForbidden {
		t.Fatalf("kasir -> status = %d, want 403", got)
	}
	if got := doRequest(newAuthTestRouter(admin, model.RoleAdmin), "Bearer abc"); got != http.StatusOK {
		t.Fatalf("admin -> status = %d, want 200", got)
	}
}
