package repository

import (
	"context"
	"database/sql"
	"fmt"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

type StoreRepoPG struct {
	db *sql.DB
}

func NewStoreRepoPG(db *sql.DB) *StoreRepoPG {
	return &StoreRepoPG{db: db}
}

type PetStoreRepository interface {
	GetPetInventoryByStatus(ctx context.Context) (map[string]int, error)
	CreateOrder(ctx context.Context, order models.Order) error
	GetOrderByID(ctx context.Context, id int64) (models.Order, error)
	DeleteOrderByID(ctx context.Context, id int64) error
}

func (r *StoreRepoPG) GetPetInventoryByStatus(ctx context.Context) (map[string]int, error) {
	query := `
		SELECT status, COUNT(*) 
		FROM pets
		GROUP BY status;
	`

	rows, err := r.db.QueryContext(ctx, query)
	if err != nil {
		return nil, fmt.Errorf("GetPetInventoryByStatus: failed to execute query: %w", err)
	}
	defer rows.Close()

	inventory := make(map[string]int)
	for rows.Next() {
		var status string
		var count int
		if err := rows.Scan(&status, &count); err != nil {
			return nil, fmt.Errorf("GetPetInventoryByStatus: failed to scan row: %w", err)
		}
		inventory[status] = count
	}

	return inventory, nil
}

func (r *StoreRepoPG) CreateOrder(ctx context.Context, order models.Order) error {
	query := `
		INSERT INTO orders (id, pet_id, quantity, ship_date, status, complete)
		VALUES ($1, $2, $3, $4, $5, $6)
	`

	_, err := r.db.ExecContext(ctx, query,
		order.ID,
		order.PetID,
		order.Quantity,
		order.ShipDate,
		order.Status,
		order.Complete,
	)

	if err != nil {
		return fmt.Errorf("CreateOrder: failed to insert order: %w", err)
	}

	return nil
}

func (r *StoreRepoPG) GetOrderByID(ctx context.Context, id int64) (models.Order, error) {
	query := `
		SELECT id, pet_id, quantity, ship_date, status, complete
		FROM orders
		WHERE id = $1
	`
	var order models.Order
	err := r.db.QueryRowContext(ctx, query, id).Scan(
		&order.ID,
		&order.PetID,
		&order.Quantity,
		&order.ShipDate,
		&order.Status,
		&order.Complete,
	)
	if err == sql.ErrNoRows {
		return models.Order{}, nil
	}

	if err != nil {
		return models.Order{}, fmt.Errorf("GetOrderByID: failed to get order with ID %d: %w", id, err)
	}

	return order, nil
}

func (r *StoreRepoPG) DeleteOrderByID(ctx context.Context, id int64) error {
	result, err := r.db.ExecContext(ctx, `
		DELETE FROM orders WHERE id = $1
	`, id)
	if err != nil {
		return fmt.Errorf("DeleteOrderByID: failed to delete order with ID %d: %w", id, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("DeleteOrderByID: failed to check affected rows for order with ID %d: %w", id, err)
	}
	if rowsAffected == 0 {
		return sql.ErrNoRows
	}

	return nil
}
