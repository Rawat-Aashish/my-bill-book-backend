package service

import (
	"errors"
	"math"
	"strings"
	"time"

	commonerrors "my-bill-book-backend/internal/common/errors"
	"my-bill-book-backend/internal/dto"
	"my-bill-book-backend/internal/model"

	"gorm.io/gorm"
)

type MenuService struct {
	db *gorm.DB
}

func NewMenuService(db *gorm.DB) *MenuService {
	return &MenuService{db: db}
}

func (s *MenuService) CreateMenuItem(userID uint, request dto.CreateMenuItemRequest) (dto.MenuItemResponse, string, error) {
	if message := validateCreateMenuItemRequest(request); message != "" {
		return dto.MenuItemResponse{}, message, nil
	}

	now := time.Now().UTC()
	category := strings.TrimSpace(request.Category)
	product := model.Product{
		UserID:           userID,
		Category:         &category,
		Name:             strings.TrimSpace(request.Name),
		ShortDescription: strings.TrimSpace(request.ShortDescription),
		Price:            *request.Price,
		CreatedAt:        &now,
		UpdatedAt:        &now,
	}

	err := s.db.Transaction(func(tx *gorm.DB) error {
		if err := tx.Create(&product).Error; err != nil {
			return err
		}

		return s.replaceIngredients(tx, product.ID, request.Ingredients, now)
	})
	if err != nil {
		return dto.MenuItemResponse{}, "", err
	}

	return s.GetMenuItem(userID, product.ID)
}

func (s *MenuService) GetMenuItems(userID uint, page int64, pageSize int64, category string, search string) (dto.MenuListResponse, string, error) {
	if page <= 0 {
		return dto.MenuListResponse{}, "Page must be greater than 0", nil
	}
	if pageSize <= 0 {
		return dto.MenuListResponse{}, "Page size must be greater than 0", nil
	}

	query := s.db.Model(&model.Product{}).Where("user_id = ?", userID)

	if normalizedCategory := strings.TrimSpace(category); normalizedCategory != "" {
		query = query.Where("category = ?", normalizedCategory)
	}

	if normalizedSearch := strings.TrimSpace(search); normalizedSearch != "" {
		likeValue := "%" + normalizedSearch + "%"
		query = query.Where("(category ILIKE ? OR name ILIKE ? OR short_description ILIKE ?)", likeValue, likeValue, likeValue)
	}

	var totalItems int64
	if err := query.Count(&totalItems).Error; err != nil {
		return dto.MenuListResponse{}, "", err
	}

	var products []model.Product
	offset := (page - 1) * pageSize
	if err := query.Order("id DESC").Offset(int(offset)).Limit(int(pageSize)).Find(&products).Error; err != nil {
		return dto.MenuListResponse{}, "", err
	}

	items, err := s.buildMenuResponses(products)
	if err != nil {
		return dto.MenuListResponse{}, "", err
	}

	totalPages := int64(math.Ceil(float64(totalItems) / float64(pageSize)))
	if totalItems == 0 {
		totalPages = 0
	}

	return dto.MenuListResponse{
		Items: items,
		Pagination: dto.PaginationResponse{
			Page:       page,
			PageSize:   pageSize,
			TotalItems: totalItems,
			TotalPages: totalPages,
		},
	}, "", nil
}

func (s *MenuService) GetMenuItem(userID uint, menuItemID uint) (dto.MenuItemResponse, string, error) {
	product, err := s.findUserProduct(userID, menuItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.MenuItemResponse{}, "", commonerrors.ErrMenuItemNotFound
		}
		return dto.MenuItemResponse{}, "", err
	}

	response, err := s.buildMenuResponse(product)
	if err != nil {
		return dto.MenuItemResponse{}, "", err
	}

	return response, "", nil
}

func (s *MenuService) UpdateMenuItem(userID uint, menuItemID uint, request dto.UpdateMenuItemRequest) (dto.MenuItemResponse, string, error) {
	if message := validateUpdateMenuItemRequest(request); message != "" {
		return dto.MenuItemResponse{}, message, nil
	}

	product, err := s.findUserProduct(userID, menuItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return dto.MenuItemResponse{}, "", commonerrors.ErrMenuItemNotFound
		}
		return dto.MenuItemResponse{}, "", err
	}

	now := time.Now().UTC()
	updates := map[string]interface{}{
		"updated_at": now,
	}

	if request.Category != nil {
		category := strings.TrimSpace(*request.Category)
		updates["category"] = category
		product.Category = &category
	}
	if request.Name != nil {
		product.Name = strings.TrimSpace(*request.Name)
		updates["name"] = product.Name
	}
	if request.ShortDescription != nil {
		product.ShortDescription = strings.TrimSpace(*request.ShortDescription)
		updates["short_description"] = product.ShortDescription
	}
	if request.Price != nil {
		product.Price = *request.Price
		updates["price"] = product.Price
	}

	err = s.db.Transaction(func(tx *gorm.DB) error {
		if len(updates) > 1 {
			if err := tx.Model(&product).Updates(updates).Error; err != nil {
				return err
			}
		}

		if request.Ingredients != nil {
			return s.replaceIngredients(tx, product.ID, *request.Ingredients, now)
		}

		return nil
	})
	if err != nil {
		return dto.MenuItemResponse{}, "", err
	}

	return s.GetMenuItem(userID, menuItemID)
}

func (s *MenuService) DeleteMenuItem(userID uint, menuItemID uint) error {
	product, err := s.findUserProduct(userID, menuItemID)
	if err != nil {
		if errors.Is(err, gorm.ErrRecordNotFound) {
			return commonerrors.ErrMenuItemNotFound
		}
		return err
	}

	now := time.Now().UTC()
	return s.db.Model(&product).Updates(map[string]interface{}{
		"updated_at": now,
		"deleted_at": now,
	}).Error
}

func (s *MenuService) findUserProduct(userID uint, menuItemID uint) (model.Product, error) {
	var product model.Product
	err := s.db.Where("id = ? AND user_id = ?", menuItemID, userID).First(&product).Error
	return product, err
}

func (s *MenuService) buildMenuResponses(products []model.Product) ([]dto.MenuItemResponse, error) {
	if len(products) == 0 {
		return []dto.MenuItemResponse{}, nil
	}

	productIDs := make([]uint, 0, len(products))
	for _, product := range products {
		productIDs = append(productIDs, product.ID)
	}

	var ingredients []model.ProductIngredient
	if err := s.db.Where("product_id IN ?", productIDs).Order("id ASC").Find(&ingredients).Error; err != nil {
		return nil, err
	}

	ingredientMap := make(map[uint][]string)
	for _, ingredient := range ingredients {
		ingredientMap[ingredient.ProductID] = append(ingredientMap[ingredient.ProductID], ingredient.Name)
	}

	responses := make([]dto.MenuItemResponse, 0, len(products))
	for _, product := range products {
		responses = append(responses, dto.MenuItemResponse{
			ID:               product.ID,
			Category:         dereferenceString(product.Category),
			Name:             product.Name,
			ShortDescription: product.ShortDescription,
			Price:            product.Price,
			Ingredients:      ingredientMap[product.ID],
			CreatedAt:        product.CreatedAt,
			UpdatedAt:        product.UpdatedAt,
		})
	}

	return responses, nil
}

func (s *MenuService) buildMenuResponse(product model.Product) (dto.MenuItemResponse, error) {
	items, err := s.buildMenuResponses([]model.Product{product})
	if err != nil {
		return dto.MenuItemResponse{}, err
	}

	return items[0], nil
}

func (s *MenuService) replaceIngredients(tx *gorm.DB, productID uint, ingredients []string, now time.Time) error {
	if err := tx.Where("product_id = ?", productID).
		Delete(&model.ProductIngredient{}).Error; err != nil {
		return err
	}

	if err := tx.Unscoped().
		Model(&model.ProductIngredient{}).
		Where("product_id = ?", productID).
		Updates(map[string]interface{}{
			"updated_at": now,
			"deleted_at": now,
		}).Error; err != nil {
		return err
	}

	cleanIngredients := normalizeIngredients(ingredients)
	if len(cleanIngredients) == 0 {
		return nil
	}

	ingredientRows := make([]model.ProductIngredient, 0, len(cleanIngredients))
	for _, ingredient := range cleanIngredients {
		ingredientRows = append(ingredientRows, model.ProductIngredient{
			ProductID: productID,
			Name:      ingredient,
			CreatedAt: &now,
			UpdatedAt: &now,
		})
	}

	return tx.Create(&ingredientRows).Error
}

func validateCreateMenuItemRequest(request dto.CreateMenuItemRequest) string {
	if strings.TrimSpace(request.Category) == "" {
		return "Category is required"
	}
	if strings.TrimSpace(request.Name) == "" {
		return "Name is required"
	}
	if strings.TrimSpace(request.ShortDescription) == "" {
		return "Short description is required"
	}
	if request.Price == nil {
		return "Price is required"
	}
	if *request.Price < 0 {
		return "Price must be greater than or equal to 0"
	}
	for _, ingredient := range request.Ingredients {
		if strings.TrimSpace(ingredient) == "" {
			return "Ingredients must not contain empty values"
		}
	}

	return ""
}

func validateUpdateMenuItemRequest(request dto.UpdateMenuItemRequest) string {
	if request.Category != nil {
		if strings.TrimSpace(*request.Category) == "" {
			return "Category is required"
		}
	}
	if request.Name != nil && strings.TrimSpace(*request.Name) == "" {
		return "Name is required"
	}
	if request.ShortDescription != nil && strings.TrimSpace(*request.ShortDescription) == "" {
		return "Short description is required"
	}
	if request.Price != nil && *request.Price < 0 {
		return "Price must be greater than or equal to 0"
	}
	if request.Ingredients != nil {
		for _, ingredient := range *request.Ingredients {
			if strings.TrimSpace(ingredient) == "" {
				return "Ingredients must not contain empty values"
			}
		}
	}

	return ""
}

func normalizeIngredients(ingredients []string) []string {
	normalizedIngredients := make([]string, 0, len(ingredients))

	for _, ingredient := range ingredients {
		trimmedIngredient := strings.TrimSpace(ingredient)
		if trimmedIngredient != "" {
			normalizedIngredients = append(normalizedIngredients, trimmedIngredient)
		}
	}

	return normalizedIngredients
}

func dereferenceString(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}
