package handler

import (
	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/service"
	"github.com/komgriptech/basic_solid/pkg/apperr"
	"github.com/komgriptech/basic_solid/pkg/response"
)

type OrderHandler struct {
	svc       service.OrderService
	validator *validator.Validate
}

func NewOrderHandler(svc service.OrderService, v *validator.Validate) *OrderHandler {
	return &OrderHandler{svc: svc, validator: v}
}

func (h *OrderHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateOrderRequest
	if err := c.BodyParser(&req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "invalid request body", err))
	}
	if err := h.validator.Struct(req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "validation failed", err))
	}
	o, err := h.svc.Create(c.UserContext(), req)
	if err != nil {
		return response.WriteError(c, err)
	}
	return response.Created(c, toOrderResponse(o))
}

func (h *OrderHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return response.WriteError(c, err)
	}
	o, err := h.svc.GetByID(c.UserContext(), id)
	if err != nil {
		return response.WriteError(c, err)
	}
	return response.OK(c, toOrderResponse(o))
}

func toOrderResponse(o *domain.Order) dto.OrderResponse {
	items := make([]dto.OrderItemResponse, 0, len(o.Items))
	for _, it := range o.Items {
		items = append(items, dto.OrderItemResponse{
			ProductID: it.ProductID,
			Quantity:  it.Quantity,
			UnitPrice: it.UnitPrice,
			Subtotal:  it.Subtotal,
		})
	}
	return dto.OrderResponse{
		ID:          o.ID,
		UserID:      o.UserID,
		TotalAmount: o.TotalAmount,
		Status:      string(o.Status),
		Items:       items,
	}
}
