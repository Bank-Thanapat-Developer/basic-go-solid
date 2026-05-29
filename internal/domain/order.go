package domain

import "time"

type OrderStatus string

const (
	OrderStatusPending   OrderStatus = "pending"
	OrderStatusConfirmed OrderStatus = "confirmed"
	OrderStatusCancelled OrderStatus = "cancelled"
)

type Order struct {
	ID          uint64      `gorm:"primaryKey" json:"id"`
	UserID      uint64      `                  json:"user_id"`
	TotalAmount float64     `gorm:"type:numeric(14,2)" json:"total_amount"`
	Status      OrderStatus `gorm:"size:32"    json:"status"`
	CreatedAt   time.Time   `                  json:"created_at"`
	UpdatedAt   time.Time   `                  json:"updated_at"`

	Items []OrderItem `gorm:"foreignKey:OrderID;constraint:OnDelete:CASCADE" json:"items,omitempty"`
}

func (Order) TableName() string { return "orders" }
