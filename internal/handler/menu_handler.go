package handler

import (
	"net/http"
	"strconv"

	commonerrors "my-bill-book-backend/internal/common/errors"
	commonmiddleware "my-bill-book-backend/internal/common/middleware"
	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type MenuHandler struct {
	menuService *service.MenuService
}

func NewMenuHandler(menuService *service.MenuService) *MenuHandler {
	return &MenuHandler{
		menuService: menuService,
	}
}

func (h *MenuHandler) CreateMenuItem(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var request dto.CreateMenuItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	menuItem, message, err := h.menuService.CreateMenuItem(userID, request)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Menu item creation failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusCreated, "Menu item created successfully", menuItem)
}

func (h *MenuHandler) GetMenuItems(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	page, err := parseQueryInt64(c.DefaultQuery("page", "1"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Page must be a valid number")
		return
	}

	pageSize, err := parseQueryInt64(c.DefaultQuery("page_size", "10"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Page size must be a valid number")
		return
	}

	menuList, message, serviceErr := h.menuService.GetMenuItems(
		userID,
		page,
		pageSize,
		c.Query("category"),
		c.Query("search"),
	)
	if serviceErr != nil {
		response.Error(c, http.StatusInternalServerError, "Menu items fetch failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Menu items fetched successfully", menuList)
}

func (h *MenuHandler) GetMenuItem(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	menuItemID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Menu item id is invalid")
		return
	}

	menuItem, _, serviceErr := h.menuService.GetMenuItem(userID, menuItemID)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Menu item fetch failed")
		return
	}

	response.Success(c, http.StatusOK, "Menu item fetched successfully", menuItem)
}

func (h *MenuHandler) UpdateMenuItem(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	menuItemID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Menu item id is invalid")
		return
	}

	var request dto.UpdateMenuItemRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	menuItem, message, serviceErr := h.menuService.UpdateMenuItem(userID, menuItemID, request)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Menu item update failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Menu item updated successfully", menuItem)
}

func (h *MenuHandler) DeleteMenuItem(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	menuItemID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Menu item id is invalid")
		return
	}

	if err := h.menuService.DeleteMenuItem(userID, menuItemID); err != nil {
		if err == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Menu item deletion failed")
		return
	}

	response.Success(c, http.StatusOK, "Menu item deleted successfully", nil)
}

func getUserIDFromContext(c *gin.Context) (uint, bool) {
	userIDValue, exists := c.Get(commonmiddleware.UserIDKey)
	if !exists {
		return 0, false
	}

	userID, ok := userIDValue.(uint)
	if !ok {
		return 0, false
	}

	return userID, true
}

func parsePathUint(value string) (uint, error) {
	parsedValue, err := strconv.ParseUint(value, 10, 64)
	if err != nil {
		return 0, err
	}

	return uint(parsedValue), nil
}

func parseQueryInt64(value string) (int64, error) {
	return strconv.ParseInt(value, 10, 64)
}
