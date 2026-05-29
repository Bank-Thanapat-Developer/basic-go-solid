package dto

type CreateOrderItemRequest struct {
	ProductID uint64 `json:"product_id" validate:"required"`
	Quantity  int    `json:"quantity"   validate:"required,gt=0"`
}

type CreateOrderRequest struct {
	UserID uint64                   `json:"user_id" validate:"required"`
	Items  []CreateOrderItemRequest `json:"items"   validate:"required,min=1,dive"`
}

type OrderItemResponse struct {
	ProductID uint64  `json:"product_id"`
	Quantity  int     `json:"quantity"`
	UnitPrice float64 `json:"unit_price"`
	Subtotal  float64 `json:"subtotal"`
}

type OrderResponse struct {
	ID          uint64              `json:"id"`
	UserID      uint64              `json:"user_id"`
	TotalAmount float64             `json:"total_amount"`
	Status      string              `json:"status"`
	Items       []OrderItemResponse `json:"items"`
}
