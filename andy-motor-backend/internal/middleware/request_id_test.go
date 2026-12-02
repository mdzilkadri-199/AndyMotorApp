package middleware

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/gin-gonic/gin"
)

func newRequestIDRouter() *gin.Engine {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(RequestID())
	r.GET("/ping", func(c *gin.Context) { c.String(http.StatusOK, c.GetString(RequestIDKey)) })
	return r
}

func requestWithID(t *testing.T, id string) *httptest.ResponseRecorder {
	t.Helper()
	req := httptest.NewRequest(http.MethodGet, "/ping", nil)
	if id != "" {
		req.Header.Set(RequestIDHeader, id)
	}
	w := httptest.NewRecorder()
	newRequestIDRouter().ServeHTTP(w, req)
	return w
}

func TestRequestIDGeneratedWhenMissing(t *testing.T) {
	w := requestWithID(t, "")

	id := w.Header().Get(RequestIDHeader)
	if len(id) != 16 {
		t.Fatalf("generated id = %q, want 16 hex chars", id)
	}
	if w.Body.String() != id {
		t.Fatalf("context id %q differs from header id %q", w.Body.String(), id)
	}
}

func TestRequestIDKeepsValidIncomingID(t *testing.T) {
	w := requestWithID(t, "abc-123_X")

	if got := w.Header().Get(RequestIDHeader); got != "abc-123_X" {
		t.Fatalf("id = %q, want abc-123_X", got)
	}
}

func TestRequestIDReplacesUnsafeIncomingID(t *testing.T) {
	w := requestWithID(t, "has spaces & symbols!")

	id := w.Header().Get(RequestIDHeader)
	if id == "has spaces & symbols!" || len(id) != 16 {
		t.Fatalf("unsafe id was not replaced: %q", id)
	}
}
