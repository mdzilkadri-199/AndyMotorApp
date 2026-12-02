package dto

type CreateCustomerRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=100"`
	Phone   string `json:"phone" binding:"omitempty,min=10,max=30"`
	Address string `json:"address"`
	Email   string `json:"email" binding:"omitempty,email"`
}

type UpdateCustomerRequest struct {
	Name    string `json:"name" binding:"required,min=3,max=100"`
	Phone   string `json:"phone" binding:"omitempty,min=10,max=30"`
	Address string `json:"address"`
	Email   string `json:"email" binding:"omitempty,email"`
}

type CustomerResponse struct {
	ID           uint   `json:"id"`
	Name         string `json:"name"`
	Phone        string `json:"phone"`
	Address      string `json:"address"`
	Email        string `json:"email"`
	VehicleCount int    `json:"vehicle_count"`
	CreatedAt    string `json:"created_at"`
	UpdatedAt    string `json:"updated_at"`
}
