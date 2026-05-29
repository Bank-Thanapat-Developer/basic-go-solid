package domain

type OrderItem struct {
	ID        uint64  `gorm:"primaryKey" json:"id"`
	OrderID   uint64  `                  json:"order_id"`
	ProductID uint64  `                  json:"product_id"`
	Quantity  int     `                  json:"quantity"`
	UnitPrice float64 `gorm:"type:numeric(12,2)" json:"unit_price"`
	Subtotal  float64 `gorm:"type:numeric(14,2)" json:"subtotal"`
}

func (OrderItem) TableName() string { return "order_items" }
