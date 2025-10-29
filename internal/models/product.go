package models

import (
	"time"

	"github.com/google/uuid"
)

// Product represents a product in the system
type Product struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name" validate:"required"`
	Description string    `json:"description" db:"description"`
	Price       float64   `json:"price" db:"price" validate:"required,gt=0"`
	SKU         string    `json:"sku" db:"sku" validate:"required"`
	CategoryID  uuid.UUID `json:"category_id" db:"category_id"`
	Category    *Category `json:"category,omitempty"`
	Stock       int       `json:"stock" db:"stock" validate:"gte=0"`
	Images      []string  `json:"images" db:"images"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// Category represents a product category
type Category struct {
	ID          uuid.UUID `json:"id" db:"id"`
	Name        string    `json:"name" db:"name" validate:"required"`
	Description string    `json:"description" db:"description"`
	ParentID    *uuid.UUID `json:"parent_id,omitempty" db:"parent_id"`
	IsActive    bool      `json:"is_active" db:"is_active"`
	CreatedAt   time.Time `json:"created_at" db:"created_at"`
	UpdatedAt   time.Time `json:"updated_at" db:"updated_at"`
}

// CreateProductRequest represents the request to create a new product
type CreateProductRequest struct {
	Name        string    `json:"name" validate:"required"`
	Description string    `json:"description"`
	Price       float64   `json:"price" validate:"required,gt=0"`
	SKU         string    `json:"sku" validate:"required"`
	CategoryID  uuid.UUID `json:"category_id" validate:"required"`
	Stock       int       `json:"stock" validate:"gte=0"`
	Images      []string  `json:"images"`
}

// UpdateProductRequest represents the request to update a product
type UpdateProductRequest struct {
	Name        string   `json:"name"`
	Description string   `json:"description"`
	Price       float64  `json:"price" validate:"omitempty,gt=0"`
	Stock       int      `json:"stock" validate:"omitempty,gte=0"`
	Images      []string `json:"images"`
	IsActive    *bool    `json:"is_active"`
}

// CreateCategoryRequest represents the request to create a new category
type CreateCategoryRequest struct {
	Name        string     `json:"name" validate:"required"`
	Description string     `json:"description"`
	ParentID    *uuid.UUID `json:"parent_id"`
}

// UpdateCategoryRequest represents the request to update a category
type UpdateCategoryRequest struct {
	Name        string `json:"name"`
	Description string `json:"description"`
	IsActive    *bool  `json:"is_active"`
}

// ProductFilter represents filters for product queries
type ProductFilter struct {
	CategoryID *uuid.UUID `json:"category_id"`
	MinPrice   *float64   `json:"min_price"`
	MaxPrice   *float64   `json:"max_price"`
	InStock    *bool      `json:"in_stock"`
	IsActive   *bool      `json:"is_active"`
	Search     string     `json:"search"`
}

// ProductListResponse represents the response for product list
type ProductListResponse struct {
	Products   []Product `json:"products"`
	Total      int       `json:"total"`
	Page       int       `json:"page"`
	PerPage    int       `json:"per_page"`
	TotalPages int       `json:"total_pages"`
}

// IsInStock checks if the product is in stock
func (p *Product) IsInStock() bool {
	return p.Stock > 0
}

// CanPurchase checks if the product can be purchased
func (p *Product) CanPurchase(quantity int) bool {
	return p.IsActive && p.Stock >= quantity
}

// ReduceStock reduces the product stock by the given quantity
func (p *Product) ReduceStock(quantity int) error {
	if p.Stock < quantity {
		return ErrInsufficientStock
	}
	p.Stock -= quantity
	return nil
}