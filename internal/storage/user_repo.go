package storage

import (
	"context"
	"errors"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/google/uuid"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

var ErrLoginExists = errors.New("login already exists")

// UserRepository описывает контракт взаимодействия с таблицей users.
type UserRepository interface {
	CreateUser(ctx context.Context, login, passwordHash string) (uuid.UUID, error)
}

// PGUserRepository реализует UserRepository с использованием pgx.
type PGUserRepository struct {
	Pool *pgxpool.Pool
}

// CreateUser вставляет нового пользователя в БД. Возвращает ErrLoginExists при конфликте.
func (r *PGUserRepository) CreateUser(ctx context.Context, login, passwordHash string) (uuid.UUID, error) {
	var id uuid.UUID

	err := r.Pool.QueryRow(ctx, `
		INSERT INTO users (login, password_hash)
		VALUES ($1, $2)
		ON CONFLICT (login) DO NOTHING
		RETURNING id
	`, login, passwordHash).Scan(&id)

	if err != nil {
		if errors.Is(err, pgx.ErrNoRows) {
			return uuid.Nil, ErrLoginExists
		}
		// Проверка на constraint violation (pgcode 23505) как fallback
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) && pgErr.Code == "23505" {
			return uuid.Nil, ErrLoginExists
		}
		return uuid.Nil, err
	}

	return id, nil
}
