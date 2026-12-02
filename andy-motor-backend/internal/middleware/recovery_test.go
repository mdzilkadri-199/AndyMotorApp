package middleware

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
)

func TestRecoveryReturnsStandardErrorBody(t *testing.T) {
	gin.SetMode(gin.TestMode)
	// Gin membaca writer ini saat Recovery() dibuat; arahkan agar log panic tidak membanjiri output tes.
	previous := gin.DefaultErrorWriter
	gin.DefaultErrorWriter = io.Discard
	defer func() { gin.DefaultErrorWriter = previous }()

	r := gin.New()
	r.Use(Recovery())
	r.GET("/boom", func(c *gin.Context) { panic("boom: secret internal detail") })

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/boom", nil))

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response bukan JSON valid: %v (%s)", err, w.Body.String())
	}
	if body["success"] != false || body["message"] != "Terjadi kesalahan pada server" {
		t.Fatalf("body = %v", body)
	}
	if strings.Contains(w.Body.String(), "boom") || strings.Contains(w.Body.String(), "secret") {
		t.Fatalf("panic detail leaked: %s", w.Body.String())
	}
}
