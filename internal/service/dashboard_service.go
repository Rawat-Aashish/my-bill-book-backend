package service

import (
	"math"
	"strings"
	"time"

	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/model"

	"gorm.io/gorm"
)

type DashboardService struct {
	db *gorm.DB
}

type dashboardItemAggregation struct {
	ProductID    uint
	ProductName  string
	QuantitySold int64
	Revenue      float64
}

func NewDashboardService(db *gorm.DB) *DashboardService {
	return &DashboardService{db: db}
}

func (s *DashboardService) GetAnalytics(userID uint, fromDate string, toDate string) (dto.DashboardAnalyticsResponse, string, error) {
	dateRange, message := validateAndBuildDashboardDateRange(fromDate, toDate)
	if message != "" {
		return dto.DashboardAnalyticsResponse{}, message, nil
	}

	summary, err := s.getDashboardSummary(userID, dateRange)
	if err != nil {
		return dto.DashboardAnalyticsResponse{}, "", err
	}

	topSellingItems, err := s.getDashboardItems(userID, dateRange, false)
	if err != nil {
		return dto.DashboardAnalyticsResponse{}, "", err
	}

	leastSellingItems, err := s.getDashboardItems(userID, dateRange, true)
	if err != nil {
		return dto.DashboardAnalyticsResponse{}, "", err
	}

	return dto.DashboardAnalyticsResponse{
		Summary:           summary,
		TopSellingItems:   topSellingItems,
		LeastSellingItems: leastSellingItems,
	}, "", nil
}

type dashboardDateRange struct {
	From time.Time
	To   time.Time
}

func validateAndBuildDashboardDateRange(fromDate string, toDate string) (dashboardDateRange, string) {
	normalizedFromDate := strings.TrimSpace(fromDate)
	normalizedToDate := strings.TrimSpace(toDate)

	if normalizedFromDate == "" {
		return dashboardDateRange{}, "From date is required"
	}
	if normalizedToDate == "" {
		return dashboardDateRange{}, "To date is required"
	}

	parsedFromDate, err := time.Parse("2006-01-02", normalizedFromDate)
	if err != nil {
		return dashboardDateRange{}, "From date is invalid"
	}

	parsedToDate, err := time.Parse("2006-01-02", normalizedToDate)
	if err != nil {
		return dashboardDateRange{}, "To date is invalid"
	}

	if parsedFromDate.After(parsedToDate) {
		return dashboardDateRange{}, "From date cannot be greater than to date"
	}

	return dashboardDateRange{
		From: parsedFromDate.UTC(),
		To:   parsedToDate.Add(24 * time.Hour).UTC(),
	}, ""
}

func (s *DashboardService) getDashboardSummary(userID uint, dateRange dashboardDateRange) (dto.DashboardSummaryResponse, error) {
	type summaryResult struct {
		TotalRevenue    float64
		CompletedOrders int64
	}

	var completedSummary summaryResult
	err := s.db.Model(&model.Order{}).
		Select("COALESCE(SUM(grand_total), 0) AS total_revenue, COUNT(*) AS completed_orders").
		Where("user_id = ? AND status = ? AND created_at >= ? AND created_at < ?", userID, orderStatusCompleted, dateRange.From, dateRange.To).
		Scan(&completedSummary).Error
	if err != nil {
		return dto.DashboardSummaryResponse{}, err
	}

	var openOrders int64
	if err := s.db.Model(&model.Order{}).
		Where("user_id = ? AND status = ? AND created_at >= ? AND created_at < ?", userID, orderStatusOpen, dateRange.From, dateRange.To).
		Count(&openOrders).Error; err != nil {
		return dto.DashboardSummaryResponse{}, err
	}

	averageOrderValue := 0.0
	if completedSummary.CompletedOrders > 0 {
		averageOrderValue = roundToTwoDecimals(completedSummary.TotalRevenue / float64(completedSummary.CompletedOrders))
	}

	return dto.DashboardSummaryResponse{
		TotalRevenue:      roundToTwoDecimals(completedSummary.TotalRevenue),
		CompletedOrders:   completedSummary.CompletedOrders,
		OpenOrders:        openOrders,
		AverageOrderValue: averageOrderValue,
	}, nil
}

func (s *DashboardService) getDashboardItems(userID uint, dateRange dashboardDateRange, ascending bool) ([]dto.DashboardItemResponse, error) {
	query := s.db.Model(&model.OrderItem{}).
		Select(
			"order_items.product_id AS product_id, "+
				"MAX(order_items.product_name_snapshot) AS product_name, "+
				"SUM(order_items.quantity) AS quantity_sold, "+
				"COALESCE(SUM(order_items.total_price), 0) AS revenue",
		).
		Joins("JOIN orders ON orders.id = order_items.order_id").
		Where("orders.user_id = ? AND orders.status = ? AND orders.created_at >= ? AND orders.created_at < ?", userID, orderStatusCompleted, dateRange.From, dateRange.To).
		Group("order_items.product_id")

	if ascending {
		query = query.Order("quantity_sold ASC, revenue ASC, product_name ASC")
	} else {
		query = query.Order("quantity_sold DESC, revenue DESC, product_name ASC")
	}

	var aggregates []dashboardItemAggregation
	if err := query.Limit(5).Scan(&aggregates).Error; err != nil {
		return nil, err
	}

	items := make([]dto.DashboardItemResponse, 0, len(aggregates))
	for _, aggregate := range aggregates {
		items = append(items, dto.DashboardItemResponse{
			ProductID:    aggregate.ProductID,
			ProductName:  aggregate.ProductName,
			QuantitySold: aggregate.QuantitySold,
			Revenue:      roundToTwoDecimals(aggregate.Revenue),
		})
	}

	return items, nil
}

func roundToTwoDecimals(value float64) float64 {
	return math.Round(value*100) / 100
}
