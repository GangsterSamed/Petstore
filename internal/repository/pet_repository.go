package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

type PostgresPetRepository struct {
	db *sql.DB
}

// NewPostgresUserRepository создает новый экземпляр PostgresUserRepository
func NewPostgresPetRepository(db *sql.DB) *PostgresPetRepository {
	return &PostgresPetRepository{db: db}
}

type PetRepository interface {
	CreatePet(ctx context.Context, pet models.Pet) error
	UpdatePet(ctx context.Context, pet models.Pet) error
	GetPetByStatus(ctx context.Context, status string) ([]models.Pet, error)
	GetPetByTags(ctx context.Context, tags []models.Tag) ([]models.Pet, error)
	GetPetByID(ctx context.Context, id int64) (models.Pet, error)
	UpdatePetWithFormData(ctx context.Context, id int64, name, status string) error
	DeletePet(ctx context.Context, id int64) error
}

func (r *PostgresPetRepository) CreatePet(ctx context.Context, pet models.Pet) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Проверяем существование категории
	var categoryID int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM categories WHERE id = $1`,
		pet.Category.ID,
	).Scan(&categoryID)

	// Если категория не найдена - создаем новую
	if errors.Is(err, sql.ErrNoRows) {
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO categories (id, name) VALUES ($1, $2)`,
			pet.Category.ID,
			pet.Category.Name,
		)
		if err != nil {
			return fmt.Errorf("failed to insert category: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("failed to check category: %w", err)
	}

	_, err = tx.ExecContext(ctx, `INSERT INTO pets (id, name, status, category_id) VALUES ($1, $2, $3, $4)`,
		pet.ID, pet.Name, pet.Status, pet.Category.ID)
	if err != nil {
		return fmt.Errorf("failed to insert pet: %w", err)
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

// UpdatePet обновляет информацию о питомце.
func (r *PostgresPetRepository) UpdatePet(ctx context.Context, pet models.Pet) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	// Проверяем новую категорию
	var categoryID int64
	err = tx.QueryRowContext(
		ctx,
		`SELECT id FROM categories WHERE id = $1`,
		pet.Category.ID,
	).Scan(&categoryID)

	if errors.Is(err, sql.ErrNoRows) {
		// Создаем новую категорию
		_, err = tx.ExecContext(
			ctx,
			`INSERT INTO categories (id, name) VALUES ($1, $2)`,
			pet.Category.ID,
			pet.Category.Name,
		)
		if err != nil {
			return fmt.Errorf("failed to insert category: %w", err)
		}
	} else if err != nil {
		return fmt.Errorf("failed to check category: %w", err)
	}

	res, err := tx.ExecContext(ctx, `UPDATE pets SET name = $1, status = $2, category_id = $3 WHERE id = $4`,
		pet.Name, pet.Status, pet.Category.ID, pet.ID)
	if err != nil {
		return fmt.Errorf("failed to update pet: %w", err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows count: %w", err)
	}
	if count == 0 {
		return errors.New("pet not found")
	}

	if err := tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}
	return nil
}

func (r *PostgresPetRepository) GetPetByStatus(ctx context.Context, status string) ([]models.Pet, error) {
	rows, err := r.db.QueryContext(ctx, `SELECT id, name, status, category_id FROM pets WHERE status = $1`, status)
	if err != nil {
		return nil, fmt.Errorf("failed to query pets by status %s: %w", status, err)
	}
	defer rows.Close()

	var pets []models.Pet
	for rows.Next() {
		var pet models.Pet
		if err := rows.Scan(&pet.ID, &pet.Name, &pet.Status, &pet.Category.ID); err != nil {
			return nil, fmt.Errorf("failed to scan pet: %w", err)
		}
		pet.Category.Name, err = r.getCategoryName(ctx, pet.Category.ID)
		if err != nil {
			return nil, fmt.Errorf("failed to get category name for pet %s: %w", pet.ID, err)
		}
		pets = append(pets, pet)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("error while iterating over rows: %w", err)
	}

	return pets, nil
}

func (r *PostgresPetRepository) GetPetByTags(ctx context.Context, tags []models.Tag) ([]models.Pet, error) {
	// Если в сваггере зачеркнуто, значит реализация не требуется
	return nil, nil
}

func (r *PostgresPetRepository) GetPetByID(ctx context.Context, id int64) (models.Pet, error) {
	var pet models.Pet
	err := r.db.QueryRowContext(ctx, `SELECT id, name, status, category_id FROM pets WHERE id = $1`, id).
		Scan(&pet.ID, &pet.Name, &pet.Status, &pet.Category.ID)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return models.Pet{}, fmt.Errorf("pet with id %s not found: %w", id, err)
		}
		return models.Pet{}, fmt.Errorf("failed to get pet by id %s: %w", id, err)
	}

	// Получаем название категории
	pet.Category.Name, err = r.getCategoryName(ctx, pet.Category.ID)
	if err != nil {
		// Если категория удалена - возвращаем пустое имя
		if strings.Contains(err.Error(), "not found") {
			pet.Category.Name = ""
		} else {
			return models.Pet{}, err
		}
	}

	return pet, nil
}

func (r *PostgresPetRepository) UpdatePetWithFormData(ctx context.Context, id int64, name, status string) error {
	res, err := r.db.ExecContext(ctx, `UPDATE pets SET name = $1, status = $2 WHERE id = $3`, name, status, id)
	if err != nil {
		return err
	}

	count, err := res.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return errors.New("pet not found")
	}

	return nil
}

func (r *PostgresPetRepository) DeletePet(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, `DELETE FROM pets WHERE id = $1`, id)
	if err != nil {
		return fmt.Errorf("failed to delete pet with id %s: %w", id, err)
	}

	count, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to get affected rows count: %w", err)
	}
	if count == 0 {
		return fmt.Errorf("pet with id %s not found: %w", id, err)
	}

	return nil
}

func (r *PostgresPetRepository) getCategoryName(ctx context.Context, categoryID int64) (string, error) {
	var name string
	err := r.db.QueryRowContext(ctx, `SELECT name FROM categories WHERE id = $1`, categoryID).Scan(&name)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf("category with id %d not found: %w", categoryID, err)
		}
		return "", fmt.Errorf("failed to get category name: %w", err)
	}
	return name, nil
}
