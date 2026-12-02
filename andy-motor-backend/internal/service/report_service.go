package service

import (
	"context"
	"time"

	"github.com/elizi199id-cloud/andy-motor-backend/internal/apperror"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/dto"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/model"
	"github.com/elizi199id-cloud/andy-motor-backend/internal/repository"
)

// WIB tanpa bergantung pada tzdata di server.
var wib = time.FixedZone("WIB", 7*60*60)

const (
	dateLayout   = "2006-01-02"
	maxRangeDays = 366
	topLimit     = 10
)

type ReportService struct {
	repo *repository.ReportRepository
	now  func() time.Time
}

func NewReportService(repo *repository.ReportRepository) *ReportService {
	return &ReportService{repo: repo, now: time.Now}
}

// ParseRange mengubah from/to (YYYY-MM-DD, inklusif) menjadi [from, toExclusive) dalam WIB.
// Kosong => awal bulan ini sampai hari ini.
func ParseRange(fromStr, toStr string, now time.Time) (from, toExcl time.Time, period dto.ReportPeriod, err error) {
	now = now.In(wib)
	today := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib)

	from = time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, wib)
	toDay := today

	if fromStr != "" {
		from, err = time.ParseInLocation(dateLayout, fromStr, wib)
		if err != nil {
			return from, toExcl, period, apperror.BadRequest("Format from harus YYYY-MM-DD")
		}
	}
	if toStr != "" {
		toDay, err = time.ParseInLocation(dateLayout, toStr, wib)
		if err != nil {
			return from, toExcl, period, apperror.BadRequest("Format to harus YYYY-MM-DD")
		}
	}
	if toDay.Before(from) {
		return from, toExcl, period, apperror.BadRequest("Tanggal to tidak boleh sebelum from")
	}
	toExcl = toDay.AddDate(0, 0, 1)
	if toExcl.Sub(from) > maxRangeDays*24*time.Hour {
		return from, toExcl, period, apperror.BadRequest("Rentang tanggal maksimal 366 hari")
	}
	period = dto.ReportPeriod{From: from.Format(dateLayout), To: toDay.Format(dateLayout)}
	return from, toExcl, period, nil
}

func (s *ReportService) snapshot(ctx context.Context, from, to time.Time) (dto.PeriodSnapshot, error) {
	var snap dto.PeriodSnapshot
	var err error
	if snap.Revenue, err = s.repo.RevenueBetween(ctx, from, to); err != nil {
		return snap, err
	}
	if snap.SalesCount, err = s.repo.SalesCountBetween(ctx, from, to); err != nil {
		return snap, err
	}
	snap.ServiceOrderCount, err = s.repo.ServiceOrderCountBetween(ctx, from, to)
	return snap, err
}

func (s *ReportService) Dashboard(ctx context.Context) (*dto.DashboardSummary, error) {
	now := s.now().In(wib)
	dayStart := time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, wib)
	monthStart := time.Date(now.Year(), now.Month(), 1, 0, 0, 0, 0, wib)

	out := &dto.DashboardSummary{}
	var err error
	if out.Today, err = s.snapshot(ctx, dayStart, dayStart.AddDate(0, 0, 1)); err != nil {
		return nil, err
	}
	if out.ThisMonth, err = s.snapshot(ctx, monthStart, monthStart.AddDate(0, 1, 0)); err != nil {
		return nil, err
	}
	if out.ActiveServiceOrders, err = s.repo.ActiveServiceOrderCount(ctx); err != nil {
		return nil, err
	}
	if out.LowStockCount, err = s.repo.LowStockCount(ctx); err != nil {
		return nil, err
	}
	if out.Receivables, err = s.repo.Receivables(ctx); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ReportService) SalesReport(ctx context.Context, fromStr, toStr string) (*dto.SalesReport, error) {
	from, to, period, err := ParseRange(fromStr, toStr, s.now())
	if err != nil {
		return nil, err
	}
	out := &dto.SalesReport{Period: period}
	if out.Summary, err = s.repo.SalesSummary(ctx, from, to); err != nil {
		return nil, err
	}
	if out.Daily, err = s.repo.SalesDaily(ctx, from, to); err != nil {
		return nil, err
	}
	if out.TopProducts, err = s.repo.TopSpareparts(ctx, from, to, topLimit); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ReportService) ServiceOrderReport(ctx context.Context, fromStr, toStr string) (*dto.ServiceOrderReport, error) {
	from, to, period, err := ParseRange(fromStr, toStr, s.now())
	if err != nil {
		return nil, err
	}
	out := &dto.ServiceOrderReport{Period: period}
	if out.ByStatus, err = s.repo.ServiceOrdersByStatus(ctx, from, to); err != nil {
		return nil, err
	}
	if out.OrderCount, out.Total, out.Paid, err = s.repo.ServiceOrderTotals(ctx, from, to); err != nil {
		return nil, err
	}
	if out.Daily, err = s.repo.ServiceOrderDaily(ctx, from, to); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ReportService) PaymentReport(ctx context.Context, fromStr, toStr, method string) (*dto.PaymentReport, error) {
	from, to, period, err := ParseRange(fromStr, toStr, s.now())
	if err != nil {
		return nil, err
	}
	if method != "" && !model.PaymentMethod(method).Valid() {
		return nil, apperror.BadRequest("Method pembayaran tidak valid")
	}
	out := &dto.PaymentReport{Period: period}
	if out.ByMethod, err = s.repo.PaymentsByMethod(ctx, from, to, method); err != nil {
		return nil, err
	}
	for _, m := range out.ByMethod {
		out.ActiveCount += m.Count
		out.ActiveAmount += m.Amount
	}
	if out.SaleAmount, out.ServiceAmount, err = s.repo.PaymentsByType(ctx, from, to, method); err != nil {
		return nil, err
	}
	if out.VoidedCount, out.VoidedAmount, err = s.repo.VoidedPayments(ctx, from, to, method); err != nil {
		return nil, err
	}
	return out, nil
}

func (s *ReportService) StockReport(ctx context.Context, lowOnly bool) (*dto.StockReport, error) {
	items, err := s.repo.StockItems(ctx)
	if err != nil {
		return nil, err
	}
	out := &dto.StockReport{Items: make([]dto.StockReportItem, 0, len(items))}
	for _, it := range items {
		it.StockValue = int64(it.Stock) * it.PurchasePrice
		it.IsLow = it.Stock <= it.MinStock
		out.TotalItems++
		out.TotalStockValue += it.StockValue
		if it.IsLow {
			out.LowStockCount++
		}
		if lowOnly && !it.IsLow {
			continue
		}
		out.Items = append(out.Items, it)
	}
	return out, nil
}
