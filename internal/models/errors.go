package models

import "errors"

// Common errors used throughout the application
var (
	// User errors
	ErrUserNotFound      = errors.New("user not found")
	ErrUserAlreadyExists = errors.New("user already exists")
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrUnauthorized      = errors.New("unauthorized")
	ErrForbidden         = errors.New("forbidden")

	// Product errors
	ErrProductNotFound    = errors.New("product not found")
	ErrInsufficientStock  = errors.New("insufficient stock")
	ErrProductNotActive   = errors.New("product is not active")
	ErrCategoryNotFound   = errors.New("category not found")

	// Order errors
	ErrOrderNotFound      = errors.New("order not found")
	ErrOrderCannotCancel  = errors.New("order cannot be cancelled")
	ErrOrderCannotRefund  = errors.New("order cannot be refunded")
	ErrInvalidOrderStatus = errors.New("invalid order status")

	// Payment errors
	ErrPaymentFailed      = errors.New("payment failed")
	ErrPaymentNotFound    = errors.New("payment not found")
	ErrRefundFailed       = errors.New("refund failed")

	// Validation errors
	ErrInvalidInput       = errors.New("invalid input")
	ErrValidationFailed   = errors.New("validation failed")

	// Database errors
	ErrDatabaseConnection = errors.New("database connection error")
	ErrDatabaseQuery      = errors.New("database query error")

	// General errors
	ErrInternalServer     = errors.New("internal server error")
	ErrNotFound           = errors.New("resource not found")
	ErrBadRequest         = errors.New("bad request")
)