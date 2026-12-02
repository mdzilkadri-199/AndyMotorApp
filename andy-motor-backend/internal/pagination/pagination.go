// Package pagination menyediakan parsing parameter page/limit dan metadata pagination.
package pagination

import (
	"fmt"
	"strconv"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"

	"github.com/gin-gonic/gin"
)

const (
	DefaultPage  = 1
	DefaultLimit = 10
	MaxLimit     = 100
	// MaxPage mencegah overflow saat menghitung offset.
	MaxPage = 1_000_000
)

type Params struct {
	Page  int
	Limit int
}

// Offset dipakai untuk query database (OFFSET).
func (p Params) Offset() int {
	return (p.Page - 1) * p.Limit
}

// Meta dikirim di field "meta" pada response daftar data.
type Meta struct {
	Page       int   `json:"page"`
	Limit      int   `json:"limit"`
	TotalItems int64 `json:"total_items"`
	TotalPages int   `json:"total_pages"`
}

func NewMeta(p Params, totalItems int64) Meta {
	totalPages := 0
	if totalItems > 0 && p.Limit > 0 {
		totalPages = int((totalItems + int64(p.Limit) - 1) / int64(p.Limit))
	}
	return Meta{Page: p.Page, Limit: p.Limit, TotalItems: totalItems, TotalPages: totalPages}
}

// Parse membaca nilai mentah dari query string. Kosong berarti default.
// Nilai yang tidak valid ditolak dengan *apperror.Error (400) beserta detail per field.
func Parse(pageRaw, limitRaw string) (Params, error) {
	params := Params{Page: DefaultPage, Limit: DefaultLimit}
	details := map[string]string{}

	if pageRaw != "" {
		n, err := strconv.Atoi(pageRaw)
		if err != nil || n < 1 || n > MaxPage {
			details["page"] = fmt.Sprintf("page harus berupa angka antara 1 dan %d", MaxPage)
		} else {
			params.Page = n
		}
	}
	if limitRaw != "" {
		n, err := strconv.Atoi(limitRaw)
		if err != nil || n < 1 || n > MaxLimit {
			details["limit"] = fmt.Sprintf("limit harus berupa angka antara 1 dan %d", MaxLimit)
		} else {
			params.Limit = n
		}
	}

	if len(details) > 0 {
		e := apperror.BadRequest("Parameter pagination tidak valid")
		e.Details = details
		return Params{}, e
	}
	return params, nil
}

// FromContext membaca ?page= dan ?limit= dari request.
func FromContext(c *gin.Context) (Params, error) {
	return Parse(c.Query("page"), c.Query("limit"))
}
