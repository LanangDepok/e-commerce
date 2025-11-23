package repository

import (
	"database/sql"

	"github.com/LanangDepok/e-commerce/model/entity"

	"github.com/google/uuid"
)

type CategoryRepository interface {
	Create(category *entity.Category) error
	FindAll(limit, offset int) ([]entity.Category, error)
	CountAll() (int, error)
	FindByID(id uuid.UUID) (*entity.Category, error)
	Update(category *entity.Category) error
	Delete(id uuid.UUID) error
}

type categoryRepository struct {
	db *sql.DB
}

func NewCategoryRepository(db *sql.DB) CategoryRepository {
	return &categoryRepository{db}
}

func (r *categoryRepository) Create(category *entity.Category) error {
	query := `INSERT INTO categories (id, name, created_at, updated_at) VALUES ($1, $2, $3, $4)`
	_, err := r.db.Exec(query, category.ID, category.Name, category.CreatedAt, category.UpdatedAt)
	return err
}

func (r *categoryRepository) FindAll(limit, offset int) ([]entity.Category, error) {
	query := `SELECT id, name, created_at, updated_at FROM categories ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var categories []entity.Category
	for rows.Next() {
		var category entity.Category
		if err := rows.Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt); err != nil {
			return nil, err
		}
		categories = append(categories, category)
	}
	return categories, nil
}

func (r *categoryRepository) CountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM categories`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func (r *categoryRepository) FindByID(id uuid.UUID) (*entity.Category, error) {
	category := &entity.Category{}
	query := `SELECT id, name, created_at, updated_at FROM categories WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&category.ID, &category.Name, &category.CreatedAt, &category.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return category, nil
}

func (r *categoryRepository) Update(category *entity.Category) error {
	query := `UPDATE categories SET name = $1, updated_at = $2 WHERE id = $3`
	_, err := r.db.Exec(query, category.Name, category.UpdatedAt, category.ID)
	return err
}

func (r *categoryRepository) Delete(id uuid.UUID) error {
	query := `DELETE FROM categories WHERE id = $1`
	_, err := r.db.Exec(query, id)
	return err
}
