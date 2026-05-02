-- +goose Up
-- Создание таблицы пользователей
CREATE TABLE IF NOT EXISTS users (
                                     id UUID PRIMARY KEY DEFAULT gen_random_uuid(),
    login VARCHAR(255) UNIQUE NOT NULL,
    password_hash VARCHAR(255) NOT NULL,
    current_balance NUMERIC(10, 2) NOT NULL DEFAULT 0,
    withdrawn_balance NUMERIC(10, 2) NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
    );

-- Индекс для быстрого поиска по логину (создаётся автоматически UNIQUE, но явно полезен для JOIN)
CREATE INDEX IF NOT EXISTS idx_users_login ON users(login);

-- +goose Down
DROP TABLE IF EXISTS users CASCADE;