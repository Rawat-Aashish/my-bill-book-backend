package model

import (
	"time"

	"gorm.io/gorm"
)

type User struct {
	ID           uint           `gorm:"column:id;primaryKey" json:"id"`
	ImageURL     *string        `gorm:"column:image_url" json:"imageUrl,omitempty"`
	BusinessName string         `gorm:"column:business_name" json:"businessName"`
	PhoneNumber1 string         `gorm:"column:phone_number_1" json:"phoneNumber1"`
	PhoneNumber2 *string        `gorm:"column:phone_number_2" json:"phoneNumber2,omitempty"`
	Email        string         `gorm:"column:email" json:"email"`
	Password     string         `gorm:"column:password" json:"-"`
	CreatedAt    *time.Time     `gorm:"column:created_at" json:"createdAt,omitempty"`
	UpdatedAt    *time.Time     `gorm:"column:updated_at" json:"updatedAt,omitempty"`
	DeletedAt    gorm.DeletedAt `gorm:"column:deleted_at;index" json:"-"`
}

func (User) TableName() string {
	return "users"
}
