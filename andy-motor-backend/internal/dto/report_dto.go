package dto

// ---------- Dashboard ----------

type PeriodSnapshot struct {
	Revenue           int64 `json:"revenue"`             // total payment berstatus active
	SalesCount        int64 `json:"sales_count"`         // sale completed
	ServiceOrderCount int64 `json:"service_order_count"` // order selain cancelled
}

type Receivables struct {
	SaleOutstanding         int64 `json:"sale_outstanding"`
	ServiceOrderOutstanding int64 `json:"service_order_outstanding"`
	Total                   int64 `json:"total"`
}

type DashboardSummary struct {
	Today               PeriodSnapshot `json:"today"`
	ThisMonth           PeriodSnapshot `json:"this_month"`
	ActiveServiceOrders int64          `json:"active_service_orders"`
	LowStockCount       int64          `json:"low_stock_count"`
	Receivables         Receivables    `json:"receivables"`
}

// ---------- Laporan umum ----------

type ReportPeriod struct {
	From string `json:"from"` // YYYY-MM-DD
	To   string `json:"to"`   // YYYY-MM-DD (inklusif)
}

type DailyPoint struct {
	Date  string `json:"date"`
	Count int64  `json:"count"`
	Total int64  `json:"total"`
}

// ---------- Laporan penjualan ----------

type SalesSummary struct {
	Count    int64 `json:"count"`
	Subtotal int64 `json:"subtotal"`
	Discount int64 `json:"discount"`
	Total    int64 `json:"total"`
	Paid     int64 `json:"paid"`
}

type TopSparepart struct {
	SparepartID uint   `json:"sparepart_id"`
	Name        string `json:"name"`
	Qty         int64  `json:"qty"`
	Total       int64  `json:"total"`
}

type SalesReport struct {
	Period      ReportPeriod   `json:"period"`
	Summary     SalesSummary   `json:"summary"`
	Daily       []DailyPoint   `json:"daily"`
	TopProducts []TopSparepart `json:"top_products"`
}

// ---------- Laporan service order ----------

type StatusCount struct {
	Status string `json:"status"`
	Count  int64  `json:"count"`
	Total  int64  `json:"total"`
}

type ServiceOrderReport struct {
	Period     ReportPeriod  `json:"period"`
	ByStatus   []StatusCount `json:"by_status"`
	Daily      []DailyPoint  `json:"daily"` // order selain cancelled
	OrderCount int64         `json:"order_count"`
	Total      int64         `json:"total"` // nilai order selain cancelled
	Paid       int64         `json:"paid"`
}

// ---------- Laporan pembayaran ----------

type MethodTotal struct {
	Method string `json:"method"`
	Count  int64  `json:"count"`
	Amount int64  `json:"amount"`
}

type PaymentReport struct {
	Period        ReportPeriod  `json:"period"`
	ByMethod      []MethodTotal `json:"by_method"`
	ActiveCount   int64         `json:"active_count"`
	ActiveAmount  int64         `json:"active_amount"`
	VoidedCount   int64         `json:"voided_count"`
	VoidedAmount  int64         `json:"voided_amount"`
	SaleAmount    int64         `json:"sale_amount"`
	ServiceAmount int64         `json:"service_order_amount"`
}

// ---------- Laporan stok ----------

type StockReportItem struct {
	ID            uint   `json:"id"`
	Code          string `json:"code"`
	Name          string `json:"name"`
	Unit          string `json:"unit"`
	Stock         int    `json:"stock"`
	MinStock      int    `json:"min_stock"`
	PurchasePrice int64  `json:"purchase_price"`
	SellingPrice  int64  `json:"selling_price"`
	StockValue    int64  `json:"stock_value"` // stock * purchase_price
	IsLow         bool   `json:"is_low"`
}

type StockReport struct {
	TotalItems      int               `json:"total_items"`
	LowStockCount   int               `json:"low_stock_count"`
	TotalStockValue int64             `json:"total_stock_value"`
	Items           []StockReportItem `json:"items"`
}
