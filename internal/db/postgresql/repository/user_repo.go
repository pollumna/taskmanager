package repository

import (
	"context"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/pollumna/taskmanager/internal/models"
	"time"
)

type UserPostgresRepo struct {
	db *pgxpool.Pool
}

func NewUserPostgresRepo(db *pgxpool.Pool) *UserPostgresRepo {
	return &UserPostgresRepo{db: db}
}

func (r *UserPostgresRepo) CreateUser(ctx context.Context, user models.User) (int, error) {
	query := `INSERT INTO users (email, password_hash, created_at) 
              VALUES (@userEmail, @passwordHash, @createdAt)
              RETURNING id`
	args := pgx.NamedArgs{
		"userEmail":    user.Email,
		"passwordHash": user.PasswordHash,
		"createdAt":    time.Now(),
	}

	var id int
	err := r.db.QueryRow(ctx, query, args).Scan(&id)
	return id, err
}

func (r *UserPostgresRepo) GetUser(ctx context.Context, id int) (models.User, error) {
	query := `SELECT id, email, password_hash, created_at FROM users WHERE id=$1`
	var u models.User
	err := r.db.QueryRow(ctx, query, id).Scan(&u.ID, &u.Email, &u.PasswordHash, &u.CreatedAt)
	return u, err
}

func (r *UserPostgresRepo) UpdateUser(ctx context.Context, user models.User) error {
	query := `UPDATE users SET password_hash=$1 WHERE id=$2`
	_, err := r.db.Exec(ctx, query, user.PasswordHash, user.ID)
	return err
}

func (r *UserPostgresRepo) DeleteUser(ctx context.Context, id int) error {
	query := `DELETE FROM users WHERE id=$1`
	_, err := r.db.Exec(ctx, query, id)
	return err
}
