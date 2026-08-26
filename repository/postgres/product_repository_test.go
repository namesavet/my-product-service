package postgres

import (
	"context"
	"os"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"my-product-service/domain"
)

func setupDB(t *testing.T) *pgxpool.Pool {
	dsn := os.Getenv("POSTGRES_TEST_DSN")
	if dsn == "" {
		t.Skip("skip: POSTGRES_TEST_DSN not set, run docker-compose up -d db first")
	}

	db, err := pgxpool.New(context.Background(), dsn)
	if err != nil {
		t.Fatalf("failed to connect to test db: %v", err)
	}

	_, err = db.Exec(context.Background(), "TRUNCATE products")
	if err != nil {
		t.Fatalf("failed to truncate products table: %v", err)
	}

	t.Cleanup(func() { db.Close() })
	return db
}

func TestProductRepository_CreateThenGet(t *testing.T) {
	db := setupDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	created, err := repo.Create(ctx, domain.Product{Name: "Coffee", Price: 100})
	if err != nil {
		t.Fatalf("create failed: %v", err)
	}
	if created.ID == "" {
		t.Fatal("expected created product to have an ID")
	}

	fetched, err := repo.GetByID(ctx, created.ID)
	if err != nil {
		t.Fatalf("get failed: %v", err)
	}
	if fetched.Name != "Coffee" {
		t.Errorf("expected name Coffee, got %s", fetched.Name)
	}
}

func TestProductRepository_GetByID_NotFound(t *testing.T) {
	db := setupDB(t)
	repo := NewProductRepository(db)

	_, err := repo.GetByID(context.Background(), "00000000-0000-0000-0000-000000000000")
	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestProductRepository_Update(t *testing.T) {
	db := setupDB(t)
	repo := NewProductRepository(db)
	ctx := context.Background()

	created, _ := repo.Create(ctx, domain.Product{Name: "Coffee", Price: 100})

	created.Name = "Iced Coffee"
	if err := repo.Update(ctx, created); err != nil {
		t.Fatalf("update failed: %v", err)
	}

	fetched, _ := repo.GetByID(ctx, created.ID)
	if fetched.Name != "Iced Coffee" {
		t.Errorf("expected updated name, got %s", fetched.Name)
	}
}
