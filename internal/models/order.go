package models

import (
	"time"

	"github.com/google/uuid"
)

// Order represents an order in the system
type Order struct {
	ID            uuid.UUID   `json:"id" db:"id"`
	UserID        uuid.UUID   `json:"user_id" db:"user_id"`
	User          *User       `json:"user,omitempty"`
	Items         []OrderItem `json:"items,omitempty"`
	Status        OrderStatus `json:"status" db:"status"`
	TotalAmount   float64     `json:"total_amount" db:"total_amount"`
	ShippingCost  float64     `json:"shipping_cost" db:"shipping_cost"`
	TaxAmount     float64     `json:"tax_amount" db:"tax_amount"`
	DiscountAmount float64    `json:"discount_amount" db:"discount_amount"`
	FinalAmount   float64     `json:"final_amount" db:"final_amount"`
	PaymentID     *string     `json:"payment_id,omitempty" db:"payment_id"`
	PaymentStatus PaymentStatus `json:"payment_status" db:"payment_status"`
	ShippingAddress Address   `json:"shipping_address" db:"shipping_address"`
	BillingAddress  Address   `json:"billing_address" db:"billing_address"`
	Notes         string      `json:"notes" db:"notes"`
	CreatedAt     time.Time   `json:"created_at" db:"created_at"`
	UpdatedAt     time.Time   `json:"updated_at" db:"updated_at"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ID        uuid.UUID `json:"id" db:"id"`
	OrderID   uuid.UUID `json:"order_id" db:"order_id"`
	ProductID uuid.UUID `json:"product_id" db:"product_id"`
	Product   *Product  `json:"product,omitempty"`
	Quantity  int       `json:"quantity" db:"quantity" validate:"required,gt=0"`
	UnitPrice float64   `json:"unit_price" db:"unit_price"`
	TotalPrice float64  `json:"total_price" db:"total_price"`
	CreatedAt time.Time `json:"created_at" db:"created_at"`
}

// Address represents a shipping or billing address
type Address struct {
	Street     string `json:"street" validate:"required"`
	City       string `json:"city" validate:"required"`
	State      string `json:"state" validate:"required"`
	PostalCode string `json:"postal_code" validate:"required"`
	Country    string `json:"country" validate:"required"`
}

// OrderStatus represents the status of an order
type OrderStatus string

const (
	OrderStatusPending    OrderStatus = "pending"
	OrderStatusConfirmed  OrderStatus = "confirmed"
	OrderStatusProcessing OrderStatus = "processing"
	OrderStatusShipped    OrderStatus = "shipped"
	OrderStatusDelivered  OrderStatus = "delivered"
	OrderStatusCancelled  OrderStatus = "cancelled"
	OrderStatusReturned   OrderStatus = "returned"
)

// PaymentStatus represents the payment status of an order
type PaymentStatus string

const (
	PaymentStatusPending   PaymentStatus = "pending"
	PaymentStatusPaid      PaymentStatus = "paid"
	PaymentStatusFailed    PaymentStatus = "failed"
	PaymentStatusRefunded  PaymentStatus = "refunded"
	PaymentStatusCancelled PaymentStatus = "cancelled"
)

// CreateOrderRequest represents the request to create a new order
type CreateOrderRequest struct {
	Items           []CreateOrderItemRequest `json:"items" validate:"required,min=1,dive"`
	ShippingAddress Address                  `json:"shipping_address" validate:"required"`
	BillingAddress  Address                  `json:"billing_address" validate:"required"`
	Notes           string                   `json:"notes"`
}

// CreateOrderItemRequest represents an item in the create order request
type CreateOrderItemRequest struct {
	ProductID uuid.UUID `json:"product_id" validate:"required"`
	Quantity  int       `json:"quantity" validate:"required,gt=0"`
}

// UpdateOrderStatusRequest represents the request to update order status
type UpdateOrderStatusRequest struct {
	Status OrderStatus `json:"status" validate:"required"`
	Notes  string      `json:"notes"`
}

// OrderFilter represents filters for order queries
type OrderFilter struct {
	UserID        *uuid.UUID     `json:"user_id"`
	Status        *OrderStatus   `json:"status"`
	PaymentStatus *PaymentStatus `json:"payment_status"`
	DateFrom      *time.Time     `json:"date_from"`
	DateTo        *time.Time     `json:"date_to"`
}

// OrderListResponse represents the response for order list
type OrderListResponse struct {
	Orders     []Order `json:"orders"`
	Total      int     `json:"total"`
	Page       int     `json:"page"`
	PerPage    int     `json:"per_page"`
	TotalPages int     `json:"total_pages"`
}

// CalculateTotals calculates the order totals
func (o *Order) CalculateTotals() {
	o.TotalAmount = 0
	for _, item := range o.Items {
		o.TotalAmount += item.TotalPrice
	}
	
	// Calculate final amount (total + shipping + tax - discount)
	o.FinalAmount = o.TotalAmount + o.ShippingCost + o.TaxAmount - o.DiscountAmount
}

// CanCancel checks if the order can be cancelled
func (o *Order) CanCancel() bool {
	return o.Status == OrderStatusPending || o.Status == OrderStatusConfirmed
}

// CanRefund checks if the order can be refunded
func (o *Order) CanRefund() bool {
	return o.PaymentStatus == PaymentStatusPaid && 
		   (o.Status == OrderStatusDelivered || o.Status == OrderStatusShipped)
}

// IsCompleted checks if the order is completed
func (o *Order) IsCompleted() bool {
	return o.Status == OrderStatusDelivered
}