# API Examples

This document provides examples of how to use the E-Commerce Backend API.

## Base URL

```
http://localhost:8080/api/v1
```

## Authentication

Most endpoints require authentication. Include the JWT token in the Authorization header:

```
Authorization: Bearer <your-jwt-token>
```

## User Authentication

### Register a New User

```bash
curl -X POST http://localhost:8080/api/v1/auth/register \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "+1234567890"
  }'
```

**Response:**
```json
{
  "id": "123e4567-e89b-12d3-a456-426614174000",
  "email": "john.doe@example.com",
  "first_name": "John",
  "last_name": "Doe",
  "phone": "+1234567890",
  "role": "customer",
  "created_at": "2023-12-01T10:00:00Z"
}
```

### Login

```bash
curl -X POST http://localhost:8080/api/v1/auth/login \
  -H "Content-Type: application/json" \
  -d '{
    "email": "john.doe@example.com",
    "password": "password123"
  }'
```

**Response:**
```json
{
  "token": "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9...",
  "expires_at": "2023-12-02T10:00:00Z",
  "user": {
    "id": "123e4567-e89b-12d3-a456-426614174000",
    "email": "john.doe@example.com",
    "first_name": "John",
    "last_name": "Doe",
    "phone": "+1234567890",
    "role": "customer",
    "created_at": "2023-12-01T10:00:00Z"
  }
}
```

## Product Management

### List Products

```bash
# Basic listing
curl http://localhost:8080/api/v1/products

# With filters
curl "http://localhost:8080/api/v1/products?page=1&per_page=10&min_price=100&max_price=1000&in_stock=true&search=phone"
```

**Response:**
```json
{
  "products": [
    {
      "id": "456e7890-e89b-12d3-a456-426614174001",
      "name": "iPhone 15 Pro",
      "description": "Latest Apple iPhone with advanced features",
      "price": 999.99,
      "sku": "IPHONE15PRO",
      "category_id": "789e1234-e89b-12d3-a456-426614174002",
      "category": {
        "id": "789e1234-e89b-12d3-a456-426614174002",
        "name": "Electronics",
        "description": "Electronic devices and gadgets"
      },
      "stock": 50,
      "images": ["https://example.com/iphone15pro.jpg"],
      "is_active": true,
      "created_at": "2023-12-01T10:00:00Z",
      "updated_at": "2023-12-01T10:00:00Z"
    }
  ],
  "total": 1,
  "page": 1,
  "per_page": 10,
  "total_pages": 1
}
```

### Get Single Product

```bash
curl http://localhost:8080/api/v1/products/456e7890-e89b-12d3-a456-426614174001
```

### Create Product (Admin Only)

```bash
curl -X POST http://localhost:8080/api/v1/admin/products \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{
    "name": "New Product",
    "description": "Product description",
    "price": 99.99,
    "sku": "NEWPRODUCT",
    "category_id": "789e1234-e89b-12d3-a456-426614174002",
    "stock": 100,
    "images": ["https://example.com/product.jpg"]
  }'
```

## Order Management

### Create Order

```bash
curl -X POST http://localhost:8080/api/v1/orders \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <user-token>" \
  -d '{
    "items": [
      {
        "product_id": "456e7890-e89b-12d3-a456-426614174001",
        "quantity": 2
      },
      {
        "product_id": "456e7890-e89b-12d3-a456-426614174003",
        "quantity": 1
      }
    ],
    "shipping_address": {
      "street": "123 Main St",
      "city": "New York",
      "state": "NY",
      "postal_code": "10001",
      "country": "USA"
    },
    "billing_address": {
      "street": "123 Main St",
      "city": "New York",
      "state": "NY",
      "postal_code": "10001",
      "country": "USA"
    },
    "notes": "Please deliver during business hours"
  }'
```

**Response:**
```json
{
  "id": "789e1234-e89b-12d3-a456-426614174004",
  "user_id": "123e4567-e89b-12d3-a456-426614174000",
  "items": [
    {
      "id": "abc12345-e89b-12d3-a456-426614174005",
      "product_id": "456e7890-e89b-12d3-a456-426614174001",
      "product": {
        "id": "456e7890-e89b-12d3-a456-426614174001",
        "name": "iPhone 15 Pro",
        "price": 999.99,
        "sku": "IPHONE15PRO"
      },
      "quantity": 2,
      "unit_price": 999.99,
      "total_price": 1999.98
    }
  ],
  "status": "pending",
  "total_amount": 1999.98,
  "shipping_cost": 10.00,
  "tax_amount": 159.99,
  "discount_amount": 0,
  "final_amount": 2169.97,
  "payment_status": "pending",
  "shipping_address": {
    "street": "123 Main St",
    "city": "New York",
    "state": "NY",
    "postal_code": "10001",
    "country": "USA"
  },
  "billing_address": {
    "street": "123 Main St",
    "city": "New York",
    "state": "NY",
    "postal_code": "10001",
    "country": "USA"
  },
  "notes": "Please deliver during business hours",
  "created_at": "2023-12-01T10:00:00Z",
  "updated_at": "2023-12-01T10:00:00Z"
}
```

### Get User Orders

```bash
curl "http://localhost:8080/api/v1/users/orders?page=1&per_page=10" \
  -H "Authorization: Bearer <user-token>"
```

### Cancel Order

```bash
curl -X PUT http://localhost:8080/api/v1/orders/789e1234-e89b-12d3-a456-426614174004/cancel \
  -H "Authorization: Bearer <user-token>"
```

## Admin Operations

### List All Users (Admin Only)

```bash
curl "http://localhost:8080/api/v1/admin/users?page=1&per_page=10" \
  -H "Authorization: Bearer <admin-token>"
```

### Update Order Status (Admin Only)

```bash
curl -X PUT http://localhost:8080/api/v1/admin/orders/789e1234-e89b-12d3-a456-426614174004/status \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{
    "status": "confirmed",
    "notes": "Order confirmed and being processed"
  }'
```

### List All Orders (Admin Only)

```bash
curl "http://localhost:8080/api/v1/admin/orders?page=1&per_page=10&status=pending" \
  -H "Authorization: Bearer <admin-token>"
```

## Categories

### List Categories

```bash
curl http://localhost:8080/api/v1/products/categories
```

### Create Category (Admin Only)

```bash
curl -X POST http://localhost:8080/api/v1/admin/categories \
  -H "Content-Type: application/json" \
  -H "Authorization: Bearer <admin-token>" \
  -d '{
    "name": "New Category",
    "description": "Category description",
    "parent_id": null
  }'
```

## Health Checks

### Health Check

```bash
curl http://localhost:8080/health
```

**Response:**
```json
{
  "status": "healthy",
  "timestamp": "2023-12-01T10:00:00Z",
  "services": {
    "database": "healthy"
  }
}
```

### Readiness Check

```bash
curl http://localhost:8080/ready
```

## Error Responses

All error responses follow this format:

```json
{
  "error": "Error Type",
  "message": "Detailed error message"
}
```

Common HTTP status codes:
- `200` - Success
- `201` - Created
- `204` - No Content
- `400` - Bad Request
- `401` - Unauthorized
- `403` - Forbidden
- `404` - Not Found
- `409` - Conflict
- `422` - Unprocessable Entity
- `429` - Too Many Requests
- `500` - Internal Server Error

## Rate Limiting

The API implements rate limiting:
- General endpoints: 100 requests per minute
- Login endpoint: 5 requests per minute

When rate limit is exceeded, you'll receive a `429 Too Many Requests` response.

## Pagination

List endpoints support pagination with these query parameters:
- `page` - Page number (default: 1)
- `per_page` - Items per page (default: 10, max: 100)

Pagination response includes:
- `total` - Total number of items
- `page` - Current page
- `per_page` - Items per page
- `total_pages` - Total number of pages