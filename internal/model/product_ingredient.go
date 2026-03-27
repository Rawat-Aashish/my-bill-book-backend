package model

import (
	"time"

	"gorm.io/gorm"
)

type ProductIngredient struct {
	ID        uint           `gorm:"column:id;primaryKey"`
	ProductID uint           `gorm:"column:product_id"`
	Name      string         `gorm:"column:name"`
	CreatedAt *time.Time     `gorm:"column:created_at"`
	UpdatedAt *time.Time     `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ProductIngredient) TableName() string {
	return "products_ingredients"
}
