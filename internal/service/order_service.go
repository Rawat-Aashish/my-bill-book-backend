package service

import (
	"errors"
	"math"
	"regexp"
	"strings"
	"time"

	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/model"

	"gorm.io/gorm"
)

const (
	orderStatusOpen         = "OPEN"
	orderStatusCompleted    = "COMPLETED"
	discountTypeNone        = "NONE"
	discountTypePercentage  = "PERCENTAGE"
	discountTypeFixedAmount = "FIXED_AMOUNT"
)

var customerNameRegex = regexp.MustCompile(`^[A-Za-z0-9 ]+$`)
var customerNumberRegex = regexp.MustCompile(`^\d{10}$`)

type OrderService struct {
	db *gorm.DB
}

func NewOrderService(db *gorm.DB) *OrderService {
	return &OrderService{db: db}
}

func (s *OrderService) CreateOrder(userID uint, request dto.CreateOrderRequest) (dto.OrderResponse, string, error) {
	normalizedRequest := normalizeCreateOrderRequest(request)
	if message := validateCreateOrderRequest(normalizedRequest); message != "" {
		return dto.OrderResponse{}, message, nil
	}
	if message := validateCustomerFields(normalizedRequest.CustomerName, normalizedRequest.CustomerNumber, normalizedRequest.Status); message != "" {
		return dto.OrderResponse{}, message, nil
	}

	now := time.Now().UTC()
	order := model.Order{
		UserID:         userID,
		CustomerName:   orderCustomerNameForStorage(normalizedRequest.CustomerName),
		CustomerNumber: normalizedRequest.CustomerNumber,
		Status:         normalizedRequest.Status,
		CreatedAt:      &now,
		UpdatedAt:      &now,
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&order).Error; err != nil {
			return err
		}

		orderItems, grandTotal, err := s.buildOrderItems(tx, userID, order.ID, normalizedRequest.Items, now)
		if err != nil {
			return err
		}

		if err := tx.Create(&orderItems).Error; err != nil {
			return err
		}

		return tx.Model(&order).Updates(map[string]interface{}{
			"grand_total": grandTotal,
			"updated_at":  now,
		}).Error
	})
	if err != nil {
		if errors.Is(err, commonerrors.ErrProductNotFound) {
			return dto.OrderResponse{}, "Product not found", nil
		}
		return dto.OrderResponse{}, "", err
	}

	return s.GetOrder(userID, order.ID)
}

func (s *OrderService) GetOrders(userID uint, page int64, pageSize int64, status string, fromDate string, toDate string, search string) (dto.OrderListResponse, string, error) {
	if page <= 0 {
		return dto.OrderListResponse{}, "Page must be greater than 0", nil
	}
	if pageSize <= 0 {
		return dto.OrderListResponse{}, "Page size must be greater than 0", nil
	}

	query := s.db.Model(&model.Order{}).Where("user_id = ?", userID)

	if normalizedStatus := strings.TrimSpace(status); normalizedStatus != "" {
		if !isValidOrderStatus(normalizedStatus) {
			return dto.OrderListResponse{}, "Status is invalid", nil
		}
		query = query.Where("status = ?", normalizedStatus)
	}

	if normalizedSearch := strings.TrimSpace(search); normalizedSearch != "" {
		likeValue := "%" + normalizedSearch + "%"
		query = query.Where("(customer_name ILIKE ? OR customer_number ILIKE ?)", likeValue, likeValue)
	}

	if fromDate != "" {
		parsedFromDate, err := time.Parse("2006-01-02", fromDate)
		if err != nil {
			return dto.OrderListResponse{}, "From date is invalid", nil
		}
		query = query.Where("created_at >= ?", parsedFromDate.UTC())
	}

	if toDate != "" {
		parsedToDate, err := time.Parse("2006-01-02", toDate)
		if err != nil {
			return dto.OrderListResponse{}, "To date is invalid", nil
		}
		query = query.Where("created_at < ?", parsedToDate.Add(24*time.Hour).UTC())
	}

	var totalItems int64
	if err := query.Count(&totalItems).Error; err != nil {
		return dto.OrderListResponse{}, "", err
	}

	var orders []model.Order
	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(int(offset)).Limit(int(pageSize)).Find(&orders).Error; err != nil {
		return dto.OrderListResponse{}, "", err
	}

	items := make([]dto.OrderResponse, 0, len(orders))
	for _, order := range orders {
		items = append(items, dto.OrderResponse{
			ID:                 order.ID,
			CustomerName:       dereferenceString(order.CustomerName),
			CustomerNumber:     order.CustomerNumber,
			Status:             order.Status,
			GrandTotal:         order.GrandTotal,
			DiscountType:       dereferenceString(order.DiscountType),
			DiscountedAmount:   order.DiscountedAmount,
			DiscountPercentage: order.DiscountPercentage,
			CreatedAt:          order.CreatedAt,
			UpdatedAt:          order.UpdatedAt,
		})
	}

	totalPages := int64(math.Ceil(float64(totalItems) / float64(pageSize)))
	if totalItems == 0 {
		totalPages = 0
	}

	return dto.OrderListResponse{
		Items: items,
		Pagination: dto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
	}, "", nil
}

func (s *OrderService) GetOrder(userID uint, orderID uint) (dto.OrderResponse, string, error) {
	order, err := s.findUserOrder(userID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.OrderResponse{}, "", commonerrors.ErrOrderNotFound
		}
		return dto.OrderResponse{}, "", err
	}

	response, err := s.buildOrderResponse(order, true)
	if err != nil {
		return dto.OrderResponse{}, "", err
	}

	return response, "", nil
}

func (s *OrderService) UpdateOrder(userID uint, orderID uint, request dto.UpdateOrderRequest) (dto.OrderResponse, string, error) {
	order, err := s.findUserOrder(userID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.OrderResponse{}, "", commonerrors.ErrOrderNotFound
		}
		return dto.OrderResponse{}, "", err
	}

	if order.Status == orderStatusCompleted {
		return dto.OrderResponse{}, "", commonerrors.ErrOrderCompleted
	}

	normalizedRequest := normalizeUpdateOrderRequest(request)
	if message := validateUpdateOrderRequest(normalizedRequest); message != "" {
		return dto.OrderResponse{}, message, nil
	}

	finalStatus := order.Status
	if normalizedRequest.Status != nil {
		finalStatus = *normalizedRequest.Status
	}

	finalCustomerName := order.CustomerName
	if normalizedRequest.CustomerName != nil {
		finalCustomerName = normalizedRequest.CustomerName
	}

	finalCustomerNumber := order.CustomerNumber
	if normalizedRequest.CustomerNumber != nil {
		finalCustomerNumber = normalizedRequest.CustomerNumber
	}

	if message := validateCustomerFields(finalCustomerName, finalCustomerNumber, finalStatus); message != "" {
		return dto.OrderResponse{}, message, nil
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"updated_at": now,
	}
	if normalizedRequest.CustomerName != nil {
		updates["customer_name"] = normalizedRequest.CustomerName
	}
	if normalizedRequest.CustomerNumber != nil {
		updates["customer_number"] = normalizedRequest.CustomerNumber
	}
	if normalizedRequest.Status != nil {
		updates["status"] = *normalizedRequest.Status
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Model(&order).Updates(updates).Error; err != nil {
			return err
		}

		if normalizedRequest.Items != nil {
			if err := s.softDeleteOrderItems(tx, order.ID, now); err != nil {
				return err
			}

			orderItems, grandTotal, err := s.buildOrderItems(tx, userID, order.ID, *normalizedRequest.Items, now)
			if err != nil {
				return err
			}

			if err := tx.Create(&orderItems).Error; err != nil {
				return err
			}

			return tx.Model(&order).Updates(map[string]interface{}{
				"grand_total": grandTotal,
				"updated_at":  now,
			}).Error
		}

		if finalStatus == orderStatusCompleted {
			currentItems, err := s.getActiveOrderItems(order.ID)
			if err != nil {
				return err
			}
			if len(currentItems) == 0 {
				return errors.New("items required")
			}
		}

		return nil
	})
	if err != nil {
		if errors.Is(err, commonerrors.ErrProductNotFound) {
			return dto.OrderResponse{}, "Product not found", nil
		}
		if err.Error() == "items required" {
			return dto.OrderResponse{}, "At least one item is required", nil
		}
		return dto.OrderResponse{}, "", err
	}

	return s.GetOrder(userID, orderID)
}

func (s *OrderService) BillOrder(userID uint, orderID uint, request dto.BillOrderRequest) (dto.OrderResponse, string, error) {
	order, err := s.findUserOrder(userID, orderID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.OrderResponse{}, "", commonerrors.ErrOrderNotFound
		}
		return dto.OrderResponse{}, "", err
	}

	if order.Status == orderStatusCompleted {
		return dto.OrderResponse{}, "", commonerrors.ErrOrderAlreadyCompleted
	}

	normalizedRequest := normalizeBillOrderRequest(request)
	if message := validateBillOrderRequest(normalizedRequest); message != "" {
		return dto.OrderResponse{}, message, nil
	}
	if message := validateCustomerFields(order.CustomerName, order.CustomerNumber, orderStatusCompleted); message != "" {
		return dto.OrderResponse{}, message, nil
	}

	orderItems, err := s.getActiveOrderItems(order.ID)
	if err != nil {
		return dto.OrderResponse{}, "", err
	}
	if len(orderItems) == 0 {
		return dto.OrderResponse{}, "At least one item is required", nil
	}

	preDiscountTotal := calculateOrderItemsTotal(orderItems)
	finalTotal, discountedAmount, err := calculateBillingTotals(preDiscountTotal, normalizedRequest)
	if err != nil {
		return dto.OrderResponse{}, err.Error(), nil
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"status":              orderStatusCompleted,
		"grand_total":         finalTotal,
		"discount_type":       normalizedRequest.DiscountType,
		"discounted_amount":   discountedAmount,
		"discount_percentage": normalizedRequest.DiscountPercentage,
		"updated_at":          now,
	}

	if normalizedRequest.DiscountType == discountTypeNone {
		zeroAmount := 0.0
		updates["discounted_amount"] = &zeroAmount
		updates["discount_percentage"] = nil
	}

	if err := s.db.Model(&order).Updates(updates).Error; err != nil {
		return dto.OrderResponse{}, "", err
	}

	return s.GetOrder(userID, orderID)
}

func (s *OrderService) findUserOrder(userID uint, orderID uint) (model.Order, error) {
	var order model.Order
	err := s.db.Where("id = ? AND user_id = ?", orderID, userID).First(&order).Error
	return order, err
}

func (s *OrderService) buildOrderItems(tx *gorm.DB, userID uint, orderID uint, items []dto.OrderItemRequest, now time.Time) ([]model.OrderItem, float64, error) {
	orderItems := make([]model.OrderItem, 0, len(items))
	grandTotal := 0.0

	for _, item := range items {
		var product model.Product
		if err := tx.Where("id = ? AND user_id = ?", item.ProductID, userID).First(&product).Error; err != nil {
			if errors.Is(err, gorm.ErrRecordNotFound) {
				return nil, 0, commonerrors.ErrProductNotFound
			}
			return nil, 0, err
		}

		totalPrice := product.Price * float64(item.Quantity)
		orderItem := model.OrderItem{
			OrderID:                 orderID,
			ProductID:               item.ProductID,
			ProductCategorySnapshot: product.Category,
			ProductNameSnapshot:     product.Name,
			ProductPriceSnapshot:    product.Price,
			Comments:                normalizeOptionalString(item.Comments),
			Quantity:                item.Quantity,
			TotalPrice:              totalPrice,
			CreatedAt:               &now,
			UpdatedAt:               &now,
		}

		orderItems = append(orderItems, orderItem)
		grandTotal += totalPrice
	}

	return orderItems, grandTotal, nil
}

func (s *OrderService) buildOrderResponse(order model.Order, includeItems bool) (dto.OrderResponse, error) {
	response := dto.OrderResponse{
		ID:                 order.ID,
		CustomerName:       dereferenceString(order.CustomerName),
		CustomerNumber:     order.CustomerNumber,
		Status:             order.Status,
		GrandTotal:         order.GrandTotal,
		DiscountType:       dereferenceString(order.DiscountType),
		DiscountedAmount:   order.DiscountedAmount,
		DiscountPercentage: order.DiscountPercentage,
		CreatedAt:          order.CreatedAt,
		UpdatedAt:          order.UpdatedAt,
	}

	if !includeItems {
		return response, nil
	}

	items, err := s.getActiveOrderItems(order.ID)
	if err != nil {
		return dto.OrderResponse{}, err
	}

	responseItems := make([]dto.OrderItemResponse, 0, len(items))
	for _, item := range items {
		responseItems = append(responseItems, dto.OrderItemResponse{
			ID:                      item.ID,
			ProductID:               item.ProductID,
			ProductCategorySnapshot: dereferenceString(item.ProductCategorySnapshot),
			ProductNameSnapshot:     item.ProductNameSnapshot,
			ProductPriceSnapshot:    item.ProductPriceSnapshot,
			Quantity:                item.Quantity,
			Comments:                item.Comments,
			TotalPrice:              item.TotalPrice,
			CreatedAt:               item.CreatedAt,
			UpdatedAt:               item.UpdatedAt,
		})
	}

	response.Items = responseItems
	return response, nil
}

func (s *OrderService) getActiveOrderItems(orderID uint) ([]model.OrderItem, error) {
	var items []model.OrderItem
	err := s.db.Where("order_id = ?", orderID).Order("id ASC").Find(&items).Error
	return items, err
}

func (s *OrderService) softDeleteOrderItems(tx *gorm.DB, orderID uint, now time.Time) error {
	return tx.Model(&model.OrderItem{}).
		Where("order_id = ?", orderID).
		Updates(map[string]interface{}{
			"updated_at": now,
			"deleted_at": now,
		}).Error
}

func normalizeCreateOrderRequest(request dto.CreateOrderRequest) dto.CreateOrderRequest {
	request.Status = strings.TrimSpace(request.Status)
	request.CustomerName = normalizeStringPointer(request.CustomerName)
	request.CustomerNumber = normalizeOptionalString(request.CustomerNumber)

	for index := range request.Items {
		request.Items[index].Comments = normalizeOptionalString(request.Items[index].Comments)
	}

	return request
}

func normalizeUpdateOrderRequest(request dto.UpdateOrderRequest) dto.UpdateOrderRequest {
	if request.Status != nil {
		status := strings.TrimSpace(*request.Status)
		request.Status = &status
	}
	request.CustomerName = normalizeStringPointer(request.CustomerName)
	request.CustomerNumber = normalizeOptionalString(request.CustomerNumber)

	if request.Items != nil {
		for index := range *request.Items {
			(*request.Items)[index].Comments = normalizeOptionalString((*request.Items)[index].Comments)
		}
	}

	return request
}

func validateCreateOrderRequest(request dto.CreateOrderRequest) string {
	if !isValidOrderStatus(request.Status) {
		return "Status is invalid"
	}
	if len(request.Items) == 0 {
		return "At least one item is required"
	}
	return validateOrderItems(request.Items)
}

func validateUpdateOrderRequest(request dto.UpdateOrderRequest) string {
	if request.Status != nil && !isValidOrderStatus(*request.Status) {
		return "Status is invalid"
	}
	if request.Items != nil {
		if len(*request.Items) == 0 {
			return "At least one item is required"
		}
		return validateOrderItems(*request.Items)
	}
	return ""
}

func validateOrderItems(items []dto.OrderItemRequest) string {
	for _, item := range items {
		if item.ProductID == 0 {
			return "Product id is required"
		}
		if item.Quantity < 1 {
			return "Quantity must be greater than or equal to 1"
		}
		if item.Comments != nil && len(strings.TrimSpace(*item.Comments)) > 100 {
			return "Comments must be 100 characters or fewer"
		}
	}
	return ""
}

func validateCustomerFields(customerName *string, customerNumber *string, status string) string {
	if status == orderStatusCompleted {
		if customerName == nil || strings.TrimSpace(*customerName) == "" {
			return "Customer name is required"
		}
	}

	if customerName != nil && strings.TrimSpace(*customerName) != "" {
		if len(strings.TrimSpace(*customerName)) > 50 {
			return "Customer name must be 50 characters or fewer"
		}
		if !customerNameRegex.MatchString(strings.TrimSpace(*customerName)) {
			return "Customer name may contain only letters, numbers, and spaces"
		}
	}

	if customerNumber != nil && strings.TrimSpace(*customerNumber) != "" && !customerNumberRegex.MatchString(strings.TrimSpace(*customerNumber)) {
		return "Customer number must be exactly 10 digits"
	}

	return ""
}

func normalizeBillOrderRequest(request dto.BillOrderRequest) dto.BillOrderRequest {
	request.DiscountType = strings.TrimSpace(request.DiscountType)
	return request
}

func validateBillOrderRequest(request dto.BillOrderRequest) string {
	switch request.DiscountType {
	case discountTypeNone:
		return ""
	case discountTypePercentage:
		if request.DiscountPercentage == nil {
			return "Discount percentage is required"
		}
		if request.DiscountedAmount == nil {
			return "Discounted amount is required"
		}
		if *request.DiscountPercentage < 0 {
			return "Discount percentage cannot be negative"
		}
		if *request.DiscountedAmount < 0 {
			return "Discounted amount cannot be negative"
		}
		return ""
	case discountTypeFixedAmount:
		if request.DiscountedAmount == nil {
			return "Discounted amount is required"
		}
		if *request.DiscountedAmount < 0 {
			return "Discounted amount cannot be negative"
		}
		return ""
	default:
		return "Discount type is invalid"
	}
}

func calculateOrderItemsTotal(orderItems []model.OrderItem) float64 {
	total := 0.0
	for _, item := range orderItems {
		total += item.TotalPrice
	}
	return total
}

func calculateBillingTotals(preDiscountTotal float64, request dto.BillOrderRequest) (float64, float64, error) {
	switch request.DiscountType {
	case discountTypeNone:
		return preDiscountTotal, 0, nil
	case discountTypeFixedAmount:
		discountedAmount := *request.DiscountedAmount
		if discountedAmount > preDiscountTotal {
			return 0, 0, errors.New("Discounted amount cannot exceed order total")
		}
		return preDiscountTotal - discountedAmount, discountedAmount, nil
	case discountTypePercentage:
		expectedDiscount := math.Round(((preDiscountTotal**request.DiscountPercentage)/100)*100) / 100
		if expectedDiscount > preDiscountTotal {
			return 0, 0, errors.New("Discounted amount cannot exceed order total")
		}
		if math.Abs(expectedDiscount-*request.DiscountedAmount) > 0.01 {
			return 0, 0, errors.New("Discounted amount does not match discount percentage")
		}
		return preDiscountTotal - expectedDiscount, expectedDiscount, nil
	default:
		return 0, 0, errors.New("Discount type is invalid")
	}
}

func isValidOrderStatus(status string) bool {
	return status == orderStatusOpen || status == orderStatusCompleted
}

func normalizeOptionalString(value *string) *string {
	if value == nil {
		return nil
	}

	trimmedValue := strings.TrimSpace(*value)
	if trimmedValue == "" {
		return nil
	}

	return &trimmedValue
}

func normalizeStringPointer(value *string) *string {
	if value == nil {
		return nil
	}

	trimmedValue := strings.TrimSpace(*value)
	return &trimmedValue
}

func orderCustomerNameForStorage(value *string) *string {
	if value != nil {
		return value
	}

	emptyValue := ""
	return &emptyValue
}
