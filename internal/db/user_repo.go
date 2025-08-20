package db

import (
	"context"
	"fmt"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pollumna/taskmanager/internal/models"
	"time"
)

type name struct {
}

func CreateUser(ctx context.Context, user models.User, db *pgxpool.Pool) error {
	query := `INSERT INTO users (email, password_hash, created_at) 
				VALUES (@userEmail, @passwordHash, @createdAt)
				RETURNING id`
	args := pgx.NamedArgs{
		"userEmail":    user.Email,
		"passwordHash": user.PasswordHash,
		"createdAt":    time.Now(),
	}
	_, err := db.Exec(ctx, query, args)
	if err != nil {
		return fmt.Errorf("unable to insert row: %w", err)
	}
	return nil
}

func GetUser(ctx context.Context, id int, db *pgxpool.Pool) (models.User, error) {
	query := `SELECT email, password_hash, created_at FROM users WHERE id = @id`
	args := pgx.NamedArgs{
		"id": id,
	}
	_, err := db.Exec(ctx, query, args)
	if err != nil {
		return models.User{}, err
	}

	var user models.User
	err = db.QueryRow(ctx, query, args).Scan(&user.Email, &user.PasswordHash, &user.CreatedAt)
	if err != nil {
		return models.User{}, err
	}
	return user, nil
}
