package dto

type StockInRequest struct {
	SparepartID uint   `json:"sparepart_id" binding:"required"`
	Qty         int    `json:"qty" binding:"required,min=1"`
	Note        string `json:"note" binding:"max=255"`
}

// NewStock pakai pointer agar angka 0 sah dikirim, tapi field yang hilang tetap ditolak.
type StockAdjustRequest struct {
	SparepartID uint   `json:"sparepart_id" binding:"required"`
	NewStock    *int   `json:"new_stock" binding:"required,min=0"`
	Note        string `json:"note" binding:"required,max=255"`
}
