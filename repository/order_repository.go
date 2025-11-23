package repository

import (
	"database/sql"

	"github.com/LanangDepok/e-commerce/model/entity"

	"github.com/google/uuid"
)

type OrderRepository interface {
	Create(tx *sql.Tx, order *entity.Order) error
	CreateOrderItem(tx *sql.Tx, item *entity.OrderItem) error
	FindByUserID(userID uuid.UUID) ([]entity.Order, error)
	FindByID(id uuid.UUID) (*entity.Order, error)
	FindOrderItems(orderID uuid.UUID) ([]entity.OrderItem, error)
	UpdateStatus(tx *sql.Tx, id uuid.UUID, status string) error
}

type orderRepository struct {
	db *sql.DB
}

func NewOrderRepository(db *sql.DB) OrderRepository {
	return &orderRepository{db}
}

func (r *orderRepository) Create(tx *sql.Tx, order *entity.Order) error {
	query := `INSERT INTO orders (id, user_id, total_amount, status, created_at, updated_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := tx.Exec(query, order.ID, order.UserID, order.TotalAmount, order.Status, order.CreatedAt, order.UpdatedAt)
	return err
}

func (r *orderRepository) CreateOrderItem(tx *sql.Tx, item *entity.OrderItem) error {
	query := `INSERT INTO order_items (id, order_id, product_id, quantity, price, created_at) 
			  VALUES ($1, $2, $3, $4, $5, $6)`
	_, err := tx.Exec(query, item.ID, item.OrderID, item.ProductID, item.Quantity, item.Price, item.CreatedAt)
	return err
}

func (r *orderRepository) FindByUserID(userID uuid.UUID) ([]entity.Order, error) {
	query := `SELECT id, user_id, total_amount, status, created_at, updated_at 
			  FROM orders WHERE user_id = $1 ORDER BY created_at DESC`
	rows, err := r.db.Query(query, userID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var orders []entity.Order
	for rows.Next() {
		var order entity.Order
		if err := rows.Scan(&order.ID, &order.UserID, &order.TotalAmount, &order.Status, &order.CreatedAt, &order.UpdatedAt); err != nil {
			return nil, err
		}
		orders = append(orders, order)
	}
	return orders, nil
}

func (r *orderRepository) FindByID(id uuid.UUID) (*entity.Order, error) {
	order := &entity.Order{}
	query := `SELECT id, user_id, total_amount, status, created_at, updated_at FROM orders WHERE id = $1`
	err := r.db.QueryRow(query, id).Scan(&order.ID, &order.UserID, &order.TotalAmount, &order.Status, &order.CreatedAt, &order.UpdatedAt)
	if err != nil {
		return nil, err
	}
	return order, nil
}

func (r *orderRepository) FindOrderItems(orderID uuid.UUID) ([]entity.OrderItem, error) {
	query := `SELECT id, order_id, product_id, quantity, price, created_at 
			  FROM order_items WHERE order_id = $1`
	rows, err := r.db.Query(query, orderID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var items []entity.OrderItem
	for rows.Next() {
		var item entity.OrderItem
		if err := rows.Scan(&item.ID, &item.OrderID, &item.ProductID, &item.Quantity, &item.Price, &item.CreatedAt); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	return items, nil
}

func (r *orderRepository) UpdateStatus(tx *sql.Tx, id uuid.UUID, status string) error {
	query := `UPDATE orders SET status = $1 WHERE id = $2`
	_, err := tx.Exec(query, status, id)
	return err
}
