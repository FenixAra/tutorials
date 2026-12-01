// Package daos runs the database queries. Nothing else imports gorm.
package daos

import (
	"context"
	"errors"

	"example.com/shop/internal/models"
	"gorm.io/gorm"
)

var ErrNotFound = errors.New("not found")

type ProductDAO struct {
	db *gorm.DB
}

func NewProductDAO(db *gorm.DB) *ProductDAO {
	return &ProductDAO{db: db}
}

func (d *ProductDAO) List(ctx context.Context) ([]models.Product, error) {
	var ps []models.Product
	err := d.db.WithContext(ctx).Order("id").Find(&ps).Error
	return ps, err
}

func (d *ProductDAO) Get(ctx context.Context, id uint) (models.Product, error) {
	var p models.Product
	err := d.db.WithContext(ctx).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return p, ErrNotFound
	}
	return p, err
}

func (d *ProductDAO) FindByName(ctx context.Context, name string) (models.Product, error) {
	var ps []models.Product
	err := d.db.WithContext(ctx).Where("name = ?", name).Limit(1).Find(&ps).Error
	if err != nil {
		return models.Product{}, err
	}
	if len(ps) == 0 {
		return models.Product{}, ErrNotFound
	}
	return ps[0], nil
}

func (d *ProductDAO) Create(ctx context.Context, p *models.Product) error {
	return d.db.WithContext(ctx).Create(p).Error
}

func (d *ProductDAO) Update(ctx context.Context, p *models.Product) error {
	return d.db.WithContext(ctx).Save(p).Error
}

func (d *ProductDAO) Delete(ctx context.Context, id uint) error {
	res := d.db.WithContext(ctx).Delete(&models.Product{}, id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}
