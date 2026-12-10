// Command linkdrop serves the Linkdrop API on :8080.
// It reads the Postgres connection string from DATABASE_URL.
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"

	"example.com/linkdrop/internal/httpapi"
	"example.com/linkdrop/internal/links"
	"example.com/linkdrop/internal/pgstore"
)

func main() {
	if err := run(context.Background()); err != nil {
		log.Fatal(err)
	}
}

func run(ctx context.Context) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is not set")
	}
	db, err := pgstore.Open(ctx, dsn)
	if err != nil {
		return fmt.Errorf("open database: %w", err)
	}
	defer db.Close()
	if err := pgstore.Migrate(ctx, db); err != nil {
		return fmt.Errorf("migrate: %w", err)
	}

	h := httpapi.NewHandler(links.NewService(pgstore.New(db)))
	log.Println("linkdrop listening on :8080")
	return http.ListenAndServe(":8080", h)
}
