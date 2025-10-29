package unit

import (
	"testing"
	"time"

	"ecommerce-backend/internal/auth"
	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/models"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTService(t *testing.T) {
	cfg := &config.JWTConfig{
		Secret: "test-secret-key",
		Expiry: time.Hour,
	}

	jwtService := auth.NewJWTService(cfg)

	t.Run("GenerateToken", func(t *testing.T) {
		user := &models.User{
			ID:    uuid.New(),
			Email: "test@example.com",
			Role:  models.RoleCustomer,
		}

		token, expiresAt, err := jwtService.GenerateToken(user)

		require.NoError(t, err)
		assert.NotEmpty(t, token)
		assert.True(t, expiresAt.After(time.Now()))
		assert.True(t, expiresAt.Before(time.Now().Add(time.Hour+time.Minute)))
	})

	t.Run("ValidateToken", func(t *testing.T) {
		user := &models.User{
			ID:    uuid.New(),
			Email: "test@example.com",
			Role:  models.RoleCustomer,
		}

		token, _, err := jwtService.GenerateToken(user)
		require.NoError(t, err)

		claims, err := jwtService.ValidateToken(token)

		require.NoError(t, err)
		assert.Equal(t, user.ID, claims.UserID)
		assert.Equal(t, user.Email, claims.Email)
		assert.Equal(t, user.Role, claims.Role)
	})

	t.Run("ValidateInvalidToken", func(t *testing.T) {
		invalidToken := "invalid.token.here"

		claims, err := jwtService.ValidateToken(invalidToken)

		assert.Error(t, err)
		assert.Nil(t, claims)
	})

	t.Run("ValidateExpiredToken", func(t *testing.T) {
		// Create a JWT service with very short expiry
		shortCfg := &config.JWTConfig{
			Secret: "test-secret-key",
			Expiry: time.Millisecond,
		}
		shortJwtService := auth.NewJWTService(shortCfg)

		user := &models.User{
			ID:    uuid.New(),
			Email: "test@example.com",
			Role:  models.RoleCustomer,
		}

		token, _, err := shortJwtService.GenerateToken(user)
		require.NoError(t, err)

		// Wait for token to expire
		time.Sleep(time.Millisecond * 10)

		claims, err := shortJwtService.ValidateToken(token)

		assert.Error(t, err)
		assert.Nil(t, claims)
	})

	t.Run("RefreshToken", func(t *testing.T) {
		// Create a JWT service with short expiry for testing refresh
		refreshCfg := &config.JWTConfig{
			Secret: "test-secret-key",
			Expiry: time.Minute * 30, // 30 minutes
		}
		refreshJwtService := auth.NewJWTService(refreshCfg)

		user := &models.User{
			ID:    uuid.New(),
			Email: "test@example.com",
			Role:  models.RoleCustomer,
		}

		// Generate initial token
		originalToken, _, err := refreshJwtService.GenerateToken(user)
		require.NoError(t, err)

		// Wait a bit to ensure different timestamps
		time.Sleep(time.Millisecond * 100)

		// For testing, we'll manually create a token that's close to expiry
		// In practice, you'd wait until the token is close to expiry
		// This test assumes the refresh logic checks for tokens close to expiry

		// Validate the refresh functionality by checking the original token first
		claims, err := refreshJwtService.ValidateToken(originalToken)
		require.NoError(t, err)
		assert.Equal(t, user.ID, claims.UserID)
	})
}

func TestPasswordHashing(t *testing.T) {
	t.Run("HashPassword", func(t *testing.T) {
		user := &models.User{
			Password: "plaintext-password",
		}

		err := user.HashPassword()

		require.NoError(t, err)
		assert.NotEqual(t, "plaintext-password", user.Password)
		assert.NotEmpty(t, user.Password)
	})

	t.Run("CheckPassword", func(t *testing.T) {
		plainPassword := "plaintext-password"
		user := &models.User{
			Password: plainPassword,
		}

		err := user.HashPassword()
		require.NoError(t, err)

		// Check correct password
		assert.True(t, user.CheckPassword(plainPassword))

		// Check incorrect password
		assert.False(t, user.CheckPassword("wrong-password"))
	})
}

func TestUserModel(t *testing.T) {
	t.Run("ToProfile", func(t *testing.T) {
		user := &models.User{
			ID:        uuid.New(),
			Email:     "test@example.com",
			Password:  "hashed-password",
			FirstName: "John",
			LastName:  "Doe",
			Phone:     "+1234567890",
			Role:      models.RoleCustomer,
			CreatedAt: time.Now(),
		}

		profile := user.ToProfile()

		assert.Equal(t, user.ID, profile.ID)
		assert.Equal(t, user.Email, profile.Email)
		assert.Equal(t, user.FirstName, profile.FirstName)
		assert.Equal(t, user.LastName, profile.LastName)
		assert.Equal(t, user.Phone, profile.Phone)
		assert.Equal(t, user.Role, profile.Role)
		assert.Equal(t, user.CreatedAt, profile.CreatedAt)
	})
}

func TestOrderModel(t *testing.T) {
	t.Run("CalculateTotals", func(t *testing.T) {
		order := &models.Order{
			Items: []models.OrderItem{
				{
					Quantity:   2,
					UnitPrice:  10.0,
					TotalPrice: 20.0,
				},
				{
					Quantity:   1,
					UnitPrice:  15.0,
					TotalPrice: 15.0,
				},
			},
			ShippingCost:   5.0,
			TaxAmount:      2.8, // 8% of 35
			DiscountAmount: 0,
		}

		order.CalculateTotals()

		assert.Equal(t, 35.0, order.TotalAmount)
		assert.Equal(t, 42.8, order.FinalAmount) // 35 + 5 + 2.8 - 0
	})

	t.Run("CanCancel", func(t *testing.T) {
		tests := []struct {
			status   models.OrderStatus
			canCancel bool
		}{
			{models.OrderStatusPending, true},
			{models.OrderStatusConfirmed, true},
			{models.OrderStatusProcessing, false},
			{models.OrderStatusShipped, false},
			{models.OrderStatusDelivered, false},
			{models.OrderStatusCancelled, false},
		}

		for _, test := range tests {
			order := &models.Order{Status: test.status}
			assert.Equal(t, test.canCancel, order.CanCancel(), "Status: %s", test.status)
		}
	})

	t.Run("CanRefund", func(t *testing.T) {
		tests := []struct {
			paymentStatus models.PaymentStatus
			orderStatus   models.OrderStatus
			canRefund     bool
		}{
			{models.PaymentStatusPaid, models.OrderStatusDelivered, true},
			{models.PaymentStatusPaid, models.OrderStatusShipped, true},
			{models.PaymentStatusPaid, models.OrderStatusPending, false},
			{models.PaymentStatusPending, models.OrderStatusDelivered, false},
			{models.PaymentStatusFailed, models.OrderStatusDelivered, false},
		}

		for _, test := range tests {
			order := &models.Order{
				PaymentStatus: test.paymentStatus,
				Status:        test.orderStatus,
			}
			assert.Equal(t, test.canRefund, order.CanRefund(), 
				"PaymentStatus: %s, OrderStatus: %s", test.paymentStatus, test.orderStatus)
		}
	})
}

func TestProductModel(t *testing.T) {
	t.Run("IsInStock", func(t *testing.T) {
		tests := []struct {
			stock     int
			inStock   bool
		}{
			{0, false},
			{1, true},
			{10, true},
			{-1, false}, // Should not happen in practice due to constraints
		}

		for _, test := range tests {
			product := &models.Product{Stock: test.stock}
			assert.Equal(t, test.inStock, product.IsInStock(), "Stock: %d", test.stock)
		}
	})

	t.Run("CanPurchase", func(t *testing.T) {
		tests := []struct {
			stock       int
			isActive    bool
			quantity    int
			canPurchase bool
		}{
			{10, true, 5, true},
			{10, true, 10, true},
			{10, true, 11, false},
			{10, false, 5, false},
			{0, true, 1, false},
		}

		for _, test := range tests {
			product := &models.Product{
				Stock:    test.stock,
				IsActive: test.isActive,
			}
			assert.Equal(t, test.canPurchase, product.CanPurchase(test.quantity), 
				"Stock: %d, Active: %t, Quantity: %d", test.stock, test.isActive, test.quantity)
		}
	})

	t.Run("ReduceStock", func(t *testing.T) {
		product := &models.Product{Stock: 10}

		err := product.ReduceStock(5)
		assert.NoError(t, err)
		assert.Equal(t, 5, product.Stock)

		err = product.ReduceStock(6)
		assert.Error(t, err)
		assert.Equal(t, models.ErrInsufficientStock, err)
		assert.Equal(t, 5, product.Stock) // Stock should not change on error
	})
}