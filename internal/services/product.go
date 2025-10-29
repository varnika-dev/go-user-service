package services

import (
	"database/sql"
	"fmt"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/google/uuid"
	"github.com/lib/pq"
)

// ProductService handles product-related business logic
type ProductService struct {
	db *database.DB
}

// NewProductService creates a new product service
func NewProductService(db *database.DB) *ProductService {
	return &ProductService{db: db}
}

// CreateProduct creates a new product
func (s *ProductService) CreateProduct(req *models.CreateProductRequest) (*models.Product, error) {
	// Check if SKU already exists
	exists, err := s.skuExists(req.SKU)
	if err != nil {
		return nil, fmt.Errorf("failed to check SKU existence: %w", err)
	}
	if exists {
		return nil, fmt.Errorf("product with SKU %s already exists", req.SKU)
	}

	// Check if category exists
	_, err = s.GetCategoryByID(req.CategoryID)
	if err != nil {
		return nil, fmt.Errorf("invalid category: %w", err)
	}

	product := &models.Product{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		SKU:         req.SKU,
		CategoryID:  req.CategoryID,
		Stock:       req.Stock,
		Images:      req.Images,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `
		INSERT INTO products (id, name, description, price, sku, category_id, stock, images, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11)
		RETURNING id, created_at, updated_at`

	err = s.db.QueryRow(
		query,
		product.ID, product.Name, product.Description, product.Price, product.SKU,
		product.CategoryID, product.Stock, pq.Array(product.Images), product.IsActive,
		product.CreatedAt, product.UpdatedAt,
	).Scan(&product.ID, &product.CreatedAt, &product.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create product: %w", err)
	}

	return product, nil
}

// GetProductByID retrieves a product by ID
func (s *ProductService) GetProductByID(id uuid.UUID) (*models.Product, error) {
	product := &models.Product{}
	query := `
		SELECT p.id, p.name, p.description, p.price, p.sku, p.category_id, p.stock, p.images, p.is_active, p.created_at, p.updated_at,
		       c.name as category_name, c.description as category_description
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id
		WHERE p.id = $1`

	var categoryName, categoryDescription sql.NullString
	err := s.db.QueryRow(query, id).Scan(
		&product.ID, &product.Name, &product.Description, &product.Price, &product.SKU,
		&product.CategoryID, &product.Stock, pq.Array(&product.Images), &product.IsActive,
		&product.CreatedAt, &product.UpdatedAt, &categoryName, &categoryDescription,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrProductNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get product: %w", err)
	}

	// Set category if available
	if categoryName.Valid {
		product.Category = &models.Category{
			ID:          product.CategoryID,
			Name:        categoryName.String,
			Description: categoryDescription.String,
		}
	}

	return product, nil
}

// ListProducts retrieves a list of products with filtering
func (s *ProductService) ListProducts(filter *models.ProductFilter, page, perPage int) (*models.ProductListResponse, error) {
	offset := (page - 1) * perPage

	// Build WHERE clause
	whereClause, args := s.buildProductWhereClause(filter)

	// Get total count
	countQuery := "SELECT COUNT(*) FROM products p " + whereClause
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get product count: %w", err)
	}

	// Get products
	query := `
		SELECT p.id, p.name, p.description, p.price, p.sku, p.category_id, p.stock, p.images, p.is_active, p.created_at, p.updated_at,
		       c.name as category_name, c.description as category_description
		FROM products p
		LEFT JOIN categories c ON p.category_id = c.id ` +
		whereClause + `
		ORDER BY p.created_at DESC
		LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)

	args = append(args, perPage, offset)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list products: %w", err)
	}
	defer rows.Close()

	var products []models.Product
	for rows.Next() {
		var product models.Product
		var categoryName, categoryDescription sql.NullString

		err := rows.Scan(
			&product.ID, &product.Name, &product.Description, &product.Price, &product.SKU,
			&product.CategoryID, &product.Stock, pq.Array(&product.Images), &product.IsActive,
			&product.CreatedAt, &product.UpdatedAt, &categoryName, &categoryDescription,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan product: %w", err)
		}

		// Set category if available
		if categoryName.Valid {
			product.Category = &models.Category{
				ID:          product.CategoryID,
				Name:        categoryName.String,
				Description: categoryDescription.String,
			}
		}

		products = append(products, product)
	}

	totalPages := (total + perPage - 1) / perPage

	return &models.ProductListResponse{
		Products:   products,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// UpdateProduct updates a product
func (s *ProductService) UpdateProduct(id uuid.UUID, req *models.UpdateProductRequest) (*models.Product, error) {
	// Check if product exists
	product, err := s.GetProductByID(id)
	if err != nil {
		return nil, err
	}

	// Update fields
	if req.Name != "" {
		product.Name = req.Name
	}
	if req.Description != "" {
		product.Description = req.Description
	}
	if req.Price > 0 {
		product.Price = req.Price
	}
	if req.Stock >= 0 {
		product.Stock = req.Stock
	}
	if req.Images != nil {
		product.Images = req.Images
	}
	if req.IsActive != nil {
		product.IsActive = *req.IsActive
	}

	product.UpdatedAt = time.Now()

	query := `
		UPDATE products
		SET name = $2, description = $3, price = $4, stock = $5, images = $6, is_active = $7, updated_at = $8
		WHERE id = $1
		RETURNING updated_at`

	err = s.db.QueryRow(
		query,
		product.ID, product.Name, product.Description, product.Price,
		product.Stock, pq.Array(product.Images), product.IsActive, product.UpdatedAt,
	).Scan(&product.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to update product: %w", err)
	}

	return product, nil
}

// DeleteProduct soft deletes a product
func (s *ProductService) DeleteProduct(id uuid.UUID) error {
	query := "UPDATE products SET is_active = false, updated_at = $2 WHERE id = $1 AND is_active = true"
	result, err := s.db.Exec(query, id, time.Now())
	if err != nil {
		return fmt.Errorf("failed to delete product: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return models.ErrProductNotFound
	}

	return nil
}

// Category methods

// CreateCategory creates a new category
func (s *ProductService) CreateCategory(req *models.CreateCategoryRequest) (*models.Category, error) {
	category := &models.Category{
		ID:          uuid.New(),
		Name:        req.Name,
		Description: req.Description,
		ParentID:    req.ParentID,
		IsActive:    true,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	query := `
		INSERT INTO categories (id, name, description, parent_id, is_active, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7)
		RETURNING id, created_at, updated_at`

	err := s.db.QueryRow(
		query,
		category.ID, category.Name, category.Description, category.ParentID,
		category.IsActive, category.CreatedAt, category.UpdatedAt,
	).Scan(&category.ID, &category.CreatedAt, &category.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create category: %w", err)
	}

	return category, nil
}

// GetCategoryByID retrieves a category by ID
func (s *ProductService) GetCategoryByID(id uuid.UUID) (*models.Category, error) {
	category := &models.Category{}
	query := `
		SELECT id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories
		WHERE id = $1`

	err := s.db.QueryRow(query, id).Scan(
		&category.ID, &category.Name, &category.Description, &category.ParentID,
		&category.IsActive, &category.CreatedAt, &category.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrCategoryNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get category: %w", err)
	}

	return category, nil
}

// ListCategories retrieves all active categories
func (s *ProductService) ListCategories() ([]models.Category, error) {
	query := `
		SELECT id, name, description, parent_id, is_active, created_at, updated_at
		FROM categories
		WHERE is_active = true
		ORDER BY name`

	rows, err := s.db.Query(query)
	if err != nil {
		return nil, fmt.Errorf("failed to list categories: %w", err)
	}
	defer rows.Close()

	var categories []models.Category
	for rows.Next() {
		var category models.Category
		err := rows.Scan(
			&category.ID, &category.Name, &category.Description, &category.ParentID,
			&category.IsActive, &category.CreatedAt, &category.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan category: %w", err)
		}
		categories = append(categories, category)
	}

	return categories, nil
}

// Helper methods

func (s *ProductService) skuExists(sku string) (bool, error) {
	var count int
	query := "SELECT COUNT(*) FROM products WHERE sku = $1"
	err := s.db.QueryRow(query, sku).Scan(&count)
	if err != nil {
		return false, err
	}
	return count > 0, nil
}

func (s *ProductService) buildProductWhereClause(filter *models.ProductFilter) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argCount := 0

	if filter == nil {
		return "WHERE p.is_active = true", nil
	}

	// Always filter active products
	conditions = append(conditions, "p.is_active = true")

	if filter.CategoryID != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("p.category_id = $%d", argCount))
		args = append(args, *filter.CategoryID)
	}

	if filter.MinPrice != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("p.price >= $%d", argCount))
		args = append(args, *filter.MinPrice)
	}

	if filter.MaxPrice != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("p.price <= $%d", argCount))
		args = append(args, *filter.MaxPrice)
	}

	if filter.InStock != nil && *filter.InStock {
		conditions = append(conditions, "p.stock > 0")
	}

	if filter.Search != "" {
		argCount++
		conditions = append(conditions, fmt.Sprintf("to_tsvector('english', p.name || ' ' || COALESCE(p.description, '')) @@ plainto_tsquery('english', $%d)", argCount))
		args = append(args, filter.Search)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	return whereClause, args
}