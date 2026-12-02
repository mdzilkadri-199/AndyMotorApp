package dto

type CreateSparepartRequest struct {
	Code          string `json:"code" binding:"required,max=50"`
	Name          string `json:"name" binding:"required,min=2,max=150"`
	Category      string `json:"category" binding:"max=50"`
	Brand         string `json:"brand" binding:"max=50"`
	Unit          string `json:"unit" binding:"max=20"`
	PurchasePrice int64  `json:"purchase_price" binding:"min=0"`
	SellingPrice  int64  `json:"selling_price" binding:"min=0"`
	Stock         int    `json:"stock" binding:"min=0"`
	MinStock      int    `json:"min_stock" binding:"min=0"`
}

// UpdateSparepartRequest sengaja tidak memuat stock: stok diubah lewat B16.
type UpdateSparepartRequest struct {
	Code          string `json:"code" binding:"required,max=50"`
	Name          string `json:"name" binding:"required,min=2,max=150"`
	Category      string `json:"category" binding:"max=50"`
	Brand         string `json:"brand" binding:"max=50"`
	Unit          string `json:"unit" binding:"max=20"`
	PurchasePrice int64  `json:"purchase_price" binding:"min=0"`
	SellingPrice  int64  `json:"selling_price" binding:"min=0"`
	MinStock      int    `json:"min_stock" binding:"min=0"`
}
