package service

import (
	"time"

	"github.com/LanangDepok/e-commerce/helper"
	"github.com/LanangDepok/e-commerce/model/dto"
	"github.com/LanangDepok/e-commerce/model/entity"
	"github.com/LanangDepok/e-commerce/repository"

	"github.com/google/uuid"
)

type CategoryService interface {
	Create(req dto.CreateCategoryRequest) (*entity.Category, error)
	GetAll(params helper.PaginationParams) ([]entity.Category, helper.PaginationMeta, error)
	GetByID(id uuid.UUID) (*entity.Category, error)
	Update(id uuid.UUID, req dto.CreateCategoryRequest) (*entity.Category, error)
	Delete(id uuid.UUID) error
}

type categoryService struct {
	categoryRepo repository.CategoryRepository
}

func NewCategoryService(categoryRepo repository.CategoryRepository) CategoryService {
	return &categoryService{categoryRepo}
}

func (s *categoryService) Create(req dto.CreateCategoryRequest) (*entity.Category, error) {
	category := &entity.Category{
		ID:        uuid.New(),
		Name:      req.Name,
		CreatedAt: time.Now(),
		UpdatedAt: time.Now(),
	}

	if err := s.categoryRepo.Create(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) GetAll(params helper.PaginationParams) ([]entity.Category, helper.PaginationMeta, error) {
	categories, err := s.categoryRepo.FindAll(params.PageSize, params.Offset)
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	totalItems, err := s.categoryRepo.CountAll()
	if err != nil {
		return nil, helper.PaginationMeta{}, err
	}

	meta := helper.CalculatePaginationMeta(params.Page, params.PageSize, totalItems)

	return categories, meta, nil
}

func (s *categoryService) GetByID(id uuid.UUID) (*entity.Category, error) {
	return s.categoryRepo.FindByID(id)
}

func (s *categoryService) Update(id uuid.UUID, req dto.CreateCategoryRequest) (*entity.Category, error) {
	category, err := s.categoryRepo.FindByID(id)
	if err != nil {
		return nil, err
	}

	category.Name = req.Name
	category.UpdatedAt = time.Now()

	if err := s.categoryRepo.Update(category); err != nil {
		return nil, err
	}

	return category, nil
}

func (s *categoryService) Delete(id uuid.UUID) error {
	return s.categoryRepo.Delete(id)
}
