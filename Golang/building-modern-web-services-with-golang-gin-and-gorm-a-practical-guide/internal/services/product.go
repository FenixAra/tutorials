// Package services holds the business rules. It knows nothing about HTTP or SQL.
package services

import (
	"context"
	"errors"
	"strings"

	"example.com/shop/internal/daos"
	"example.com/shop/internal/models"
)

var (
	ErrNotFound  = daos.ErrNotFound
	ErrNameTaken = errors.New("a product with this name already exists")
)

// ProductStore is what the service needs from the database.
// daos.ProductDAO satisfies it; tests use a fake.
type ProductStore interface {
	List(ctx context.Context) ([]models.Product, error)
	Get(ctx context.Context, id uint) (models.Product, error)
	FindByName(ctx context.Context, name string) (models.Product, error)
	Create(ctx context.Context, p *models.Product) error
	Update(ctx context.Context, p *models.Product) error
	Delete(ctx context.Context, id uint) error
}

type ProductService struct {
	store ProductStore
}

func NewProductService(store ProductStore) *ProductService {
	return &ProductService{store: store}
}

func (s *ProductService) List(ctx context.Context) ([]models.Product, error) {
	return s.store.List(ctx)
}

func (s *ProductService) Get(ctx context.Context, id uint) (models.Product, error) {
	return s.store.Get(ctx, id)
}

func (s *ProductService) Create(ctx context.Context, name string, pricePaise int64) (models.Product, error) {
	name = strings.TrimSpace(name)
	if err := s.checkName(ctx, name, 0); err != nil {
		return models.Product{}, err
	}
	p := models.Product{Name: name, PricePaise: pricePaise}
	err := s.store.Create(ctx, &p)
	return p, err
}

func (s *ProductService) Update(ctx context.Context, id uint, name string, pricePaise int64) (models.Product, error) {
	p, err := s.store.Get(ctx, id)
	if err != nil {
		return p, err
	}
	name = strings.TrimSpace(name)
	if err := s.checkName(ctx, name, id); err != nil {
		return p, err
	}
	p.Name, p.PricePaise = name, pricePaise
	err = s.store.Update(ctx, &p)
	return p, err
}

func (s *ProductService) Delete(ctx context.Context, id uint) error {
	return s.store.Delete(ctx, id)
}

// checkName fails if another product (not selfID) already uses name.
func (s *ProductService) checkName(ctx context.Context, name string, selfID uint) error {
	other, err := s.store.FindByName(ctx, name)
	switch {
	case errors.Is(err, ErrNotFound):
		return nil
	case err != nil:
		return err
	case other.ID != selfID:
		return ErrNameTaken
	}
	return nil
}
