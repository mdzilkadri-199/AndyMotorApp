package router

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/config"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/handler"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type fakeHealthService struct{ up bool }

func (f fakeHealthService) Check(context.Context) service.HealthReport {
	return service.HealthReport{DatabaseUp: f.up}
}

func newTestRouter(databaseUp bool) *gin.Engine {
	gin.SetMode(gin.TestMode)
	return New(config.Config{}, Handlers{
		Health: handler.NewHealthHandler(fakeHealthService{up: databaseUp}),
	})
}

func get(t *testing.T, r *gin.Engine, path string) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, path, nil))

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response bukan JSON valid: %v (%s)", err, w.Body.String())
	}
	return w, body
}

func TestHealthDatabaseUp(t *testing.T) {
	w, body := get(t, newTestRouter(true), "/api/v1/health")

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if body["status"] != "ok" || body["database"] != "connected" {
		t.Fatalf("body = %v", body)
	}
	if w.Header().Get("X-Request-ID") == "" {
		t.Error("X-Request-ID header missing")
	}
}

func TestHealthDatabaseDown(t *testing.T) {
	w, body := get(t, newTestRouter(false), "/api/v1/health")

	if w.Code != http.StatusServiceUnavailable {
		t.Fatalf("status = %d, want 503", w.Code)
	}
	if body["status"] != "error" || body["database"] != "unavailable" {
		t.Fatalf("body = %v", body)
	}
}

func TestUnknownRouteReturnsStandardError(t *testing.T) {
	w, body := get(t, newTestRouter(true), "/api/v1/tidak-ada")

	if w.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want 404", w.Code)
	}
	if body["success"] != false || body["message"] != "Endpoint tidak ditemukan" {
		t.Fatalf("body = %v", body)
	}
	if data, present := body["data"]; !present || data != nil {
		t.Fatalf("data = %v (present=%v), want null", data, present)
	}
}
