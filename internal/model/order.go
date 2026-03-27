package model

import (
	"time"

	"gorm.io/gorm"
)

type Order struct {
	ID                 uint           `gorm:"column:id;primaryKey"`
	UserID             uint           `gorm:"column:user_id"`
	CustomerName       *string        `gorm:"column:customer_name"`
	CustomerNumber     *string        `gorm:"column:customer_number"`
	Status             string         `gorm:"column:status"`
	GrandTotal         float64        `gorm:"column:grand_total"`
	DiscountType       *string        `gorm:"column:discount_type"`
	DiscountedAmount   *float64       `gorm:"column:discounted_amount"`
	DiscountPercentage *float64       `gorm:"column:discount_percentage"`
	CreatedAt          *time.Time     `gorm:"column:created_at"`
	UpdatedAt          *time.Time     `gorm:"column:updated_at"`
	DeletedAt          gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (Order) TableName() string {
	return "orders"
}
