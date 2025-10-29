package main

import (
	"log"

	"ecommerce-backend/internal/config"
	"ecommerce-backend/internal/database"
	"ecommerce-backend/internal/models"
	"ecommerce-backend/internal/services"

	"github.com/google/uuid"
)

func main() {
	// Load configuration
	cfg, err := config.Load()
	if err != nil {
		log.Fatal("Failed to load configuration:", err)
	}

	// Connect to database
	db, err := database.NewConnection(&cfg.Database)
	if err != nil {
		log.Fatal("Failed to connect to database:", err)
	}
	defer db.Close()

	// Initialize services
	userService := services.NewUserService(db)
	productService := services.NewProductService(db)

	log.Println("Starting to seed database...")

	// Seed categories
	categories := []models.CreateCategoryRequest{
		{
			Name:        "Electronics",
			Description: "Electronic devices and gadgets",
		},
		{
			Name:        "Clothing",
			Description: "Apparel and fashion items",
		},
		{
			Name:        "Books",
			Description: "Books and educational materials",
		},
		{
			Name:        "Home & Garden",
			Description: "Home improvement and garden supplies",
		},
		{
			Name:        "Sports & Outdoors",
			Description: "Sports equipment and outdoor gear",
		},
	}

	var categoryIDs []uuid.UUID
	for _, categoryReq := range categories {
		category, err := productService.CreateCategory(&categoryReq)
		if err != nil {
			log.Printf("Failed to create category %s: %v", categoryReq.Name, err)
			continue
		}
		categoryIDs = append(categoryIDs, category.ID)
		log.Printf("Created category: %s", category.Name)
	}

	// Seed products
	products := []models.CreateProductRequest{
		{
			Name:        "iPhone 15 Pro",
			Description: "Latest Apple iPhone with advanced features",
			Price:       999.99,
			SKU:         "IPHONE15PRO",
			CategoryID:  categoryIDs[0], // Electronics
			Stock:       50,
			Images:      []string{"https://example.com/iphone15pro.jpg"},
		},
		{
			Name:        "Samsung Galaxy S24",
			Description: "Flagship Samsung smartphone",
			Price:       899.99,
			SKU:         "GALAXYS24",
			CategoryID:  categoryIDs[0], // Electronics
			Stock:       30,
			Images:      []string{"https://example.com/galaxys24.jpg"},
		},
		{
			Name:        "MacBook Pro 16\"",
			Description: "Professional laptop for developers and creators",
			Price:       2499.99,
			SKU:         "MACBOOKPRO16",
			CategoryID:  categoryIDs[0], // Electronics
			Stock:       15,
			Images:      []string{"https://example.com/macbookpro16.jpg"},
		},
		{
			Name:        "Nike Air Max 270",
			Description: "Comfortable running shoes",
			Price:       129.99,
			SKU:         "NIKEAIRMAX270",
			CategoryID:  categoryIDs[1], // Clothing
			Stock:       100,
			Images:      []string{"https://example.com/nikeairmax270.jpg"},
		},
		{
			Name:        "Levi's 501 Jeans",
			Description: "Classic straight-fit jeans",
			Price:       79.99,
			SKU:         "LEVIS501",
			CategoryID:  categoryIDs[1], // Clothing
			Stock:       75,
			Images:      []string{"https://example.com/levis501.jpg"},
		},
		{
			Name:        "The Go Programming Language",
			Description: "Comprehensive guide to Go programming",
			Price:       49.99,
			SKU:         "GOPROGRAMMING",
			CategoryID:  categoryIDs[2], // Books
			Stock:       200,
			Images:      []string{"https://example.com/goprogramming.jpg"},
		},
		{
			Name:        "Clean Code",
			Description: "A handbook of agile software craftsmanship",
			Price:       39.99,
			SKU:         "CLEANCODE",
			CategoryID:  categoryIDs[2], // Books
			Stock:       150,
			Images:      []string{"https://example.com/cleancode.jpg"},
		},
		{
			Name:        "Dyson V15 Vacuum",
			Description: "Powerful cordless vacuum cleaner",
			Price:       649.99,
			SKU:         "DYSONV15",
			CategoryID:  categoryIDs[3], // Home & Garden
			Stock:       25,
			Images:      []string{"https://example.com/dysonv15.jpg"},
		},
		{
			Name:        "KitchenAid Stand Mixer",
			Description: "Professional-grade stand mixer",
			Price:       379.99,
			SKU:         "KITCHENAIDMIXER",
			CategoryID:  categoryIDs[3], // Home & Garden
			Stock:       40,
			Images:      []string{"https://example.com/kitchenaidmixer.jpg"},
		},
		{
			Name:        "Yeti Cooler 45",
			Description: "High-performance outdoor cooler",
			Price:       299.99,
			SKU:         "YETICOOLER45",
			CategoryID:  categoryIDs[4], // Sports & Outdoors
			Stock:       35,
			Images:      []string{"https://example.com/yeticooler45.jpg"},
		},
	}

	for _, productReq := range products {
		product, err := productService.CreateProduct(&productReq)
		if err != nil {
			log.Printf("Failed to create product %s: %v", productReq.Name, err)
			continue
		}
		log.Printf("Created product: %s", product.Name)
	}

	// Seed admin user
	adminUser := models.CreateUserRequest{
		Email:     "admin@ecommerce.com",
		Password:  "admin123",
		FirstName: "Admin",
		LastName:  "User",
		Phone:     "+1234567890",
	}

	user, err := userService.CreateUser(&adminUser)
	if err != nil {
		log.Printf("Failed to create admin user: %v", err)
	} else {
		log.Printf("Created admin user: %s", user.Email)
		
		// Update user role to admin (this would require a service method)
		// For now, you would need to manually update the database
		log.Println("Note: Please manually update the admin user role in the database:")
		log.Printf("UPDATE users SET role = 'admin' WHERE email = '%s';", adminUser.Email)
	}

	// Seed test customers
	testUsers := []models.CreateUserRequest{
		{
			Email:     "john.doe@example.com",
			Password:  "password123",
			FirstName: "John",
			LastName:  "Doe",
			Phone:     "+1234567891",
		},
		{
			Email:     "jane.smith@example.com",
			Password:  "password123",
			FirstName: "Jane",
			LastName:  "Smith",
			Phone:     "+1234567892",
		},
		{
			Email:     "bob.johnson@example.com",
			Password:  "password123",
			FirstName: "Bob",
			LastName:  "Johnson",
			Phone:     "+1234567893",
		},
	}

	for _, userReq := range testUsers {
		user, err := userService.CreateUser(&userReq)
		if err != nil {
			log.Printf("Failed to create test user %s: %v", userReq.Email, err)
			continue
		}
		log.Printf("Created test user: %s", user.Email)
	}

	log.Println("Database seeding completed!")
	log.Println("\nTest credentials:")
	log.Println("Admin: admin@ecommerce.com / admin123")
	log.Println("Customer: john.doe@example.com / password123")
	log.Println("Customer: jane.smith@example.com / password123")
	log.Println("Customer: bob.johnson@example.com / password123")
}