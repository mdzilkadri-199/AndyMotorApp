package dto

// Type: "service" (ItemID = id jasa servis) atau "sparepart" (ItemID = id sparepart).
type ServiceOrderItemRequest struct {
	Type   string `json:"type" binding:"required,oneof=service sparepart"`
	ItemID uint   `json:"item_id" binding:"required"`
	Qty    int    `json:"qty" binding:"required,min=1"`
}

type CreateServiceOrderRequest struct {
	CustomerID uint                      `json:"customer_id" binding:"required"`
	VehicleID  uint                      `json:"vehicle_id" binding:"required"`
	MechanicID *uint                     `json:"mechanic_id"`
	Complaint  string                    `json:"complaint" binding:"required,max=500"`
	Discount   int64                     `json:"discount" binding:"min=0"`
	Note       string                    `json:"note" binding:"max=255"`
	Items      []ServiceOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// PUT mengganti seluruh daftar item sekaligus dengan diskonnya.
type ReplaceServiceOrderItemsRequest struct {
	Discount int64                     `json:"discount" binding:"min=0"`
	Items    []ServiceOrderItemRequest `json:"items" binding:"required,min=1,dive"`
}

// MechanicID opsional: dipakai untuk menugaskan mekanik saat order dimulai.
type UpdateServiceOrderStatusRequest struct {
	Status     string `json:"status" binding:"required,oneof=in_progress completed cancelled"`
	MechanicID *uint  `json:"mechanic_id"`
}
