package domain

import "time"

// User represents a customer who can place orders.
// In this tutorial we share one struct between the domain and persistence
// layers to keep things simple. In a larger system you might split this into
// a pure domain.User and a separate persistence.UserModel to avoid leaking
// GORM tags into business logic.
type User struct {
	ID        uint64    `gorm:"primaryKey"           json:"id"`
	Email     string    `gorm:"uniqueIndex;size:255" json:"email"`
	Name      string    `gorm:"size:255"             json:"name"`
	CreatedAt time.Time `                            json:"created_at"`
	UpdatedAt time.Time `                            json:"updated_at"`
}

func (User) TableName() string { return "users" }
