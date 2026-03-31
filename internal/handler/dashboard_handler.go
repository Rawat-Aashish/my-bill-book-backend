package handler

import (
	"net/http"

	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type DashboardHandler struct {
	dashboardService *service.DashboardService
}

func NewDashboardHandler(dashboardService *service.DashboardService) *DashboardHandler {
	return &DashboardHandler{
		dashboardService: dashboardService,
	}
}

func (h *DashboardHandler) GetAnalytics(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	analytics, message, err := h.dashboardService.GetAnalytics(
		userID,
		c.Query("from_date"),
		c.Query("to_date"),
	)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Dashboard analytics fetch failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Dashboard analytics fetched successfully", analytics)
}
