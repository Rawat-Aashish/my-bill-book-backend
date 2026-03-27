package model

import (
	"time"

	"gorm.io/gorm"
)

type OrderItem struct {
	ID                      uint           `gorm:"column:id;primaryKey"`
	OrderID                 uint           `gorm:"column:order_id"`
	ProductID               uint           `gorm:"column:product_id"`
	ProductCategorySnapshot *string        `gorm:"column:product_category_snapshot"`
	ProductNameSnapshot     string         `gorm:"column:product_name_snapshot"`
	ProductPriceSnapshot    float64        `gorm:"column:product_price_snapshot"`
	Comments                *string        `gorm:"column:comments"`
	Quantity                int            `gorm:"column:quantity"`
	TotalPrice              float64        `gorm:"column:total_price"`
	CreatedAt               *time.Time     `gorm:"column:created_at"`
	UpdatedAt               *time.Time     `gorm:"column:updated_at"`
	DeletedAt               gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (OrderItem) TableName() string {
	return "order_items"
}
