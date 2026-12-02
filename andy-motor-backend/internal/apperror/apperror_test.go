package apperror

import (
	"errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestHTTPStatusMapping(t *testing.T) {
	tests := []struct {
		name string
		err  *Error
		want int
	}{
		{"bad request", BadRequest(""), http.StatusBadRequest},
		{"validation", Validation("x", map[string]string{"code": "wajib diisi"}), http.StatusUnprocessableEntity},
		{"not found", NotFound(""), http.StatusNotFound},
		{"conflict", Conflict(""), http.StatusConflict},
		{"unauthorized", Unauthorized(""), http.StatusUnauthorized},
		{"forbidden", Forbidden(""), http.StatusForbidden},
		{"internal", Internal(errors.New("x")), http.StatusInternalServerError},
		{"zero value", &Error{}, http.StatusInternalServerError},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.err.HTTPStatus(); got != tt.want {
				t.Fatalf("HTTPStatus() = %d, want %d", got, tt.want)
			}
		})
	}
}

func TestDefaultMessages(t *testing.T) {
	if got := NotFound("").Message; got != "Data tidak ditemukan" {
		t.Errorf("NotFound message = %q", got)
	}
	if got := Internal(nil).Message; got != "Terjadi kesalahan pada server" {
		t.Errorf("Internal message = %q", got)
	}
	if got := Conflict("Kode jasa sudah digunakan").Message; got != "Kode jasa sudah digunakan" {
		t.Errorf("custom message lost: %q", got)
	}
	if got := Validation("", nil).Message; got != "Data tidak valid" {
		t.Errorf("Validation message = %q", got)
	}
}

func TestFromPlainErrorIsInternalAndHidesCause(t *testing.T) {
	cause := errors.New(`pq: relation "customers" does not exist`)

	got := From(cause)

	if got.Kind != KindInternal || got.HTTPStatus() != http.StatusInternalServerError {
		t.Fatalf("kind = %v, status = %d", got.Kind, got.HTTPStatus())
	}
	if strings.Contains(got.Message, "customers") {
		t.Fatalf("cause leaked into client message: %q", got.Message)
	}
	if !errors.Is(got, cause) {
		t.Fatal("cause should remain reachable for logging")
	}
}

func TestFromKeepsWrappedAppError(t *testing.T) {
	wrapped := fmt.Errorf("service: %w", NotFound("Pelanggan tidak ditemukan"))

	got := From(wrapped)

	if got.Kind != KindNotFound || got.Message != "Pelanggan tidak ditemukan" {
		t.Fatalf("got kind=%v message=%q", got.Kind, got.Message)
	}
}

func TestWithCauseDoesNotMutateOriginal(t *testing.T) {
	base := Conflict("Kode sudah digunakan")
	cause := errors.New("duplicate key value")

	withCause := base.WithCause(cause)

	if base.Err != nil {
		t.Fatal("original error was mutated")
	}
	if !errors.Is(withCause, cause) {
		t.Fatal("cause not attached")
	}
	if withCause.Kind != KindConflict || withCause.Message != "Kode sudah digunakan" {
		t.Fatalf("kind/message changed: %+v", withCause)
	}
}
