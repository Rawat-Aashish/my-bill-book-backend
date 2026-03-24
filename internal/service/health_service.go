package service

import (
	"context"
	"time"

	"my-bill-book-backend/internal/config"
	"my-bill-book-backend/internal/dto"

	"gorm.io/gorm"
)

type HealthService struct {
	db  *gorm.DB
	cfg config.AppConfig
}

func NewHealthService(db *gorm.DB, cfg config.AppConfig) *HealthService {
	return &HealthService{
		db:  db,
		cfg: cfg,
	}
}

func (s *HealthService) GetStatus() dto.HealthResponse {
	return dto.HealthResponse{
		AppName:   s.cfg.Name,
		Env:       s.cfg.Environment,
		Status:    "ok",
		Database:  s.databaseStatus(),
		Timestamp: time.Now().Format(time.RFC3339),
	}
}

func (s *HealthService) databaseStatus() string {
	sqlDB, err := s.db.DB()
	if err != nil {
		return "down"
	}

	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	if err := sqlDB.PingContext(ctx); err != nil {
		return "down"
	}

	return "up"
}
