package domain

import "time"

type Product struct {
	ID          uint64    `gorm:"primaryKey"   json:"id"`
	Name        string    `gorm:"size:255"     json:"name"`
	Description string    `gorm:"type:text"    json:"description"`
	Price       float64   `gorm:"type:numeric(12,2)" json:"price"`
	Stock       int       `                    json:"stock"`
	CreatedAt   time.Time `                    json:"created_at"`
	UpdatedAt   time.Time `                    json:"updated_at"`
}

func (Product) TableName() string { return "products" }

// HasEnoughStock is a tiny piece of pure domain logic that lives on the
// entity itself — easy to test, no dependencies, no framework.
func (p *Product) HasEnoughStock(qty int) bool { return p.Stock >= qty }
