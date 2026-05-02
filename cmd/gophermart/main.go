package main

import (
	"context"
	"database/sql"
	"diploma/internal/api"
	"diploma/internal/config"
	"diploma/internal/storage"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

func main() {
	cfg := config.ParseConfig()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	dbPool, err := pgxpool.New(ctx, cfg.DatabaseConnString)
	if err != nil {
		log.Fatalf("failed to connect to database: %v", err)
	}
	defer dbPool.Close()

	if err := dbPool.Ping(ctx); err != nil {
		log.Fatalf("failed to ping database: %v", err)
	}
	log.Println("Database connected")

	if err := runMigrations(ctx, dbPool); err != nil {
		log.Fatalf("Migration failed: %v", err)
	}
	log.Println("Migrations applied successfully")

	userRepo := &storage.PGUserRepository{Pool: dbPool}

	mux := http.NewServeMux()

	registerHandler := &api.RegisterHandler{Repo: userRepo, JWTSecret: []byte(cfg.JWTSecret),
		CookieCfg: config.CookieConfig{Name: "token"}}

	mux.HandleFunc("POST /api/user/register", registerHandler.ServeHTTP)

	srv := &http.Server{
		Addr:         cfg.RunAddress,
		Handler:      mux,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 15 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("Server is listening on %s\n", cfg.RunAddress)
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Fatalf("server failed: %v", err)
		}
	}()

	// Ожидание сигнала завершения
	<-stop
	log.Println("Shutting down server...")

	// Отмена воркера и завершение сервера
	cancel()
	shutdownCtx, shutdownCancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer shutdownCancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Fatalf("server shutdown failed: %v", err)
	}
	log.Println("Server stopped gracefully")
}

func runMigrations(ctx context.Context, pool *pgxpool.Pool) error {
	// Goose требует обычную *sql.DB, поэтому создаём её из пула pgx
	db, err := pool.Acquire(ctx)
	if err != nil {
		return err
	}
	defer db.Release()

	// Goose не работает напрямую с pgx, используем адаптер или stdlib
	// Проще всего использовать стандартный driver для миграций
	stdDB, err := sql.Open("pgx", pool.Config().ConnString())
	if err != nil {
		return err
	}
	defer stdDB.Close()

	goose.SetDialect("postgres")
	goose.SetLogger(log.New(os.Stdout, "", 0))
	return goose.Up(stdDB, "migrations")
}
