package handler

import (
	"net/http"

	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/common/response"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/service"

	"github.com/gin-gonic/gin"
)

type OrderHandler struct {
	orderService *service.OrderService
}

func NewOrderHandler(orderService *service.OrderService) *OrderHandler {
	return &OrderHandler{
		orderService: orderService,
	}
}

func (h *OrderHandler) CreateOrder(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	var request dto.CreateOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, message, err := h.orderService.CreateOrder(userID, request)
	if err != nil {
		response.Error(c, http.StatusInternalServerError, "Order creation failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusCreated, "Order created successfully", order)
}

func (h *OrderHandler) GetOrders(c *gin.Context) {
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

	orders, message, serviceErr := h.orderService.GetOrders(
		userID,
		page,
		pageSize,
		c.Query("status"),
		c.Query("from_date"),
		c.Query("to_date"),
		c.Query("search"),
	)
	if serviceErr != nil {
		response.Error(c, http.StatusInternalServerError, "Orders fetch failed")
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Orders fetched successfully", orders)
}

func (h *OrderHandler) GetOrder(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Order id is invalid")
		return
	}

	order, _, serviceErr := h.orderService.GetOrder(userID, orderID)
	if serviceErr != nil {
		if serviceErr == commonerrors.ErrOrderNotFound {
			response.Error(c, http.StatusNotFound, "Order not found")
			return
		}

		response.Error(c, http.StatusInternalServerError, "Order fetch failed")
		return
	}

	response.Success(c, http.StatusOK, "Order fetched successfully", order)
}

func (h *OrderHandler) UpdateOrder(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Order id is invalid")
		return
	}

	var request dto.UpdateOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, message, serviceErr := h.orderService.UpdateOrder(userID, orderID, request)
	if serviceErr != nil {
		switch serviceErr {
		case commonerrors.ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, "Order not found")
		case commonerrors.ErrOrderCompleted:
			response.Error(c, http.StatusBadRequest, "Order cannot be updated once completed")
		default:
			response.Error(c, http.StatusInternalServerError, "Order update failed")
		}
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Order updated successfully", order)
}

func (h *OrderHandler) BillOrder(c *gin.Context) {
	userID, ok := getUserIDFromContext(c)
	if !ok {
		response.Error(c, http.StatusUnauthorized, "Unauthorized")
		return
	}

	orderID, err := parsePathUint(c.Param("id"))
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Order id is invalid")
		return
	}

	var request dto.BillOrderRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid request body")
		return
	}

	order, message, serviceErr := h.orderService.BillOrder(userID, orderID, request)
	if serviceErr != nil {
		switch serviceErr {
		case commonerrors.ErrOrderNotFound:
			response.Error(c, http.StatusNotFound, "Order not found")
		case commonerrors.ErrOrderAlreadyCompleted:
			response.Error(c, http.StatusBadRequest, "Order is already completed")
		default:
			response.Error(c, http.StatusInternalServerError, "Order billing failed")
		}
		return
	}
	if message != "" {
		response.Error(c, http.StatusBadRequest, message)
		return
	}

	response.Success(c, http.StatusOK, "Order billed successfully", order)
}
