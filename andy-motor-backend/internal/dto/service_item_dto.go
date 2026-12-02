package dto

// Active bertipe *bool supaya "tidak dikirim" bisa dibedakan dari false.
// Category opsional (boleh kosong).
type CreateServiceItemRequest struct {
	Code             string `json:"code" binding:"required,max=50"`
	Name             string `json:"name" binding:"required,min=2,max=150"`
	Category         string `json:"category" binding:"max=50"`
	EstimatedMinutes int    `json:"estimated_minutes" binding:"min=0"`
	Price            int64  `json:"price" binding:"min=0"`
	Active           *bool  `json:"active"`
}

type UpdateServiceItemRequest struct {
	Code             string `json:"code" binding:"required,max=50"`
	Name             string `json:"name" binding:"required,min=2,max=150"`
	Category         string `json:"category" binding:"max=50"`
	EstimatedMinutes int    `json:"estimated_minutes" binding:"min=0"`
	Price            int64  `json:"price" binding:"min=0"`
	Active           *bool  `json:"active"`
}
