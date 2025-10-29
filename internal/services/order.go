package services

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"strings"
	"time"

	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"

	"github.com/google/uuid"
)

// OrderService handles order-related business logic
type OrderService struct {
	db             *database.DB
	productService *ProductService
}

// NewOrderService creates a new order service
func NewOrderService(db *database.DB, productService *ProductService) *OrderService {
	return &OrderService{
		db:             db,
		productService: productService,
	}
}

// CreateOrder creates a new order
func (s *OrderService) CreateOrder(userID uuid.UUID, req *models.CreateOrderRequest) (*models.Order, error) {
	// Start transaction
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Validate and calculate order items
	var orderItems []models.OrderItem
	var totalAmount float64

	for _, itemReq := range req.Items {
		// Get product
		product, err := s.productService.GetProductByID(itemReq.ProductID)
		if err != nil {
			return nil, fmt.Errorf("invalid product %s: %w", itemReq.ProductID, err)
		}

		// Check if product can be purchased
		if !product.CanPurchase(itemReq.Quantity) {
			return nil, fmt.Errorf("product %s is not available or insufficient stock", product.Name)
		}

		// Create order item
		orderItem := models.OrderItem{
			ID:         uuid.New(),
			ProductID:  itemReq.ProductID,
			Product:    product,
			Quantity:   itemReq.Quantity,
			UnitPrice:  product.Price,
			TotalPrice: product.Price * float64(itemReq.Quantity),
			CreatedAt:  time.Now(),
		}

		orderItems = append(orderItems, orderItem)
		totalAmount += orderItem.TotalPrice
	}

	// Create order
	order := &models.Order{
		ID:              uuid.New(),
		UserID:          userID,
		Items:           orderItems,
		Status:          models.OrderStatusPending,
		TotalAmount:     totalAmount,
		ShippingCost:    10.0, // Fixed shipping cost for demo
		TaxAmount:       totalAmount * 0.08, // 8% tax
		DiscountAmount:  0,
		PaymentStatus:   models.PaymentStatusPending,
		ShippingAddress: req.ShippingAddress,
		BillingAddress:  req.BillingAddress,
		Notes:           req.Notes,
		CreatedAt:       time.Now(),
		UpdatedAt:       time.Now(),
	}

	// Calculate final amount
	order.CalculateTotals()

	// Marshal addresses to JSON
	shippingAddressJSON, err := json.Marshal(order.ShippingAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal shipping address: %w", err)
	}

	billingAddressJSON, err := json.Marshal(order.BillingAddress)
	if err != nil {
		return nil, fmt.Errorf("failed to marshal billing address: %w", err)
	}

	// Insert order
	orderQuery := `
		INSERT INTO orders (id, user_id, status, total_amount, shipping_cost, tax_amount, discount_amount, final_amount, payment_status, shipping_address, billing_address, notes, created_at, updated_at)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13, $14)
		RETURNING id, created_at, updated_at`

	err = tx.QueryRow(
		orderQuery,
		order.ID, order.UserID, order.Status, order.TotalAmount, order.ShippingCost,
		order.TaxAmount, order.DiscountAmount, order.FinalAmount, order.PaymentStatus,
		shippingAddressJSON, billingAddressJSON, order.Notes, order.CreatedAt, order.UpdatedAt,
	).Scan(&order.ID, &order.CreatedAt, &order.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to create order: %w", err)
	}

	// Insert order items and update product stock
	for i, item := range orderItems {
		item.OrderID = order.ID

		// Insert order item
		itemQuery := `
			INSERT INTO order_items (id, order_id, product_id, quantity, unit_price, total_price, created_at)
			VALUES ($1, $2, $3, $4, $5, $6, $7)`

		_, err = tx.Exec(
			itemQuery,
			item.ID, item.OrderID, item.ProductID, item.Quantity,
			item.UnitPrice, item.TotalPrice, item.CreatedAt,
		)

		if err != nil {
			return nil, fmt.Errorf("failed to create order item: %w", err)
		}

		// Update product stock
		stockQuery := "UPDATE products SET stock = stock - $1 WHERE id = $2"
		_, err = tx.Exec(stockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to update product stock: %w", err)
		}

		orderItems[i] = item
	}

	order.Items = orderItems

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return order, nil
}

// GetOrderByID retrieves an order by ID
func (s *OrderService) GetOrderByID(id uuid.UUID) (*models.Order, error) {
	order := &models.Order{}
	var shippingAddressJSON, billingAddressJSON []byte

	query := `
		SELECT id, user_id, status, total_amount, shipping_cost, tax_amount, discount_amount, final_amount, payment_id, payment_status, shipping_address, billing_address, notes, created_at, updated_at
		FROM orders
		WHERE id = $1`

	err := s.db.QueryRow(query, id).Scan(
		&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.ShippingCost,
		&order.TaxAmount, &order.DiscountAmount, &order.FinalAmount, &order.PaymentID,
		&order.PaymentStatus, &shippingAddressJSON, &billingAddressJSON, &order.Notes,
		&order.CreatedAt, &order.UpdatedAt,
	)

	if err == sql.ErrNoRows {
		return nil, models.ErrOrderNotFound
	}
	if err != nil {
		return nil, fmt.Errorf("failed to get order: %w", err)
	}

	// Unmarshal addresses
	if err = json.Unmarshal(shippingAddressJSON, &order.ShippingAddress); err != nil {
		return nil, fmt.Errorf("failed to unmarshal shipping address: %w", err)
	}

	if err = json.Unmarshal(billingAddressJSON, &order.BillingAddress); err != nil {
		return nil, fmt.Errorf("failed to unmarshal billing address: %w", err)
	}

	// Get order items
	order.Items, err = s.getOrderItems(order.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}

	return order, nil
}

// GetUserOrders retrieves orders for a specific user
func (s *OrderService) GetUserOrders(userID uuid.UUID, page, perPage int) (*models.OrderListResponse, error) {
	offset := (page - 1) * perPage

	// Get total count
	var total int
	countQuery := "SELECT COUNT(*) FROM orders WHERE user_id = $1"
	err := s.db.QueryRow(countQuery, userID).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get order count: %w", err)
	}

	// Get orders
	query := `
		SELECT id, user_id, status, total_amount, shipping_cost, tax_amount, discount_amount, final_amount, payment_id, payment_status, shipping_address, billing_address, notes, created_at, updated_at
		FROM orders
		WHERE user_id = $1
		ORDER BY created_at DESC
		LIMIT $2 OFFSET $3`

	rows, err := s.db.Query(query, userID, perPage, offset)
	if err != nil {
		return nil, fmt.Errorf("failed to list user orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var shippingAddressJSON, billingAddressJSON []byte

		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.ShippingCost,
			&order.TaxAmount, &order.DiscountAmount, &order.FinalAmount, &order.PaymentID,
			&order.PaymentStatus, &shippingAddressJSON, &billingAddressJSON, &order.Notes,
			&order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Unmarshal addresses
		if err = json.Unmarshal(shippingAddressJSON, &order.ShippingAddress); err != nil {
			return nil, fmt.Errorf("failed to unmarshal shipping address: %w", err)
		}

		if err = json.Unmarshal(billingAddressJSON, &order.BillingAddress); err != nil {
			return nil, fmt.Errorf("failed to unmarshal billing address: %w", err)
		}

		// Get order items
		order.Items, err = s.getOrderItems(order.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get order items: %w", err)
		}

		orders = append(orders, order)
	}

	totalPages := (total + perPage - 1) / perPage

	return &models.OrderListResponse{
		Orders:     orders,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// ListOrders retrieves all orders with filtering (admin only)
func (s *OrderService) ListOrders(filter *models.OrderFilter, page, perPage int) (*models.OrderListResponse, error) {
	offset := (page - 1) * perPage

	// Build WHERE clause
	whereClause, args := s.buildOrderWhereClause(filter)

	// Get total count
	countQuery := "SELECT COUNT(*) FROM orders " + whereClause
	var total int
	err := s.db.QueryRow(countQuery, args...).Scan(&total)
	if err != nil {
		return nil, fmt.Errorf("failed to get order count: %w", err)
	}

	// Get orders
	query := `
		SELECT id, user_id, status, total_amount, shipping_cost, tax_amount, discount_amount, final_amount, payment_id, payment_status, shipping_address, billing_address, notes, created_at, updated_at
		FROM orders ` +
		whereClause + `
		ORDER BY created_at DESC
		LIMIT $` + fmt.Sprintf("%d", len(args)+1) + ` OFFSET $` + fmt.Sprintf("%d", len(args)+2)

	args = append(args, perPage, offset)
	rows, err := s.db.Query(query, args...)
	if err != nil {
		return nil, fmt.Errorf("failed to list orders: %w", err)
	}
	defer rows.Close()

	var orders []models.Order
	for rows.Next() {
		var order models.Order
		var shippingAddressJSON, billingAddressJSON []byte

		err := rows.Scan(
			&order.ID, &order.UserID, &order.Status, &order.TotalAmount, &order.ShippingCost,
			&order.TaxAmount, &order.DiscountAmount, &order.FinalAmount, &order.PaymentID,
			&order.PaymentStatus, &shippingAddressJSON, &billingAddressJSON, &order.Notes,
			&order.CreatedAt, &order.UpdatedAt,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order: %w", err)
		}

		// Unmarshal addresses
		if err = json.Unmarshal(shippingAddressJSON, &order.ShippingAddress); err != nil {
			return nil, fmt.Errorf("failed to unmarshal shipping address: %w", err)
		}

		if err = json.Unmarshal(billingAddressJSON, &order.BillingAddress); err != nil {
			return nil, fmt.Errorf("failed to unmarshal billing address: %w", err)
		}

		orders = append(orders, order)
	}

	totalPages := (total + perPage - 1) / perPage

	return &models.OrderListResponse{
		Orders:     orders,
		Total:      total,
		Page:       page,
		PerPage:    perPage,
		TotalPages: totalPages,
	}, nil
}

// UpdateOrderStatus updates the status of an order
func (s *OrderService) UpdateOrderStatus(id uuid.UUID, req *models.UpdateOrderStatusRequest) (*models.Order, error) {
	// Check if order exists
	order, err := s.GetOrderByID(id)
	if err != nil {
		return nil, err
	}

	// Update status
	order.Status = req.Status
	if req.Notes != "" {
		order.Notes = req.Notes
	}
	order.UpdatedAt = time.Now()

	query := `
		UPDATE orders
		SET status = $2, notes = $3, updated_at = $4
		WHERE id = $1
		RETURNING updated_at`

	err = s.db.QueryRow(
		query,
		order.ID, order.Status, order.Notes, order.UpdatedAt,
	).Scan(&order.UpdatedAt)

	if err != nil {
		return nil, fmt.Errorf("failed to update order status: %w", err)
	}

	return order, nil
}

// CancelOrder cancels an order
func (s *OrderService) CancelOrder(id uuid.UUID) (*models.Order, error) {
	// Get order
	order, err := s.GetOrderByID(id)
	if err != nil {
		return nil, err
	}

	// Check if order can be cancelled
	if !order.CanCancel() {
		return nil, models.ErrOrderCannotCancel
	}

	// Start transaction to restore stock
	tx, err := s.db.Begin()
	if err != nil {
		return nil, fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Update order status
	order.Status = models.OrderStatusCancelled
	order.UpdatedAt = time.Now()

	orderQuery := "UPDATE orders SET status = $2, updated_at = $3 WHERE id = $1"
	_, err = tx.Exec(orderQuery, order.ID, order.Status, order.UpdatedAt)
	if err != nil {
		return nil, fmt.Errorf("failed to cancel order: %w", err)
	}

	// Restore product stock
	for _, item := range order.Items {
		stockQuery := "UPDATE products SET stock = stock + $1 WHERE id = $2"
		_, err = tx.Exec(stockQuery, item.Quantity, item.ProductID)
		if err != nil {
			return nil, fmt.Errorf("failed to restore product stock: %w", err)
		}
	}

	// Commit transaction
	if err = tx.Commit(); err != nil {
		return nil, fmt.Errorf("failed to commit transaction: %w", err)
	}

	return order, nil
}

// Helper methods

func (s *OrderService) getOrderItems(orderID uuid.UUID) ([]models.OrderItem, error) {
	query := `
		SELECT oi.id, oi.order_id, oi.product_id, oi.quantity, oi.unit_price, oi.total_price, oi.created_at,
		       p.name, p.description, p.price, p.sku, p.images
		FROM order_items oi
		LEFT JOIN products p ON oi.product_id = p.id
		WHERE oi.order_id = $1
		ORDER BY oi.created_at`

	rows, err := s.db.Query(query, orderID)
	if err != nil {
		return nil, fmt.Errorf("failed to get order items: %w", err)
	}
	defer rows.Close()

	var items []models.OrderItem
	for rows.Next() {
		var item models.OrderItem
		var product models.Product
		var productName, productDescription, productSKU sql.NullString
		var productPrice sql.NullFloat64

		err := rows.Scan(
			&item.ID, &item.OrderID, &item.ProductID, &item.Quantity,
			&item.UnitPrice, &item.TotalPrice, &item.CreatedAt,
			&productName, &productDescription, &productPrice, &productSKU,
		)
		if err != nil {
			return nil, fmt.Errorf("failed to scan order item: %w", err)
		}

		// Set product information if available
		if productName.Valid {
			product.ID = item.ProductID
			product.Name = productName.String
			product.Description = productDescription.String
			product.Price = productPrice.Float64
			product.SKU = productSKU.String
			item.Product = &product
		}

		items = append(items, item)
	}

	return items, nil
}

func (s *OrderService) buildOrderWhereClause(filter *models.OrderFilter) (string, []interface{}) {
	var conditions []string
	var args []interface{}
	argCount := 0

	if filter == nil {
		return "", nil
	}

	if filter.UserID != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("user_id = $%d", argCount))
		args = append(args, *filter.UserID)
	}

	if filter.Status != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("status = $%d", argCount))
		args = append(args, *filter.Status)
	}

	if filter.PaymentStatus != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("payment_status = $%d", argCount))
		args = append(args, *filter.PaymentStatus)
	}

	if filter.DateFrom != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("created_at >= $%d", argCount))
		args = append(args, *filter.DateFrom)
	}

	if filter.DateTo != nil {
		argCount++
		conditions = append(conditions, fmt.Sprintf("created_at <= $%d", argCount))
		args = append(args, *filter.DateTo)
	}

	whereClause := ""
	if len(conditions) > 0 {
		whereClause = "WHERE " + strings.Join(conditions, " AND ")
	}

	return whereClause, args
}