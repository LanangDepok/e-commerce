package router

import (
	"database/sql"
	"net/http"

	"github.com/LanangDepok/e-commerce/controller"
	"github.com/LanangDepok/e-commerce/repository"
	"github.com/LanangDepok/e-commerce/service"

	"github.com/gorilla/mux"
)

func SetupRouter(db *sql.DB) *mux.Router {
	r := mux.NewRouter()

	// Repositories
	userRepo := repository.NewUserRepository(db)
	categoryRepo := repository.NewCategoryRepository(db)
	productRepo := repository.NewProductRepository(db)
	cartRepo := repository.NewCartRepository(db)
	orderRepo := repository.NewOrderRepository(db)

	// Services
	authService := service.NewAuthService(userRepo)
	categoryService := service.NewCategoryService(categoryRepo)
	productService := service.NewProductService(db, productRepo)
	cartService := service.NewCartService(db, cartRepo, productRepo)
	orderService := service.NewOrderService(db, orderRepo, cartRepo, productRepo)

	// Controllers
	authController := controller.NewAuthController(authService)
	categoryController := controller.NewCategoryController(categoryService)
	productController := controller.NewProductController(productService)
	cartController := controller.NewCartController(cartService)
	orderController := controller.NewOrderController(orderService)

	// Static files
	r.PathPrefix("/uploads/").Handler(http.StripPrefix("/uploads/", http.FileServer(http.Dir("./uploads"))))

	// Public routes
	r.HandleFunc("/api/auth/register", authController.Register).Methods("POST")
	r.HandleFunc("/api/auth/login", authController.Login).Methods("POST")

	// Category routes (public read, admin write)
	r.HandleFunc("/api/categories", categoryController.GetAll).Methods("GET")
	r.HandleFunc("/api/categories/{id}", categoryController.GetByID).Methods("GET")

	// Product routes (public read, admin write)
	r.HandleFunc("/api/products", productController.GetAll).Methods("GET")
	r.HandleFunc("/api/products/{id}", productController.GetByID).Methods("GET")
	r.HandleFunc("/api/products/category/{categoryId}", productController.GetByCategoryID).Methods("GET")

	// Protected routes - Admin only
	admin := r.PathPrefix("/api/admin").Subrouter()
	admin.Use(AuthMiddleware)
	admin.Use(AdminMiddleware)

	// Admin - Categories
	admin.HandleFunc("/categories", categoryController.Create).Methods("POST")
	admin.HandleFunc("/categories/{id}", categoryController.Update).Methods("PUT")
	admin.HandleFunc("/categories/{id}", categoryController.Delete).Methods("DELETE")

	// Admin - Products
	admin.HandleFunc("/products", productController.Create).Methods("POST")
	admin.HandleFunc("/products/{id}", productController.Update).Methods("PUT")
	admin.HandleFunc("/products/{id}", productController.Delete).Methods("DELETE")

	// Protected routes - Customer
	customer := r.PathPrefix("/api").Subrouter()
	customer.Use(AuthMiddleware)

	// Cart routes
	customer.HandleFunc("/cart", cartController.GetCart).Methods("GET")
	customer.HandleFunc("/cart", cartController.AddToCart).Methods("POST")
	customer.HandleFunc("/cart/{id}", cartController.UpdateCart).Methods("PUT")
	customer.HandleFunc("/cart/{id}", cartController.DeleteCart).Methods("DELETE")

	// Order routes
	customer.HandleFunc("/checkout", orderController.Checkout).Methods("POST")
	customer.HandleFunc("/orders", orderController.GetOrderHistory).Methods("GET")
	customer.HandleFunc("/orders/{id}", orderController.GetOrderDetail).Methods("GET")

	return r
}
