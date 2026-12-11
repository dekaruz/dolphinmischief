package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"syscall"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
	"github.com/redis/go-redis/v9"

	"shop/backend/internal/backoffice"
	"shop/backend/internal/httpapi"
	"shop/backend/internal/product"
)

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	backofficeToken := os.Getenv("BACKOFFICE_TOKEN")
	if len(backofficeToken) < 32 {
		return errors.New("BACKOFFICE_TOKEN must contain at least 32 characters")
	}

	databaseURL := env("DATABASE_URL", "postgres://shop:shop@localhost:5432/shop?sslmode=disable")
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return err
	}
	defer db.Close()

	startupCtx, cancelStartup := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancelStartup()
	if err := db.PingContext(startupCtx); err != nil {
		return err
	}

	redisDB, err := strconv.Atoi(env("REDIS_DB", "0"))
	if err != nil {
		return err
	}
	cache := redis.NewClient(&redis.Options{
		Addr:     env("REDIS_ADDR", "localhost:6379"),
		Password: os.Getenv("REDIS_PASSWORD"),
		DB:       redisDB,
	})
	defer cache.Close()

	if err := cache.Ping(startupCtx).Err(); err != nil {
		return err
	}

	products := product.NewService(db, cache)
	admin := backoffice.NewService(db)
	api := httpapi.New(products, admin, env("CORS_ORIGIN", "http://localhost:5173"), backofficeToken)
	server := &http.Server{
		Addr:              env("HTTP_ADDR", ":8080"),
		Handler:           api,
		ReadHeaderTimeout: 5 * time.Second,
	}

	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	signals := make(chan os.Signal, 1)
	signal.Notify(signals, os.Interrupt, syscall.SIGTERM)
	defer signal.Stop(signals)

	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			return err
		}
	case <-signals:
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(shutdownCtx); err != nil {
			return err
		}
	}

	return nil
}

func env(key, fallback string) string {
	if value := os.Getenv(key); value != "" {
		return value
	}
	return fallback
}
