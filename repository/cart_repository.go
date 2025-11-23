package repository

import (
	"database/sql"

	"github.com/LanangDepok/e-commerce/model/entity"

	"github.com/google/uuid"
)

type CartRepository interface {
	Create(tx *sql.Tx, cart *entity.Cart) error
	FindByUserID(userID uuid.UUID) ([]entity.CartItem, error)
	FindByID(id uuid.UUID) (*entity.Cart, error)
	FindByUserAndProduct(userID, productID uuid.UUID) (*entity.Cart, error)
	Update(tx *sql.Tx, cart *entity.Cart) error
	Delete(tx *sql.Tx, id uuid.UUID) error
	DeleteByUserID(tx *sql.Tx, userID uuid.UUID) error
}

type cartRepository struct {
	db *sql.DB
}

func NewCartRepository(db *sql.DB) CartRepository {
	return &cartRepository{db}
}

func (r *cartRepository) Create(tx *sql.Tx, cart *entity.Cart) error {
	query := `INSERT INTO carts (id, user_id, product_id, quantity, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`

	if tx != nil {
		_, err := tx.Exec(query, cart.ID, cart.UserID, cart.ProductID, cart.Quantity, cart.CreatedAt, cart.UpdatedAt)
		return err
	}

	_, err := r.db.Exec(query, cart.ID, cart.UserID, cart.ProductID, cart.Quantity, cart.CreatedAt, cart.UpdatedAt)
	return err
}

func (r *cartRepository) FindByUserID(userID uuid.UUID) ([]entity.CartItem, error) {
	query := `SELECT c.id, c.user_id, c.product_id, c.quantity, c.created_at, c.updated_at,
			  p.id, p.category_id, p.name, p.description, p.price, p.stock, p.image_url, p.created_at, p.updated_at
			  FROM carts c
			  JOIN products p ON c.product_id = p.id
			  WHERE c.user_id = $1`

	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.CartItem
	for rows.Next() {
		var item entity.CartItem
		if err := rows.Scan(&item.ID, &item.UserID, &item.ProductID, &item.Quantity, &item.CreatedAt, &item.UpdatedAt,
			&item.Product.ID, &item.Product.CategoryID, &item.Product.Name, &item.Product.Description,
			&item.Product.Price, &item.Product.Stock, &item.Product.ImageURL, &item.Product.CreatedAt, &item.Product.UpdatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *cartRepository) FindByID(id uuid.UUID) (*entity.Cart, error) {
	cart := &entity.Cart{}
	query := `SELECT id, user_id, product_id, quantity, created_at, updated_at FROM carts WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&cart.ID, &cart.UserID, &cart.ProductID, &cart.Quantity, &cart.CreatedAt, &cart.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (r *cartRepository) FindByUserAndProduct(userID, productID uuid.UUID) (*entity.Cart, error) {
	cart := &entity.Cart{}
	query := `SELECT id, user_id, product_id, quantity, created_at, updated_at FROM carts WHERE user_id = $1 AND product_id = $2`
	err := r.db.QueryRow(query, userID, productID).Scan(&cart.ID, &cart.UserID, &cart.ProductID, &cart.Quantity, &cart.CreatedAt, &cart.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return cart, nil
}

func (r *cartRepository) Update(tx *sql.Tx, cart *entity.Cart) error {
	query := `UPDATE carts SET quantity = $1, updated_at = $2 WHERE id = $3`

	if tx != nil {
		_, err := tx.Exec(query, cart.Quantity, cart.UpdatedAt, cart.ID)
		return err
	}

	_, err := r.db.Exec(query, cart.Quantity, cart.UpdatedAt, cart.ID)
	return err
}

func (r *cartRepository) Delete(tx *sql.Tx, id uuid.UUID) error {
	query := `DELETE FROM carts WHERE id = $1`

	if tx != nil {
		_, err := tx.Exec(query, id)
		return err
	}

	_, err := r.db.Exec(query, id)
	return err
}

func (r *cartRepository) DeleteByUserID(tx *sql.Tx, userID uuid.UUID) error {
	query := `DELETE FROM carts WHERE user_id = $1`

	if tx != nil {
		_, err := tx.Exec(query, userID)
		return err
	}

	_, err := r.db.Exec(query, userID)
	return err
}
