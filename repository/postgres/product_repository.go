package postgres

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"my-product-service/domain"
)

type ProductRepository struct {
	db *pgxpool.Pool
}

func NewProductRepository(db *pgxpool.Pool) *ProductRepository {
	return &ProductRepository{db: db}
}

func (r *ProductRepository) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	query := `INSERT INTO products (name, description, price, sale_price)
	          VALUES ($1, $2, $3, $4) RETURNING id`

	err := r.db.QueryRow(ctx, query, p.Name, p.Description, p.Price, p.SalePrice).Scan(&p.ID)
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (r *ProductRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	query := `SELECT id, name, description, price, sale_price FROM products WHERE id = $1`

	var p domain.Product
	err := r.db.QueryRow(ctx, query, id).Scan(&p.ID, &p.Name, &p.Description, &p.Price, &p.SalePrice)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Product{}, domain.ErrProductNotFound
	}
	if err != nil {
		return domain.Product{}, err
	}
	return p, nil
}

func (r *ProductRepository) Update(ctx context.Context, p domain.Product) error {
	query := `UPDATE products SET name = $2, description = $3, price = $4, sale_price = $5
	          WHERE id = $1`

	result, err := r.db.Exec(ctx, query, p.ID, p.Name, p.Description, p.Price, p.SalePrice)
	if err != nil {
		return err
	}
	if result.RowsAffected() == 0 {
		return domain.ErrProductNotFound
	}
	return nil
}
