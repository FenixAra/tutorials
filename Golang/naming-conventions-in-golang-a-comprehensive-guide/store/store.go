// Package store keeps products in memory.
package store

import (
	"errors"
	"strings"
)

// MaxItems is how many products a Store holds.
const MaxItems = 3

// ErrNotFound is returned when no product has the given ID.
var ErrNotFound = errors.New("product not found")

// Product is one thing we sell. The price field is unexported, so
// other packages go through Price and SetPrice.
type Product struct {
	ID       int
	Name     string
	ImageURL string
	price    int64 // paise
}

// Price returns the price in paise. No "Get" in front.
func (p *Product) Price() int64 { return p.price }

// SetPrice changes the price, ignoring negative values.
func (p *Product) SetPrice(paise int64) {
	if paise >= 0 {
		p.price = paise
	}
}

// Pricer is anything that has a price. One method, so the name ends in -er.
type Pricer interface {
	Price() int64
}

// Store holds products. Callers write store.Store, store.New.
type Store struct {
	items []*Product
}

// New returns an empty Store.
func New() *Store { return &Store{} }

// Add stores a product and returns its ID.
func (s *Store) Add(name string, paise int64) (int, error) {
	if len(s.items) == MaxItems {
		return 0, errors.New("store is full")
	}
	p := &Product{ID: len(s.items) + 1, Name: cleanName(name), price: paise}
	s.items = append(s.items, p)
	return p.ID, nil
}

// ByID finds a product.
func (s *Store) ByID(id int) (*Product, error) {
	for _, p := range s.items {
		if p.ID == id {
			return p, nil
		}
	}
	return nil, ErrNotFound
}

// cleanName is unexported: only this package can call it.
func cleanName(n string) string { return strings.TrimSpace(n) }
