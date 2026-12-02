// Package apperror mendefinisikan error aplikasi yang membedakan pesan untuk client
// dari penyebab internal. Handler cukup meneruskan error ke response.Error.
package apperror

import (
	"errors"
	"net/http"

	"github.com/jackc/pgx/v5/pgconn"
)

type Kind int

const (
	KindInternal     Kind = iota // zero value sengaja "internal": default yang aman
	KindBadRequest               // request tidak valid (termasuk validasi field)
	KindNotFound                 // data tidak ditemukan
	KindConflict                 // data duplikat atau bentrok
	KindUnauthorized             // belum terautentikasi
	KindForbidden                // tidak punya izin
	KindValidation               // field gagal validasi (422)
)

// Error: Message dan Details aman dikirim ke client; Err adalah penyebab internal
// dan TIDAK PERNAH dikirim ke client.
type Error struct {
	Kind    Kind
	Message string
	Details map[string]string // opsional: pesan per field
	Err     error
}

func (e *Error) Error() string {
	if e.Err == nil {
		return e.Message
	}
	return e.Message + ": " + e.Err.Error()
}

func (e *Error) Unwrap() error { return e.Err }

// HTTPStatus memetakan jenis error ke status HTTP.
func (e *Error) HTTPStatus() int {
	switch e.Kind {
	case KindBadRequest:
		return http.StatusBadRequest
	case KindNotFound:
		return http.StatusNotFound
	case KindConflict:
		return http.StatusConflict
	case KindUnauthorized:
		return http.StatusUnauthorized
	case KindForbidden:
		return http.StatusForbidden
	case KindValidation:
		return http.StatusUnprocessableEntity
	default:
		return http.StatusInternalServerError
	}
}

// WithCause menyimpan penyebab internal tanpa mengubah error asli.
func (e *Error) WithCause(err error) *Error {
	clone := *e
	clone.Err = err
	return &clone
}

// New membuat error dengan pesan; pesan kosong memakai pesan default sesuai jenisnya.
func New(kind Kind, message string) *Error {
	if message == "" {
		message = defaultMessage(kind)
	}
	return &Error{Kind: kind, Message: message}
}

func BadRequest(message string) *Error   { return New(KindBadRequest, message) }
func NotFound(message string) *Error     { return New(KindNotFound, message) }
func Conflict(message string) *Error     { return New(KindConflict, message) }
func Unauthorized(message string) *Error { return New(KindUnauthorized, message) }
func Forbidden(message string) *Error    { return New(KindForbidden, message) }

// Validation adalah BadRequest dengan pesan per field.
func Validation(message string, details map[string]string) *Error {
	e := New(KindValidation, message)
	e.Details = details
	return e
}

// Internal membungkus kesalahan tak terduga. Pesan ke client selalu generik.
func Internal(cause error) *Error {
	e := New(KindInternal, "")
	e.Err = cause
	return e
}

// From mengubah error apa pun menjadi *Error. Error yang bukan *Error dianggap
// internal agar detailnya tidak bocor ke client.
func From(err error) *Error {
	var appErr *Error
	if errors.As(err, &appErr) {
		return appErr
	}
	return Internal(err)
}

// IsUniqueViolation true jika error berasal dari pelanggaran unique constraint PostgreSQL (kode 23505).
func IsUniqueViolation(err error) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == "23505"
}

func defaultMessage(kind Kind) string {
	switch kind {
	case KindBadRequest:
		return "Permintaan tidak valid"
	case KindNotFound:
		return "Data tidak ditemukan"
	case KindConflict:
		return "Data sudah ada atau bertentangan dengan data lain"
	case KindUnauthorized:
		return "Autentikasi diperlukan"
	case KindForbidden:
		return "Anda tidak memiliki izin untuk melakukan aksi ini"
	case KindValidation:
		return "Data tidak valid"
	default:
		return "Terjadi kesalahan pada server"
	}
}
