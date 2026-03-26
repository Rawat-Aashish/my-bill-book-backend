package model

import (
	"time"

	"gorm.io/gorm"
)

type AuthToken struct {
	ID        uint           `gorm:"column:id;primaryKey"`
	UserID    uint           `gorm:"column:user_id"`
	TokenID   string         `gorm:"column:token_id"`
	ExpiresAt time.Time      `gorm:"column:expires_at"`
	RevokedAt *time.Time     `gorm:"column:revoked_at"`
	CreatedAt *time.Time     `gorm:"column:created_at"`
	UpdatedAt *time.Time     `gorm:"column:updated_at"`
	DeletedAt gorm.DeletedAt `gorm:"column:deleted_at;index"`
}

func (AuthToken) TableName() string {
	return "auth_tokens"
}
