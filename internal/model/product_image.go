package model

import (
	"time"

	"gorm.io/gorm"
)

type ProductImage struct {
	ID        uint           `gorm:"column:id;primaryKey"`
	ProductID uint           `gorm:"column:product_id"`
	FileURL   string         `gorm:"column:file_url"`
	Order     int            `gorm:"column:order"`
	CreatedAt *time.Time     `gorm:"column:created_at"`
	UpdatedAt *time.Time     `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (ProductImage) TableName() string {
	return "product_images"
}
