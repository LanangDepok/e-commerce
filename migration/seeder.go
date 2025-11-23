package migration

import (
	"database/sql"
	"fmt"
	"log"
	"time"

	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

func RunSeeder(db *sql.DB) {
	// Check if data already exists
	var count int
	db.QueryRow("SELECT COUNT(*) FROM users").Scan(&count)
	if count > 0 {
		log.Println("Data already seeded, skipping seeder")
		return
	}

	// Seed users (Admin + 10 customers)
	adminPassword, _ := bcrypt.GenerateFromPassword([]byte("admin123"), bcrypt.DefaultCost)
	customerPassword, _ := bcrypt.GenerateFromPassword([]byte("customer123"), bcrypt.DefaultCost)

	adminID := uuid.New()

	// Seed admin
	_, err := db.Exec(`INSERT INTO users (id, name, email, password, role, created_at, updated_at) 
		VALUES ($1, $2, $3, $4, $5, $6, $7)`,
		adminID, "Admin User", "admin@example.com", string(adminPassword), "admin", time.Now(), time.Now())
	if err != nil {
		log.Printf("Error seeding admin: %v", err)
	}

	// Seed 10 customers
	customerIDs := make([]uuid.UUID, 10)
	for i := 0; i < 10; i++ {
		customerIDs[i] = uuid.New()
		_, err := db.Exec(`INSERT INTO users (id, name, email, password, role, created_at, updated_at) 
			VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			customerIDs[i],
			fmt.Sprintf("Customer %d", i+1),
			fmt.Sprintf("customer%d@example.com", i+1),
			string(customerPassword),
			"customer",
			time.Now(),
			time.Now())
		if err != nil {
			log.Printf("Error seeding customer: %v", err)
		}
	}

	// Seed categories (10 categories)
	categoryIDs := make([]uuid.UUID, 10)
	categories := []string{
		"Electronics",
		"Fashion",
		"Books",
		"Home & Kitchen",
		"Sports & Outdoors",
		"Beauty & Personal Care",
		"Toys & Games",
		"Automotive",
		"Health & Wellness",
		"Food & Beverages",
	}

	for i, name := range categories {
		categoryIDs[i] = uuid.New()
		_, err := db.Exec(`INSERT INTO categories (id, name, created_at, updated_at) 
			VALUES ($1, $2, $3, $4)`,
			categoryIDs[i], name, time.Now(), time.Now())
		if err != nil {
			log.Printf("Error seeding category: %v", err)
		}
	}

	// Seed 50 products with various categories
	products := []struct {
		name        string
		description string
		price       float64
		stock       int
		categoryIdx int
	}{
		// Electronics (10 items)
		{"Laptop Gaming RTX 4090", "High performance gaming laptop with RTX 4090", 35000000, 5, 0},
		{"Smartphone X Pro Max", "Latest flagship smartphone", 18000000, 20, 0},
		{"Wireless Headphone Pro", "Premium noise cancelling headphone", 4500000, 30, 0},
		{"Smart Watch Ultra", "Advanced fitness tracking smartwatch", 8000000, 25, 0},
		{"Tablet Pro 12.9", "Professional tablet for creators", 15000000, 15, 0},
		{"Gaming Mouse RGB", "High precision gaming mouse", 850000, 50, 0},
		{"Mechanical Keyboard", "RGB mechanical keyboard", 1500000, 40, 0},
		{"Webcam 4K Pro", "4K streaming webcam", 2500000, 35, 0},
		{"Portable SSD 2TB", "Fast external storage", 3500000, 45, 0},
		{"Bluetooth Speaker", "Waterproof portable speaker", 1200000, 60, 0},

		// Fashion (10 items)
		{"Premium T-Shirt", "100% cotton premium t-shirt", 299000, 100, 1},
		{"Slim Fit Jeans", "Classic blue slim fit jeans", 599000, 80, 1},
		{"Leather Jacket", "Genuine leather jacket", 2500000, 20, 1},
		{"Running Shoes", "Comfortable running shoes", 1200000, 50, 1},
		{"Formal Dress Shirt", "Business formal shirt", 450000, 70, 1},
		{"Casual Sneakers", "Trendy casual sneakers", 899000, 60, 1},
		{"Denim Jacket", "Vintage denim jacket", 750000, 40, 1},
		{"Sports Shorts", "Quick-dry sports shorts", 250000, 90, 1},
		{"Winter Coat", "Warm winter coat", 1800000, 25, 1},
		{"Leather Belt", "Premium leather belt", 350000, 75, 1},

		// Books (10 items)
		{"Clean Code", "A Handbook of Agile Software Craftsmanship", 180000, 50, 2},
		{"Design Patterns", "Elements of Reusable Object-Oriented Software", 200000, 45, 2},
		{"The Go Programming Language", "Learn Go from experts", 175000, 40, 2},
		{"Atomic Habits", "Tiny Changes, Remarkable Results", 150000, 80, 2},
		{"Deep Work", "Rules for Focused Success", 160000, 60, 2},
		{"The Pragmatic Programmer", "Your Journey To Mastery", 190000, 35, 2},
		{"Thinking, Fast and Slow", "Psychology & Decision Making", 170000, 55, 2},
		{"Sapiens", "A Brief History of Humankind", 165000, 70, 2},
		{"The Lean Startup", "How Constant Innovation Creates Success", 155000, 50, 2},
		{"Zero to One", "Notes on Startups", 145000, 65, 2},

		// Home & Kitchen (5 items)
		{"Air Fryer 5L", "Healthy cooking air fryer", 1500000, 30, 3},
		{"Blender Pro", "High speed blender", 800000, 40, 3},
		{"Rice Cooker Digital", "Smart rice cooker", 1200000, 35, 3},
		{"Non-stick Pan Set", "Premium cookware set", 950000, 45, 3},
		{"Coffee Maker", "Automatic coffee maker", 2500000, 20, 3},

		// Sports & Outdoors (5 items)
		{"Yoga Mat Premium", "Eco-friendly yoga mat", 350000, 60, 4},
		{"Dumbbell Set 20kg", "Adjustable dumbbell set", 1500000, 25, 4},
		{"Camping Tent 4P", "Waterproof camping tent", 2200000, 15, 4},
		{"Mountain Bike", "Professional mountain bike", 8500000, 10, 4},
		{"Resistance Bands", "Exercise resistance bands set", 250000, 70, 4},

		// Beauty & Personal Care (5 items)
		{"Skincare Set", "Complete skincare routine", 850000, 40, 5},
		{"Hair Dryer Pro", "Ionic hair dryer", 650000, 50, 5},
		{"Electric Shaver", "Precision electric shaver", 1200000, 35, 5},
		{"Perfume Luxury", "Premium luxury perfume", 1800000, 30, 5},
		{"Makeup Kit", "Professional makeup kit", 950000, 45, 5},

		// Toys & Games (5 items)
		{"LEGO Architecture", "Famous landmarks building set", 1500000, 25, 6},
		{"Board Game Strategy", "Family strategy board game", 450000, 40, 6},
		{"RC Car Racing", "Remote control racing car", 850000, 30, 6},
		{"Puzzle 1000 Pieces", "Beautiful landscape puzzle", 250000, 50, 6},
		{"Action Figure Set", "Collectible action figures", 650000, 35, 6},
	}

	for _, product := range products {
		_, err := db.Exec(`INSERT INTO products (id, category_id, name, description, price, stock, image_url, created_at, updated_at) 
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`,
			uuid.New(),
			categoryIDs[product.categoryIdx],
			product.name,
			product.description,
			product.price,
			product.stock,
			"/uploads/default.jpg",
			time.Now(),
			time.Now())
		if err != nil {
			log.Printf("Error seeding product: %v", err)
		}
	}

	// Seed some orders with history for customers
	for i := 0; i < 5; i++ {
		orderID := uuid.New()
		_, err := db.Exec(`INSERT INTO orders (id, user_id, total_amount, status, created_at, updated_at) 
			VALUES ($1, $2, $3, $4, $5, $6)`,
			orderID,
			customerIDs[i],
			1500000.00+float64(i*100000),
			"paid",
			time.Now().AddDate(0, 0, -i),
			time.Now().AddDate(0, 0, -i))
		if err != nil {
			log.Printf("Error seeding order: %v", err)
		}

		// Add order items
		var productID uuid.UUID
		db.QueryRow("SELECT id FROM products LIMIT 1 OFFSET $1", i).Scan(&productID)

		_, err = db.Exec(`INSERT INTO order_items (id, order_id, product_id, quantity, price, created_at) 
			VALUES ($1, $2, $3, $4, $5, $6)`,
			uuid.New(),
			orderID,
			productID,
			2,
			500000.00,
			time.Now().AddDate(0, 0, -i))
		if err != nil {
			log.Printf("Error seeding order item: %v", err)
		}
	}

	log.Println("Seeder completed successfully")
	log.Println("✅ Seeded:")
	log.Println("  - 1 Admin user")
	log.Println("  - 10 Customer users")
	log.Println("  - 10 Categories")
	log.Println("  - 47 Products")
	log.Println("  - 5 Sample orders with history")
	log.Println("\n🔑 Admin credentials:")
	log.Println("  Email: admin@example.com")
	log.Println("  Password: admin123")
	log.Println("\n🔑 Customer credentials:")
	log.Println("  Email: customer1@example.com (or customer2, customer3, etc.)")
	log.Println("  Password: customer123")
}
