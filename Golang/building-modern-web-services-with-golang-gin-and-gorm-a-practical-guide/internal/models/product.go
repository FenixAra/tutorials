// Package models holds the GORM models, one struct per table.
package models

import "gorm.io/gorm"

// Product is one row in the products table.
// gorm.Model adds ID, CreatedAt, UpdatedAt and DeletedAt.
type Product struct {
	gorm.Model
	Name       string `gorm:"size:100;not null"`
	PricePaise int64  `gorm:"not null"` // money as whole paise, never float64
}
