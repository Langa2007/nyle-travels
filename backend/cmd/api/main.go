package main

import (
	"bufio"
	"context"
	"errors"
	"log"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/Langa2007/nyle-travels/backend/internal/httpapi"
	"github.com/jackc/pgx/v5/pgxpool"
)

func main() {
	if err := loadDotEnv(".env", "../.env"); err != nil {
		log.Fatalf("load environment: %v", err)
	}
	port := env("PORT", "5000")
	var db *pgxpool.Pool
	dsn, err := databaseURL()
	if err != nil {
		log.Fatalf("database configuration: %v", err)
	}
	if dsn != "" {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		config, err := pgxpool.ParseConfig(dsn)
		if err != nil {
			log.Fatalf("database configuration: %v", err)
		}
		config.ConnConfig.RuntimeParams["search_path"] = "public"
		db, err = pgxpool.NewWithConfig(ctx, config)
		if err != nil {
			log.Fatalf("database configuration: %v", err)
		}
		if err = db.Ping(ctx); err != nil {
			log.Fatalf("database connection: %v", err)
		}
		defer db.Close()
		log.Println("PostgreSQL connected")
	} else {
		log.Println("DATABASE_URL is empty: starting in health-only mode")
	}

	origins := strings.Split(env("CORS_ORIGIN", "http://localhost:3001,http://localhost:3000,http://localhost:5173"), ",")
	for _, key := range []string{
		"FRONTEND_URL", "ADMIN_FRONTEND_URL", "FRONTEND_URL_REMOTE",
		"ADMIN_FRONTEND_URL_REMOTE", "DEV_FRONTEND_URL", "DEV_ADMIN_FRONTEND_URL",
	} {
		if value := strings.TrimSpace(os.Getenv(key)); value != "" {
			origins = append(origins, value)
		}
	}
	handler := httpapi.New(db, origins)
	srv := &http.Server{Addr: ":" + port, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 20 * time.Second, WriteTimeout: 30 * time.Second, IdleTimeout: 60 * time.Second}
	log.Printf("Nyle Travel Go API listening on :%s", port)
	serverErr := make(chan error, 1)
	go func() {
		serverErr <- srv.ListenAndServe()
	}()
	shutdownCtx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	select {
	case err := <-serverErr:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-shutdownCtx.Done():
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := srv.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
			if closeErr := srv.Close(); closeErr != nil {
				log.Printf("server close failed: %v", closeErr)
			}
		}
		if err := <-serverErr; err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Printf("HTTP server stopped with error: %v", err)
		}
	}
}

func databaseURL() (string, error) {
	for _, key := range []string{"DATABASE_URL_NEON", "DATABASE_URL_LOCAL", "DATABASE_URL"} {
		value := strings.TrimSpace(os.Getenv(key))
		if value == "" {
			continue
		}
		parsed, err := url.Parse(value)
		if err != nil {
			return "", err
		}
		query := parsed.Query()
		if query.Get("sslmode") == "" {
			query.Set("sslmode", "require")
			parsed.RawQuery = query.Encode()
		}
		return parsed.String(), nil
	}
	return "", nil
}

func env(k, fallback string) string {
	if v := os.Getenv(k); v != "" {
		return v
	}
	return fallback
}

func loadDotEnv(paths ...string) error {
	for _, path := range paths {
		file, err := os.Open(path)
		if err != nil {
			if errors.Is(err, os.ErrNotExist) {
				continue
			}
			return err
		}
		scanner := bufio.NewScanner(file)
		for scanner.Scan() {
			line := strings.TrimSpace(scanner.Text())
			if line == "" || strings.HasPrefix(line, "#") {
				continue
			}
			line = strings.TrimPrefix(line, "export ")
			key, value, found := strings.Cut(line, "=")
			if !found {
				continue
			}
			key = strings.TrimSpace(key)
			value = strings.TrimSpace(value)
			if len(value) >= 2 && ((value[0] == '"' && value[len(value)-1] == '"') || (value[0] == '\'' && value[len(value)-1] == '\'')) {
				value = value[1 : len(value)-1]
			}
			if key == "" {
				continue
			}
			if _, exists := os.LookupEnv(key); !exists {
				if err := os.Setenv(key, value); err != nil {
					_ = file.Close()
					return err
				}
			}
		}
		scanErr := scanner.Err()
		closeErr := file.Close()
		if scanErr != nil {
			return scanErr
		}
		if closeErr != nil {
			return closeErr
		}
	}
	return nil
}
