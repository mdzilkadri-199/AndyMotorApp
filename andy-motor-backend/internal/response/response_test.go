package response

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/pagination"

	"github.com/gin-gonic/gin"
)

func perform(t *testing.T, handler gin.HandlerFunc) (*httptest.ResponseRecorder, map[string]any) {
	t.Helper()
	gin.SetMode(gin.TestMode)

	r := gin.New()
	r.GET("/x", handler)

	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/x", nil))

	var body map[string]any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatalf("response bukan JSON valid: %v (%s)", err, w.Body.String())
	}
	return w, body
}

func TestOK(t *testing.T) {
	w, body := perform(t, func(c *gin.Context) {
		OK(c, "Data berhasil diambil", gin.H{"id": 1, "name": "Contoh"})
	})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	if body["success"] != true || body["message"] != "Data berhasil diambil" {
		t.Fatalf("body = %v", body)
	}
	data, ok := body["data"].(map[string]any)
	if !ok || data["name"] != "Contoh" {
		t.Fatalf("data = %v", body["data"])
	}
	for _, key := range []string{"meta", "errors"} {
		if _, present := body[key]; present {
			t.Errorf("%q should be omitted from a plain success response", key)
		}
	}
}

func TestCreated(t *testing.T) {
	w, body := perform(t, func(c *gin.Context) {
		Created(c, "Data berhasil dibuat", gin.H{"id": 7})
	})

	if w.Code != http.StatusCreated {
		t.Fatalf("status = %d, want 201", w.Code)
	}
	if body["success"] != true {
		t.Fatalf("body = %v", body)
	}
}

func TestPaginated(t *testing.T) {
	params := pagination.Params{Page: 2, Limit: 10}
	w, body := perform(t, func(c *gin.Context) {
		Paginated(c, "Data berhasil diambil", []string{"a", "b"}, pagination.NewMeta(params, 25))
	})

	if w.Code != http.StatusOK {
		t.Fatalf("status = %d, want 200", w.Code)
	}
	meta, ok := body["meta"].(map[string]any)
	if !ok {
		t.Fatalf("meta missing: %v", body)
	}
	if meta["page"] != float64(2) || meta["limit"] != float64(10) ||
		meta["total_items"] != float64(25) || meta["total_pages"] != float64(3) {
		t.Fatalf("meta = %v", meta)
	}
	if items, ok := body["data"].([]any); !ok || len(items) != 2 {
		t.Fatalf("data = %v", body["data"])
	}
}

func TestErrorFormatAndStatusMapping(t *testing.T) {
	tests := []struct {
		name       string
		err        error
		wantStatus int
	}{
		{"bad request", apperror.BadRequest("Permintaan salah"), http.StatusBadRequest},
		{"not found", apperror.NotFound(""), http.StatusNotFound},
		{"conflict", apperror.Conflict("Kode jasa sudah digunakan"), http.StatusConflict},
		{"unauthorized", apperror.Unauthorized(""), http.StatusUnauthorized},
		{"forbidden", apperror.Forbidden(""), http.StatusForbidden},
		{"internal", errors.New("connection reset by peer"), http.StatusInternalServerError},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			w, body := perform(t, func(c *gin.Context) { Error(c, tt.err) })

			if w.Code != tt.wantStatus {
				t.Fatalf("status = %d, want %d", w.Code, tt.wantStatus)
			}
			if body["success"] != false {
				t.Errorf("success = %v, want false", body["success"])
			}
			if message, _ := body["message"].(string); message == "" {
				t.Error("message must not be empty")
			}
			if data, present := body["data"]; !present || data != nil {
				t.Errorf("data = %v (present=%v), want null", data, present)
			}
		})
	}
}

func TestErrorDoesNotLeakInternalCause(t *testing.T) {
	w, body := perform(t, func(c *gin.Context) {
		Error(c, errors.New("connection reset by peer: host=10.0.0.5 user=postgres"))
	})

	if w.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want 500", w.Code)
	}
	if body["message"] != "Terjadi kesalahan pada server" {
		t.Fatalf("message = %v", body["message"])
	}
	if strings.Contains(w.Body.String(), "10.0.0.5") || strings.Contains(w.Body.String(), "connection reset") {
		t.Fatalf("internal detail leaked: %s", w.Body.String())
	}
}

func TestErrorIncludesValidationDetails(t *testing.T) {
	_, body := perform(t, func(c *gin.Context) {
		Error(c, apperror.Validation("Data tidak valid", map[string]string{"code": "Kode jasa wajib diisi."}))
	})

	details, ok := body["errors"].(map[string]any)
	if !ok || details["code"] != "Kode jasa wajib diisi." {
		t.Fatalf("errors = %v", body["errors"])
	}
}
