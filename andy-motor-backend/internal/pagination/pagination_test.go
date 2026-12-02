package pagination

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"

	"github.com/gin-gonic/gin"
)

func TestParseDefaults(t *testing.T) {
	p, err := Parse("", "")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Page != DefaultPage || p.Limit != DefaultLimit {
		t.Fatalf("params = %+v, want defaults", p)
	}
}

func TestParseValidAndOffset(t *testing.T) {
	p, err := Parse("3", "25")
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Page != 3 || p.Limit != 25 {
		t.Fatalf("params = %+v", p)
	}
	if p.Offset() != 50 {
		t.Fatalf("offset = %d, want 50", p.Offset())
	}
}

func TestParseInvalid(t *testing.T) {
	tests := []struct {
		name, page, limit string
		wantFields        []string
	}{
		{"page zero", "0", "", []string{"page"}},
		{"page negative", "-1", "", []string{"page"}},
		{"page not a number", "abc", "", []string{"page"}},
		{"page too large", "1000001", "", []string{"page"}},
		{"limit zero", "", "0", []string{"limit"}},
		{"limit negative", "", "-5", []string{"limit"}},
		{"limit not a number", "", "x", []string{"limit"}},
		{"limit above max", "", "101", []string{"limit"}},
		{"both invalid", "0", "0", []string{"page", "limit"}},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := Parse(tt.page, tt.limit)

			var appErr *apperror.Error
			if !errors.As(err, &appErr) {
				t.Fatalf("expected *apperror.Error, got %v", err)
			}
			if appErr.Kind != apperror.KindBadRequest {
				t.Fatalf("kind = %v, want bad request", appErr.Kind)
			}
			for _, field := range tt.wantFields {
				if appErr.Details[field] == "" {
					t.Errorf("missing detail for %q: %v", field, appErr.Details)
				}
			}
		})
	}
}

func TestNewMeta(t *testing.T) {
	tests := []struct {
		params    Params
		total     int64
		wantPages int
	}{
		{Params{Page: 1, Limit: 10}, 0, 0},
		{Params{Page: 1, Limit: 10}, 1, 1},
		{Params{Page: 1, Limit: 10}, 10, 1},
		{Params{Page: 1, Limit: 10}, 21, 3},
		{Params{Page: 2, Limit: 10}, 20, 2},
	}
	for _, tt := range tests {
		meta := NewMeta(tt.params, tt.total)
		if meta.TotalPages != tt.wantPages || meta.TotalItems != tt.total {
			t.Errorf("NewMeta(%+v, %d) = %+v, want %d pages", tt.params, tt.total, meta, tt.wantPages)
		}
	}
}

func TestFromContextReadsQueryString(t *testing.T) {
	gin.SetMode(gin.TestMode)
	c, _ := gin.CreateTestContext(httptest.NewRecorder())
	c.Request = httptest.NewRequest(http.MethodGet, "/?page=2&limit=5", nil)

	p, err := FromContext(c)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if p.Page != 2 || p.Limit != 5 {
		t.Fatalf("params = %+v, want page 2 limit 5", p)
	}
}
