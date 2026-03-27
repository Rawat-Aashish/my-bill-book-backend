package dto

import "time"

type CreateMenuItemRequest struct {
	Category         string   `json:"category"`
	Name             string   `json:"name"`
	ShortDescription string   `json:"short_description"`
	Price            *float64 `json:"price"`
	Ingredients      []string `json:"ingredients"`
}

type UpdateMenuItemRequest struct {
	Category         *string   `json:"category"`
	Name             *string   `json:"name"`
	ShortDescription *string   `json:"short_description"`
	Price            *float64  `json:"price"`
	Ingredients      *[]string `json:"ingredients"`
}

type MenuItemResponse struct {
	ID               uint       `json:"id"`
	Category         string     `json:"category"`
	Name             string     `json:"name"`
	ShortDescription string     `json:"short_description"`
	Price            float64    `json:"price"`
	Ingredients      []string   `json:"ingredients,omitempty"`
	CreatedAt        *time.Time `json:"created_at,omitempty"`
	UpdatedAt        *time.Time `json:"updated_at,omitempty"`
}

type MenuListResponse struct {
	Items      []MenuItemResponse `json:"items"`
	Pagination PaginationResponse `json:"pagination"`
}

type PaginationResponse struct {
	Page       int64 `json:"page"`
	PageSize   int64 `json:"page_size"`
	TotalItems int64 `json:"total_items"`
	TotalPages int64 `json:"total_pages"`
}
