package service

import (
	"database/sql"
	"time"

	"github.com/LanangDepok/e-commerce/helper"
	"github.com/LanangDepok/e-commerce/model/dto"
	"github.com/LanangDepok/e-commerce/model/entity"
	"github.com/LanangDepok/e-commerce/repository"

	"github.com/google/uuid"
)

type ProductService interface {
	Create(req dto.CreateProductRequest, imageURL string) (*entity.Product, error)
	GetAll(params helper.PaginationParams) ([]entity.Product, helper.PaginationMeta, error)
	GetByID(id uuid.UUID) (*entity.Product, error)
	GetByCategoryID(categoryID uuid.UUID, params helper.PaginationParams) ([]entity.Product, helper.PaginationMeta, error)
	Update(id uuid.UUID, req dto.UpdateProductRequest, imageURL string) (*entity.Product, error)
	Delete(id uuid.UUID) error
}

type productService struct {
	db          *sql.DB
	productRepo repository.ProductRepository
}

func NewProductService(db *sql.DB, productRepo repository.ProductRepository) ProductService {
	return &productService{db, productRepo}
}

func (s *productService) Create(req dto.CreateProductRequest, imageURL string) (*entity.Product, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	product := &entity.Product{
		ID:          uuid.New(),
		CategoryID:  req.CategoryID,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
		ImageURL:    imageURL,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}

	if err := s.productRepo.Create(tx, product); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) GetAll(params helper.PaginationParams) ([]entity.Product, helper.PaginationMeta, error) {
	products, err := s.productRepo.FindAll(params.PageSize, params.Offset)
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	totalItems, err := s.productRepo.CountAll()
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	meta := helper.CalculatePaginationMeta(params.Page, params.PageSize, totalItems)

	return products, meta, nil
}

func (s *productService) GetByID(id uuid.UUID) (*entity.Product, error) {
	return s.productRepo.FindByID(id)
}

func (s *productService) GetByCategoryID(categoryID uuid.UUID, params helper.PaginationParams) ([]entity.Product, helper.PaginationMeta, error) {
	products, err := s.productRepo.FindByCategoryID(categoryID, params.PageSize, params.Offset)
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	totalItems, err := s.productRepo.CountByCategoryID(categoryID)
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	meta := helper.CalculatePaginationMeta(params.Page, params.PageSize, totalItems)

	return products, meta, nil
}

func (s *productService) Update(id uuid.UUID, req dto.UpdateProductRequest, imageURL string) (*entity.Product, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()

	product, err := s.productRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	product.CategoryID = req.CategoryID
	product.Name = req.Name
	product.Description = req.Description
	product.Price = req.Price
	product.Stock = req.Stock
	if imageURL != "" {
		product.ImageURL = imageURL
	}
	product.UpdatedAt = time.Now()

	if err := s.productRepo.Update(tx, product); err != nil {
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	return product, nil
}

func (s *productService) Delete(id uuid.UUID) error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}
	defer tx.Rollback()

	if err := s.productRepo.Delete(tx, id); err != nil {
		return err
	}

	return tx.Commit()
}
