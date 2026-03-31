package model

import (
	"time"

	"gorm.io/gorm"
)

type Product struct {
	ID               uint           `gorm:"column:id;primaryKey"`
	UserID           uint           `gorm:"column:user_id"`
	Category         *string        `gorm:"column:category"`
	Name             string         `gorm:"column:name"`
	ShortDescription string         `gorm:"column:short_description"`
	Price            float64        `gorm:"column:price"`
	CreatedAt        *time.Time     `gorm:"column:created_at"`
	UpdatedAt        *time.Time     `gorm:"column:updated_at"`
	DeletedAt        gorm.DeletedAt `gorm:"column:deleted_at;index"`
	ProductImages    []ProductImage `gorm:"foreignKey:ProductID"`
}

func (Product) TableName() string {
	return "products"
}
