// Package dtos holds the JSON shapes the API reads and writes.
package dtos

import "example.com/shop/internal/models"

// ProductRequest is the body of POST /products and PUT /products/:id.
type ProductRequest struct {
	Name       string `json:"name" binding:"required,max=100"`
	PricePaise int64  `json:"price_paise" binding:"required,gt=0"`
}

// ProductResponse is what clients get back. No DeletedAt, no UpdatedAt.
type ProductResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	PricePaise int64  `json:"price_paise"`
}

type ErrorResponse struct {
	Error string `json:"error"`
}

func FromModel(p models.Product) ProductResponse {
	return ProductResponse{ID: p.ID, Name: p.Name, PricePaise: p.PricePaise}
}
