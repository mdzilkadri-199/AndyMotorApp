package dto

type CreateVehicleRequest struct {
	CustomerID  uint   `json:"customer_id" binding:"required"`
	PlateNumber string `json:"plate_number" binding:"max=20"`
	Brand       string `json:"brand" binding:"required,max=50"`
	Type        string `json:"type" binding:"required,max=50"`
	Year        int    `json:"year" binding:"omitempty,min=1980,max=2100"`
	Color       string `json:"color" binding:"max=30"`
	Mileage     int    `json:"mileage" binding:"min=0"`
}

type UpdateVehicleRequest struct {
	CustomerID  uint   `json:"customer_id" binding:"required"`
	PlateNumber string `json:"plate_number" binding:"max=20"`
	Brand       string `json:"brand" binding:"required,max=50"`
	Type        string `json:"type" binding:"required,max=50"`
	Year        int    `json:"year" binding:"omitempty,min=1980,max=2100"`
	Color       string `json:"color" binding:"max=30"`
	Mileage     int    `json:"mileage" binding:"min=0"`
}
