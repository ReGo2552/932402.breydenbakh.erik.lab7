package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"go_server/internal/model"

	_ "modernc.org/sqlite"
)

const schema = `
CREATE TABLE IF NOT EXISTS products (
	id INTEGER PRIMARY KEY AUTOINCREMENT,
	name TEXT NOT NULL CHECK(length(trim(name)) > 0),
	price REAL NOT NULL CHECK(price >= 0),
	stock INTEGER NOT NULL CHECK(stock >= 0)
);`

type SQLiteRepo struct {
	db *sql.DB
}

func NewSQLite(dbPath string) (*SQLiteRepo, error) {
	db, err := sql.Open("sqlite", dbPath)
	if err != nil {
		return nil, fmt.Errorf("open sqlite: %w", err)
	}

	// SQLite allows one writer at a time; a single pooled connection avoids SQLITE_BUSY.
	db.SetMaxOpenConns(1)

	if err := db.Ping(); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping sqlite: %w", err)
	}

	if _, err := db.Exec(schema); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("init schema: %w", err)
	}

	return &SQLiteRepo{db: db}, nil
}

func (r *SQLiteRepo) Close() error {
	return r.db.Close()
}

func (r *SQLiteRepo) GetProducts(ctx context.Context, filter model.ProductFilter) ([]model.Product, error) {
	query := "SELECT id, name, price, stock FROM products"
	var args []any

	switch {
	case filter.MinPrice != nil && filter.MaxPrice != nil:
		query += " WHERE price BETWEEN ? AND ?"
		args = append(args, *filter.MinPrice, *filter.MaxPrice)
	case filter.MinPrice != nil:
		query += " WHERE price >= ?"
		args = append(args, *filter.MinPrice)
	case filter.MaxPrice != nil:
		query += " WHERE price <= ?"
		args = append(args, *filter.MaxPrice)
	}

	query += " ORDER BY id ASC"

	rows, err := r.db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("query products: %w", err)
	}
	defer rows.Close()

	products := make([]model.Product, 0)
	for rows.Next() {
		var p model.Product
		if err := rows.Scan(&p.ID, &p.Name, &p.Price, &p.Stock); err != nil {
			return nil, fmt.Errorf("scan product: %w", err)
		}
		products = append(products, p)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate products: %w", err)
	}

	return products, nil
}

func (r *SQLiteRepo) CreateProduct(ctx context.Context, name string, price float64, stock int) (model.Product, error) {
	var p model.Product
	err := r.db.QueryRowContext(
		ctx,
		"INSERT INTO products (name, price, stock) VALUES (?, ?, ?) RETURNING id, name, price, stock",
		name, price, stock,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
	if err != nil {
		return model.Product{}, fmt.Errorf("insert product: %w", err)
	}

	return p, nil
}

func (r *SQLiteRepo) UpdateProductStock(ctx context.Context, id int64, stock int) (model.Product, error) {
	var p model.Product
	err := r.db.QueryRowContext(
		ctx,
		"UPDATE products SET stock = ? WHERE id = ? RETURNING id, name, price, stock",
		stock, id,
	).Scan(&p.ID, &p.Name, &p.Price, &p.Stock)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Product{}, model.ErrNotFound
	}
	if err != nil {
		return model.Product{}, fmt.Errorf("update product stock: %w", err)
	}

	return p, nil
}

func (r *SQLiteRepo) DeleteProduct(ctx context.Context, id int64) error {
	res, err := r.db.ExecContext(ctx, "DELETE FROM products WHERE id = ?", id)
	if err != nil {
		return fmt.Errorf("delete product: %w", err)
	}

	affected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}
	if affected == 0 {
		return model.ErrNotFound
	}

	return nil
}
