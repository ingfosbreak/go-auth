package repository

import (
	"context"
	"github.com/ingfosbreak/go-auth/internal/domain"
	"database/sql"
)

type UserRepository interface {
	Create(ctx context.Context, user domain.User) error
	GetByEmail(ctx context.Context, email string) (*domain.User, error)
}

type userRepository struct {
	db *sql.DB
}

func NewUserRepository(db *sql.DB) UserRepository {
	return &userRepository{db: db}
}

func (r *userRepository) Create(ctx context.Context, user domain.User) error {
	query := `
		INSERT INTO users (email, password, created_at)
		VALUES ($1, $2, NOW())
	`
	_, err := r.db.ExecContext(ctx, query, user.Email, user.Password)
	
	return err
}

func (r *userRepository) GetByEmail(ctx context.Context, email string) (*domain.User, error) {
	u := domain.User{}
	query := `SELECT id, email, password, created_at FROM users WHERE email=$1 LIMIT 1`

	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&u.ID, &u.Email, &u.Password, &u.CreatedAt,
	)

	if err != nil {
		return nil, err
	}
	return &u, nil
}
