package service

import (
	"database/sql"
	"errors"
	"time"

	"github.com/LanangDepok/e-commerce/model/dto"
	"github.com/LanangDepok/e-commerce/model/entity"
	"github.com/LanangDepok/e-commerce/repository"

	"github.com/google/uuid"
)

type CartService interface {
	AddToCart(userID uuid.UUID, req dto.AddToCartRequest) (*entity.Cart, error)
	GetCart(userID uuid.UUID) ([]entity.CartItem, error)
	UpdateCart(userID, cartID uuid.UUID, req dto.UpdateCartRequest) (*entity.Cart, error)
	DeleteCart(userID, cartID uuid.UUID) error
	ClearCart(userID uuid.UUID) error
}

type cartService struct {
	db          *sql.DB
	cartRepo    repository.CartRepository
	productRepo repository.ProductRepository
}

func NewCartService(db *sql.DB, cartRepo repository.CartRepository, productRepo repository.ProductRepository) CartService {
	return &cartService{db, cartRepo, productRepo}
}

func (s *cartService) AddToCart(userID uuid.UUID, req dto.AddToCartRequest) (*entity.Cart, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	// Check if product exists and has enough stock
	product, err := s.productRepo.FindByID(req.ProductID)
	if err != nil {
		return nil, errors.New("product not found")
	}

	if product.Stock < req.Quantity {
		return nil, errors.New("insufficient stock")
	}

	// Check if item already in cart
	existingCart, err := s.cartRepo.FindByUserAndProduct(userID, req.ProductID)
	if err == nil {
		// Update quantity
		existingCart.Quantity += req.Quantity
		existingCart.UpdatedAt = time.Now()

		if err := s.cartRepo.Update(tx, existingCart); err != nil {
			return nil, err
		}

		if err := tx.Commit(); err != nil {
			return nil, err
		}

		return existingCart, nil
	}

	// Create new cart item
	cart := &entity.Cart{
		ID:        uuid.New(),
		UserID:    userID,
		ProductID: req.ProductID,
		Quantity:  req.Quantity,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.cartRepo.Create(tx, cart); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return cart, nil
}

func (s *cartService) GetCart(userID uuid.UUID) ([]entity.CartItem, error) {
	return s.cartRepo.FindByUserID(userID)
}

func (s *cartService) UpdateCart(userID, cartID uuid.UUID, req dto.UpdateCartRequest) (*entity.Cart, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	cart, err := s.cartRepo.FindByID(cartID)
	if err != nil {
		return nil, err
	}

	if cart.UserID != userID {
		return nil, errors.New("unauthorized")
	}

	// Check product stock
	product, err := s.productRepo.FindByID(cart.ProductID)
	if err != nil {
		return nil, errors.New("product not found")
	}

	if product.Stock < req.Quantity {
		return nil, errors.New("insufficient stock")
	}

	cart.Quantity = req.Quantity
	cart.UpdatedAt = time.Now()

	if err := s.cartRepo.Update(tx, cart); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return cart, nil
}

func (s *cartService) DeleteCart(userID, cartID uuid.UUID) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	cart, err := s.cartRepo.FindByID(cartID)
	if err != nil {
		return err
	}

	if cart.UserID != userID {
		return errors.New("unauthorized")
	}

	if err := s.cartRepo.Delete(tx, cartID); err != nil {
		return err
	}

	return tx.Commit()
}

func (s *cartService) ClearCart(userID uuid.UUID) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.cartRepo.DeleteByUserID(tx, userID); err != nil {
		return err
	}

	return tx.Commit()
}
