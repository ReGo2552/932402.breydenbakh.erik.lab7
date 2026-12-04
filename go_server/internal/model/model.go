package model

import "errors"

var ErrNotFound = errors.New("product not found")

type Product struct {
	ID    int64   `json:"id"`
	Name  string  `json:"name"`
	Price float64 `json:"price"`
	Stock int     `json:"stock"`
}

type ProductFilter struct {
	MinPrice *float64
	MaxPrice *float64
}

type CreateProductRequest struct {
	Name  *string  `json:"name"`
	Price *float64 `json:"price"`
	Stock *int     `json:"stock"`
}

type UpdateStockRequest struct {
	Stock *int `json:"stock"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}
