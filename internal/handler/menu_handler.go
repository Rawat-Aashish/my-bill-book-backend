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

func (h *MenuHandler) UploadProductImages(c *gin.Context) {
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

	form, err := c.MultipartForm()
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	fileHeaders := form.File["images"]
	if len(fileHeaders) == 0 {
		response.Error(c, http.StatusBadRequest, "At least one image is required")
		return
	}

	images, message, serviceErr := h.menuService.UploadProductImages(userID, menuItemID, fileHeaders)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Product image upload failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusCreated, "Product images uploaded successfully", images)
}

func (h *MenuHandler) GetProductImages(c *gin.Context) {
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

	images, _, serviceErr := h.menuService.GetProductImages(userID, menuItemID)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Product images fetch failed")
		return
	}

	response.Success(c, http.StatusOK, "Product images fetched successfully", images)
}

func (h *MenuHandler) ReorderProductImages(c *gin.Context) {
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

	var request dto.ReorderProductImagesRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	images, message, serviceErr := h.menuService.ReorderProductImages(userID, menuItemID, request)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrMenuItemNotFound {
			response.Error(c, http.StatusNotFound, "Menu item not found")
			return
		}
		response.Error(c, http.StatusInternalServerError, "Product image reorder failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Product images reordered successfully", images)
}

func (h *MenuHandler) DeleteProductImage(c *gin.Context) {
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

	imageID, err := parsePathUint(c.Param("image_id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Image id is invalid")
		return
	}

	messageCode := h.menuService.DeleteProductImage(userID, menuItemID, imageID)
	switch messageCode {
	case "":
		response.Success(c, http.StatusOK, "Product image deleted successfully", nil)
	case "menu_item_not_found":
		response.Error(c, http.StatusNotFound, "Menu item not found")
	case "image_not_found":
		response.Error(c, http.StatusNotFound, "Product image not found")
	case "at_least_one_image_required":
		response.Error(c, http.StatusBadRequest, "At least one image is required")
	default:
		response.Error(c, http.StatusInternalServerError, "Product image deletion failed")
	}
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
