package dto

import "time"

type OrderItemRequest struct {
	ProductID uint    `json:"product_id"`
	Quantity  int     `json:"quantity"`
	Comments  *string `json:"comments"`
}

type CreateOrderRequest struct {
	CustomerName   *string            `json:"customer_name"`
	CustomerNumber *string            `json:"customer_number"`
	Status         string             `json:"status"`
	Items          []OrderItemRequest `json:"items"`
}

type UpdateOrderRequest struct {
	CustomerName   *string             `json:"customer_name"`
	CustomerNumber *string             `json:"customer_number"`
	Status         *string             `json:"status"`
	Items          *[]OrderItemRequest `json:"items"`
}

type BillOrderRequest struct {
	DiscountType       string   `json:"discount_type"`
	DiscountedAmount   *float64 `json:"discounted_amount"`
	DiscountPercentage *float64 `json:"discount_percentage"`
}

type OrderItemResponse struct {
	ID                      uint       `json:"id"`
	ProductID               uint       `json:"product_id"`
	ProductCategorySnapshot string     `json:"product_category_snapshot"`
	ProductNameSnapshot     string     `json:"product_name_snapshot"`
	ProductPriceSnapshot    float64    `json:"product_price_snapshot"`
	Quantity                int        `json:"quantity"`
	Comments                *string    `json:"comments,omitempty"`
	TotalPrice              float64    `json:"total_price"`
	CreatedAt               *time.Time `json:"created_at,omitempty"`
	UpdatedAt               *time.Time `json:"updated_at,omitempty"`
}

type OrderResponse struct {
	ID                 uint                `json:"id"`
	CustomerName       string              `json:"customer_name"`
	CustomerNumber     *string             `json:"customer_number,omitempty"`
	Status             string              `json:"status"`
	GrandTotal         float64             `json:"grand_total"`
	DiscountType       string              `json:"discount_type,omitempty"`
	DiscountedAmount   *float64            `json:"discounted_amount,omitempty"`
	DiscountPercentage *float64            `json:"discount_percentage,omitempty"`
	Items              []OrderItemResponse `json:"items,omitempty"`
	CreatedAt          *time.Time          `json:"created_at,omitempty"`
	UpdatedAt          *time.Time          `json:"updated_at,omitempty"`
}

type OrderListResponse struct {
	Items      []OrderResponse    `json:"items"`
	Pagination PaginationResponse `json:"pagination"`
}
