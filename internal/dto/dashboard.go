package dto

type DashboardAnalyticsResponse struct {
	Summary           DashboardSummaryResponse `json:"summary"`
	TopSellingItems   []DashboardItemResponse  `json:"top_selling_items"`
	LeastSellingItems []DashboardItemResponse  `json:"least_selling_items"`
}

type DashboardSummaryResponse struct {
	TotalRevenue      float64 `json:"total_revenue"`
	CompletedOrders   int64   `json:"completed_orders"`
	OpenOrders        int64   `json:"open_orders"`
	AverageOrderValue float64 `json:"average_order_value"`
}

type DashboardItemResponse struct {
	ProductID    uint    `json:"product_id"`
	ProductName  string  `json:"product_name"`
	QuantitySold int64   `json:"quantity_sold"`
	Revenue      float64 `json:"revenue"`
}
