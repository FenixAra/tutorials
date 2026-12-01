package services

import (
	"context"
	"errors"
	"testing"

	"example.com/shop/internal/models"
)

// fakeStore keeps products in a map, so these tests need no database.
type fakeStore struct {
	byID map[uint]models.Product
	next uint
}

func newFakeStore() *fakeStore { return &fakeStore{byID: map[uint]models.Product{}} }

func (f *fakeStore) List(ctx context.Context) ([]models.Product, error) {
	var ps []models.Product
	for _, p := range f.byID {
		ps = append(ps, p)
	}
	return ps, nil
}

func (f *fakeStore) Get(ctx context.Context, id uint) (models.Product, error) {
	p, ok := f.byID[id]
	if !ok {
		return p, ErrNotFound
	}
	return p, nil
}

func (f *fakeStore) FindByName(ctx context.Context, name string) (models.Product, error) {
	for _, p := range f.byID {
		if p.Name == name {
			return p, nil
		}
	}
	return models.Product{}, ErrNotFound
}

func (f *fakeStore) Create(ctx context.Context, p *models.Product) error {
	f.next++
	p.ID = f.next
	f.byID[p.ID] = *p
	return nil
}

func (f *fakeStore) Update(ctx context.Context, p *models.Product) error {
	f.byID[p.ID] = *p
	return nil
}

func (f *fakeStore) Delete(ctx context.Context, id uint) error {
	if _, ok := f.byID[id]; !ok {
		return ErrNotFound
	}
	delete(f.byID, id)
	return nil
}

func TestCreateTrimsAndRejectsDuplicateName(t *testing.T) {
	svc := NewProductService(newFakeStore())
	ctx := context.Background()

	p, err := svc.Create(ctx, "  Masala chai  ", 4900)
	if err != nil {
		t.Fatal(err)
	}
	if p.Name != "Masala chai" {
		t.Errorf("name = %q, want it trimmed", p.Name)
	}

	_, err = svc.Create(ctx, "Masala chai", 5900)
	if !errors.Is(err, ErrNameTaken) {
		t.Errorf("second create: err = %v, want ErrNameTaken", err)
	}
}

func TestUpdateKeepsOwnName(t *testing.T) {
	svc := NewProductService(newFakeStore())
	ctx := context.Background()
	p, _ := svc.Create(ctx, "Filter coffee", 3000)

	// Same name, new price: not a conflict with itself.
	got, err := svc.Update(ctx, p.ID, "Filter coffee", 3500)
	if err != nil {
		t.Fatal(err)
	}
	if got.PricePaise != 3500 {
		t.Errorf("price = %d, want 3500", got.PricePaise)
	}

	if _, err := svc.Update(ctx, 99, "Tea", 100); !errors.Is(err, ErrNotFound) {
		t.Errorf("update missing id: err = %v, want ErrNotFound", err)
	}
}
