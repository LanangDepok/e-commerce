package repository

import (
	"database/sql"

	"github.com/LanangDepok/e-commerce/model/entity"

	"github.com/google/uuid"
)

type ProductRepository interface {
	Create(tx *sql.Tx, product *entity.Product) error
	FindAll(limit, offset int) ([]entity.Product, error)
	CountAll() (int, error)
	FindByID(id uuid.UUID) (*entity.Product, error)
	FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]entity.Product, error)
	CountByCategoryID(categoryID uuid.UUID) (int, error)
	Update(tx *sql.Tx, product *entity.Product) error
	Delete(tx *sql.Tx, id uuid.UUID) error
	UpdateStock(tx *sql.Tx, id uuid.UUID, stock int) error
}

type productRepository struct {
	db *sql.DB
}

func NewProductRepository(db *sql.DB) ProductRepository {
	return &productRepository{db}
}

func (r *productRepository) Create(tx *sql.Tx, product *entity.Product) error {
	query := `INSERT INTO products (id, category_id, name, description, price, stock, image_url, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)`

	if tx != nil {
		_, err := tx.Exec(query, product.ID, product.CategoryID, product.Name, product.Description, product.Price, product.Stock, product.ImageURL, product.CreatedAt, product.UpdatedAt)
		return err
	}

	_, err := r.db.Exec(query, product.ID, product.CategoryID, product.Name, product.Description, product.Price, product.Stock, product.ImageURL, product.CreatedAt, product.UpdatedAt)
	return err
}

func (r *productRepository) FindAll(limit, offset int) ([]entity.Product, error) {
	query := `SELECT id, category_id, name, description, price, stock, image_url, created_at, updated_at 
			  FROM products ORDER BY created_at DESC LIMIT $1 OFFSET $2`
	rows, err := r.db.Query(query, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var product entity.Product
		if err := rows.Scan(&product.ID, &product.CategoryID, &product.Name, &product.Description,
			&product.Price, &product.Stock, &product.ImageURL, &product.CreatedAt, &product.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *productRepository) CountAll() (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM products`
	err := r.db.QueryRow(query).Scan(&count)
	return count, err
}

func (r *productRepository) FindByID(id uuid.UUID) (*entity.Product, error) {
	product := &entity.Product{}
	query := `SELECT id, category_id, name, description, price, stock, image_url, created_at, updated_at 
			  FROM products WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&product.ID, &product.CategoryID, &product.Name, &product.Description,
		&product.Price, &product.Stock, &product.ImageURL, &product.CreatedAt, &product.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return product, nil
}

func (r *productRepository) FindByCategoryID(categoryID uuid.UUID, limit, offset int) ([]entity.Product, error) {
	query := `SELECT id, category_id, name, description, price, stock, image_url, created_at, updated_at 
			  FROM products WHERE category_id = $1 ORDER BY created_at DESC LIMIT $2 OFFSET $3`
	rows, err := r.db.Query(query, categoryID, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var products []entity.Product
	for rows.Next() {
		var product entity.Product
		if err := rows.Scan(&product.ID, &product.CategoryID, &product.Name, &product.Description,
			&product.Price, &product.Stock, &product.ImageURL, &product.CreatedAt, &product.UpdatedAt); err != nil {
			return nil, err
		}
		products = append(products, product)
	}
	return products, nil
}

func (r *productRepository) CountByCategoryID(categoryID uuid.UUID) (int, error) {
	var count int
	query := `SELECT COUNT(*) FROM products WHERE category_id = $1`
	err := r.db.QueryRow(query, categoryID).Scan(&count)
	return count, err
}

func (r *productRepository) Update(tx *sql.Tx, product *entity.Product) error {
	query := `UPDATE products SET category_id = $1, name = $2, description = $3, price = $4, stock = $5, 
			  image_url = $6, updated_at = $7 WHERE id = $8`

	if tx != nil {
		_, err := tx.Exec(query, product.CategoryID, product.Name, product.Description, product.Price,
			product.Stock, product.ImageURL, product.UpdatedAt, product.ID)
		return err
	}

	_, err := r.db.Exec(query, product.CategoryID, product.Name, product.Description, product.Price,
		product.Stock, product.ImageURL, product.UpdatedAt, product.ID)
	return err
}

func (r *productRepository) Delete(tx *sql.Tx, id uuid.UUID) error {
	query := `DELETE FROM products WHERE id = $1`

	if tx != nil {
		_, err := tx.Exec(query, id)
		return err
	}

	_, err := r.db.Exec(query, id)
	return err
}

func (r *productRepository) UpdateStock(tx *sql.Tx, id uuid.UUID, stock int) error {
	query := `UPDATE products SET stock = $1 WHERE id = $2`

	if tx != nil {
		_, err := tx.Exec(query, stock, id)
		return err
	}

	_, err := r.db.Exec(query, stock, id)
	return err
}
