package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/Petstore/internal/models"
)

type PostgresUserRepository struct {
	db *sql.DB
}

func NewPostgresUserRepository(db *sql.DB) *PostgresUserRepository {
	return &PostgresUserRepository{db: db}
}

type UserRepository interface {
	CreateUsersWithList(ctx context.Context, users []models.User) error
	GetUserByUsername(ctx context.Context, username string) (*models.User, error)
	UpdateUser(ctx context.Context, username string, user models.User) error
	DeleteUser(ctx context.Context, username string) error
	CreateUser(ctx context.Context, user models.User) error
}

func (r *PostgresUserRepository) CreateUsersWithList(ctx context.Context, users []models.User) error {
	tx, err := r.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("failed to start transaction: %w", err)
	}
	defer tx.Rollback()

	for _, user := range users {
		_, err = tx.ExecContext(ctx, `INSERT INTO users (username, first_name, last_name, email, password, phone, user_status) 
                                      VALUES ($1, $2, $3, $4, $5, $6, $7)`,
			user.Username, user.FirstName, user.LastName, user.Email, user.Password, user.Phone, user.UserStatus)
		if err != nil {
			return fmt.Errorf("failed to insert user %s: %w", user.Username, err)
		}
	}

	if err = tx.Commit(); err != nil {
		return fmt.Errorf("failed to commit transaction: %w", err)
	}

	return nil
}

func (r *PostgresUserRepository) GetUserByUsername(ctx context.Context, username string) (*models.User, error) {
	var user models.User
	row := r.db.QueryRowContext(ctx, `SELECT id, username, first_name, last_name, email, password, phone, user_status 
                                      FROM users WHERE username = $1`, username)

	err := row.Scan(&user.ID, &user.Username, &user.FirstName, &user.LastName, &user.Email, &user.Password, &user.Phone, &user.UserStatus)
	if err != nil {
		if err == sql.ErrNoRows {
			return nil, errors.New("user not found")
		}
		return nil, fmt.Errorf("failed to fetch user by username: %w", err)
	}
	return &user, nil
}

func (r *PostgresUserRepository) UpdateUser(ctx context.Context, username string, user models.User) error {
	result, err := r.db.ExecContext(ctx, `
		UPDATE users SET 
			username = $1, 
			first_name = $2, 
			last_name = $3, 
			email = $4, 
			password = $5, 
			phone = $6, 
			user_status = $7
		WHERE username = $8`,
		user.Username, user.FirstName, user.LastName,
		user.Email, user.Password, user.Phone, user.UserStatus, username,
	)
	if err != nil {
		return fmt.Errorf("failed to update user: %w", err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check affected rows: %w", err)
	}
	if rowsAffected == 0 {
		return errors.New("user not found")
	}

	return nil
}

func (r *PostgresUserRepository) DeleteUser(ctx context.Context, username string) error {
	result, err := r.db.ExecContext(ctx, `DELETE FROM users WHERE username = $1`, username)
	if err != nil {
		return fmt.Errorf("failed to delete user %s: %w", username, err)
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("failed to check result of deletion: %w", err)
	}
	if rowsAffected == 0 {
		return fmt.Errorf("user %s not found", username)
	}

	return nil
}

func (r *PostgresUserRepository) CreateUser(ctx context.Context, user models.User) error {
	query := `
		INSERT INTO users (id, username, first_name, last_name, email, password, phone, user_status)
		VALUES ($1, $2, $3, $4, $5, $6, $7, $8)
	`

	_, err := r.db.Exec(
		query,
		user.ID,
		user.Username,
		user.FirstName,
		user.LastName,
		user.Email,
		user.Password,
		user.Phone,
		user.UserStatus,
	)

	return err
}
