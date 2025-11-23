package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/LanangDepok/e-commerce/model/entity"
	"github.com/LanangDepok/e-commerce/repository"

	"github.com/google/uuid"
)

type OrderService interface {
	Checkout(userID uuid.UUID) (*entity.Order, error)
	GetOrderHistory(userID uuid.UUID) ([]entity.Order, error)
	GetOrderDetail(userID, orderID uuid.UUID) (*entity.Order, []entity.OrderItem, error)
}

type orderService struct {
	db          *sql.DB
	orderRepo   repository.OrderRepository
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewOrderService(db *sql.DB, orderRepo repository.OrderRepository, cartRepo repository.CartRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{db, orderRepo, cartRepo, productRepo}
}

func (s *orderService) Checkout(userID uuid.UUID) (*entity.Order, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Get cart items
	cartItems, err := s.cartRepo.FindByUserID(userID)
	if err != nil {
		return nil, err
	}

	if len(cartItems) == 0 {
		return nil, errors.New("cart is empty")
	}

	// Calculate total and validate stock
	var totalAmount float64
	for _, item := range cartItems {
		product, err := s.productRepo.FindByID(item.ProductID)
		if err != nil {
			return nil, errors.New("product not found")
		}

		if product.Stock < item.Quantity {
			return nil, errors.New("insufficient stock for product: " + product.Name)
		}

		totalAmount += product.Price * float64(item.Quantity)
	}

	// Create order
	order := &entity.Order{
		ID:          uuid.New(),
		UserID:      userID,
		TotalAmount: totalAmount,
		Status:      "paid", // Langsung paid sesuai permintaan
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.orderRepo.Create(tx, order); err != nil {
		return nil, err
	}

	// Create order items and update stock
	for _, item := range cartItems {
		product, _ := s.productRepo.FindByID(item.ProductID)

		orderItem := &entity.OrderItem{
			ID:        uuid.New(),
			OrderID:   order.ID,
			ProductID: item.ProductID,
			Quantity:  item.Quantity,
			Price:     product.Price,
			CreatedAt: time.Now(),
		}

		if err := s.orderRepo.CreateOrderItem(tx, orderItem); err != nil {
			return nil, err
		}

		// Update product stock
		newStock := product.Stock - item.Quantity
		if err := s.productRepo.UpdateStock(tx, product.ID, newStock); err != nil {
			return nil, err
		}
	}

	// Clear cart
	if err := s.cartRepo.DeleteByUserID(tx, userID); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return order, nil
}

func (s *orderService) GetOrderHistory(userID uuid.UUID) ([]entity.Order, error) {
	return s.orderRepo.FindByUserID(userID)
}

func (s *orderService) GetOrderDetail(userID, orderID uuid.UUID) (*entity.Order, []entity.OrderItem, error) {
	order, err := s.orderRepo.FindByID(orderID)
	if err != nil {
		return nil, nil, err
	}

	if order.UserID != userID {
		return nil, nil, errors.New("unauthorized")
	}

	items, err := s.orderRepo.FindOrderItems(orderID)
	if err != nil {
		return nil, nil, err
	}

	return order, items, nil
}
