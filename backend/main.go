package main

import (
	"context"
	"database/sql"
	"errors"
	"log"
	"net"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-sql-driver/mysql"
)

func main() {
	db, err := sql.Open("mysql", mysqlDSN())
	if err != nil {
		log.Fatalf("could not configure MySQL connection: %v", err)
	}
	defer db.Close()

	ctx, cancel := context.WithTimeout(context.Background(), time.Minute)
	defer cancel()
	connected := false
	for attempt := 1; attempt <= 30; attempt++ {
		if err := db.PingContext(ctx); err == nil {
			connected = true
			break
		} else {
			log.Printf("database unavailable (attempt %d/30): %v", attempt, err)
		}
		time.Sleep(2 * time.Second)
	}
	if !connected {
		log.Fatal("could not connect to MySQL within 1 minute")
	}

	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()
		if err := db.PingContext(ctx); err != nil {
			http.Error(w, "database unavailable", http.StatusServiceUnavailable)
			return
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /livez", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})
	registerContactRoutes(mux, db)

	server := &http.Server{
		Addr:              ":" + envOr("HTTP_PORT", "8080"),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}
	serverErrors := make(chan error, 1)
	go func() {
		log.Printf("API listening on %s", server.Addr)
		serverErrors <- server.ListenAndServe()
	}()

	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)
	select {
	case err := <-serverErrors:
		if !errors.Is(err, http.ErrServerClosed) {
			log.Fatal(err)
		}
	case <-stop:
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		if err := server.Shutdown(ctx); err != nil {
			log.Printf("graceful shutdown failed: %v", err)
		}
	}
}

func mysqlDSN() string {
	config := mysql.NewConfig()
	config.User = requiredEnv("DB_USER")
	config.Passwd = requiredEnv("DB_PASSWORD")
	config.Net = "tcp"
	config.Addr = net.JoinHostPort(envOr("DB_HOST", "localhost"), envOr("DB_PORT", "3306"))
	config.DBName = envOr("DB_NAME", "contacts")
	config.ParseTime = true
	config.Loc = time.UTC
	return config.FormatDSN()
}

func requiredEnv(name string) string {
	value := os.Getenv(name)
	if value == "" {
		log.Fatalf("required environment variable %s is not set", name)
	}
	return value
}

func envOr(name, fallback string) string {
	if value := os.Getenv(name); value != "" {
		return value
	}
	return fallback
}
