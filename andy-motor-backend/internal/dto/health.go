// Package dto berisi bentuk request/response API yang terpisah dari model database.
// DTO fitur bisnis ditambahkan bersama fiturnya mulai B6.
package dto

type HealthResponse struct {
	Status   string `json:"status"`
	Database string `json:"database"`
}
