package repository

import (
	"context"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"

	"gorm.io/gorm"
)

const reportTZ = "Asia/Pontianak"

type ReportRepository struct {
	db *gorm.DB
}

func NewReportRepository(db *gorm.DB) *ReportRepository {
	return &ReportRepository{db: db}
}

// from inklusif, to eksklusif.

func (r *ReportRepository) RevenueBetween(ctx context.Context, from, to time.Time) (int64, error) {
	var v int64
	err := r.db.WithContext(ctx).Model(&model.Payment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.PaymentActive, from, to).
		Select("COALESCE(SUM(amount), 0)").Scan(&v).Error
	return v, err
}

func (r *ReportRepository) SalesCountBetween(ctx context.Context, from, to time.Time) (int64, error) {
	var v int64
	err := r.db.WithContext(ctx).Model(&model.Sale{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.SaleStatusCompleted, from, to).
		Count(&v).Error
	return v, err
}

func (r *ReportRepository) ServiceOrderCountBetween(ctx context.Context, from, to time.Time) (int64, error) {
	var v int64
	err := r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("status <> ? AND created_at >= ? AND created_at < ?", "cancelled", from, to).
		Count(&v).Error
	return v, err
}

func (r *ReportRepository) ActiveServiceOrderCount(ctx context.Context) (int64, error) {
	var v int64
	err := r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("status NOT IN ?", []string{"completed", "cancelled"}).
		Count(&v).Error
	return v, err
}

func (r *ReportRepository) LowStockCount(ctx context.Context) (int64, error) {
	var v int64
	err := r.db.WithContext(ctx).Model(&model.Sparepart{}).
		Where("stock <= min_stock").Count(&v).Error
	return v, err
}

func (r *ReportRepository) Receivables(ctx context.Context) (dto.Receivables, error) {
	var out dto.Receivables
	err := r.db.WithContext(ctx).Model(&model.Sale{}).
		Where("status = ? AND payment_status <> ?", model.SaleStatusCompleted, model.PaymentPaid).
		Select("COALESCE(SUM(total - paid_amount), 0)").Scan(&out.SaleOutstanding).Error
	if err != nil {
		return out, err
	}
	err = r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("status = ? AND payment_status <> ?", "completed", model.PaymentPaid).
		Select("COALESCE(SUM(total - paid_amount), 0)").Scan(&out.ServiceOrderOutstanding).Error
	out.Total = out.SaleOutstanding + out.ServiceOrderOutstanding
	return out, err
}

// ---------- Sales ----------

func (r *ReportRepository) SalesSummary(ctx context.Context, from, to time.Time) (dto.SalesSummary, error) {
	var s dto.SalesSummary
	err := r.db.WithContext(ctx).Model(&model.Sale{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.SaleStatusCompleted, from, to).
		Select(`COUNT(*) AS count,
			COALESCE(SUM(subtotal),0) AS subtotal,
			COALESCE(SUM(discount),0) AS discount,
			COALESCE(SUM(total),0) AS total,
			COALESCE(SUM(paid_amount),0) AS paid`).
		Scan(&s).Error
	return s, err
}

func (r *ReportRepository) SalesDaily(ctx context.Context, from, to time.Time) ([]dto.DailyPoint, error) {
	rows := []dto.DailyPoint{}
	err := r.db.WithContext(ctx).Model(&model.Sale{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.SaleStatusCompleted, from, to).
		Select("to_char(created_at AT TIME ZONE '" + reportTZ + "', 'YYYY-MM-DD') AS date, COUNT(*) AS count, COALESCE(SUM(total),0) AS total").
		Group("date").Order("date").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepository) TopSpareparts(ctx context.Context, from, to time.Time, limit int) ([]dto.TopSparepart, error) {
	rows := []dto.TopSparepart{}
	err := r.db.WithContext(ctx).
		Table("sale_items AS si").
		Joins("JOIN sales s ON s.id = si.sale_id").
		Where("s.status = ? AND s.created_at >= ? AND s.created_at < ?", model.SaleStatusCompleted, from, to).
		Select("si.sparepart_id AS sparepart_id, MAX(si.name) AS name, SUM(si.qty) AS qty, SUM(si.subtotal) AS total").
		Group("si.sparepart_id").Order("qty DESC, total DESC").Limit(limit).
		Scan(&rows).Error
	return rows, err
}

// ---------- Service order ----------

func (r *ReportRepository) ServiceOrdersByStatus(ctx context.Context, from, to time.Time) ([]dto.StatusCount, error) {
	rows := []dto.StatusCount{}
	err := r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("created_at >= ? AND created_at < ?", from, to).
		Select("status AS status, COUNT(*) AS count, COALESCE(SUM(total),0) AS total").
		Group("status").Order("status").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepository) ServiceOrderTotals(ctx context.Context, from, to time.Time) (count, total, paid int64, err error) {
	var row struct{ Count, Total, Paid int64 }
	err = r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("status <> ? AND created_at >= ? AND created_at < ?", "cancelled", from, to).
		Select("COUNT(*) AS count, COALESCE(SUM(total),0) AS total, COALESCE(SUM(paid_amount),0) AS paid").
		Scan(&row).Error
	return row.Count, row.Total, row.Paid, err
}

func (r *ReportRepository) ServiceOrderDaily(ctx context.Context, from, to time.Time) ([]dto.DailyPoint, error) {
	rows := []dto.DailyPoint{}
	err := r.db.WithContext(ctx).Model(&model.ServiceOrder{}).
		Where("status <> ? AND created_at >= ? AND created_at < ?", "cancelled", from, to).
		Select("to_char(created_at AT TIME ZONE '" + reportTZ + "', 'YYYY-MM-DD') AS date, COUNT(*) AS count, COALESCE(SUM(total),0) AS total").
		Group("date").Order("date").Scan(&rows).Error
	return rows, err
}

// ---------- Payment ----------

func (r *ReportRepository) PaymentsByMethod(ctx context.Context, from, to time.Time, method string) ([]dto.MethodTotal, error) {
	rows := []dto.MethodTotal{}
	q := r.db.WithContext(ctx).Model(&model.Payment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.PaymentActive, from, to)
	if method != "" {
		q = q.Where("method = ?", method)
	}
	err := q.Select("method AS method, COUNT(*) AS count, COALESCE(SUM(amount),0) AS amount").
		Group("method").Order("method").Scan(&rows).Error
	return rows, err
}

func (r *ReportRepository) PaymentsByType(ctx context.Context, from, to time.Time, method string) (sale, service int64, err error) {
	var rows []struct {
		PayableType string
		Amount      int64
	}
	q := r.db.WithContext(ctx).Model(&model.Payment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.PaymentActive, from, to)
	if method != "" {
		q = q.Where("method = ?", method)
	}
	err = q.Select("payable_type AS payable_type, COALESCE(SUM(amount),0) AS amount").
		Group("payable_type").Scan(&rows).Error
	for _, row := range rows {
		switch model.PayableType(row.PayableType) {
		case model.PayableSale:
			sale = row.Amount
		case model.PayableServiceOrder:
			service = row.Amount
		}
	}
	return
}

func (r *ReportRepository) VoidedPayments(ctx context.Context, from, to time.Time, method string) (count, amount int64, err error) {
	var row struct{ Count, Amount int64 }
	q := r.db.WithContext(ctx).Model(&model.Payment{}).
		Where("status = ? AND created_at >= ? AND created_at < ?", model.PaymentVoided, from, to)
	if method != "" {
		q = q.Where("method = ?", method)
	}
	err = q.Select("COUNT(*) AS count, COALESCE(SUM(amount),0) AS amount").Scan(&row).Error
	return row.Count, row.Amount, err
}

// ---------- Stock ----------

func (r *ReportRepository) StockItems(ctx context.Context) ([]dto.StockReportItem, error) {
	rows := []dto.StockReportItem{}
	err := r.db.WithContext(ctx).Model(&model.Sparepart{}).
		Select("id, code, name, unit, stock, min_stock, purchase_price, selling_price").
		Order("name ASC").Scan(&rows).Error
	return rows, err
}
