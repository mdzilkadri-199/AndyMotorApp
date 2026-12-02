package dto

type SaleItemRequest struct {
	SparepartID uint `json:"sparepart_id" binding:"required"`
	Qty         int  `json:"qty" binding:"required,min=1"`
}

type CreateSaleRequest struct {
	CustomerID *uint             `json:"customer_id"`
	Discount   int64             `json:"discount" binding:"min=0"`
	Note       string            `json:"note" binding:"max=255"`
	Items      []SaleItemRequest `json:"items" binding:"required,min=1,dive"`
}
