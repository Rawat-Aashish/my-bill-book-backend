package handler

import (
	"net/http"

	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type HealthHandler struct {
	healthService *service.HealthService
}

func NewHealthHandler(healthService *service.HealthService) *HealthHandler {
	return &HealthHandler{
		healthService: healthService,
	}
}

func (h *HealthHandler) GetHealth(c *gin.Context) {
	response.Success(c, http.StatusOK, "Health check successful", h.healthService.GetStatus())
}
