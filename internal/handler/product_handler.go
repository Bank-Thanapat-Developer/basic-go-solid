// Package handler is the HTTP adapter for Fiber v2. Handlers should be THIN:
// parse + validate the request, call the service, format the response. Any
// branching that resembles "business logic" belongs in the service.
package handler

import (
	"strconv"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/service"
	"github.com/komgriptech/basic_solid/pkg/apperr"
	"github.com/komgriptech/basic_solid/pkg/response"
)

type ProductHandler struct {
	svc       service.ProductService
	validator *validator.Validate
}

func NewProductHandler(svc service.ProductService, v *validator.Validate) *ProductHandler {
	return &ProductHandler{svc: svc, validator: v}
}

func (h *ProductHandler) Create(c *fiber.Ctx) error {
	var req dto.CreateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "invalid request body", err))
	}
	if err := h.validator.Struct(req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "validation failed", err))
	}
	p, err := h.svc.Create(c.UserContext(), req)
	if err != nil {
		return response.WriteError(c, err)
	}
	return response.Created(c, toProductResponse(p))
}

func (h *ProductHandler) List(c *fiber.Ctx) error {
	products, err := h.svc.List(c.UserContext())
	if err != nil {
		return response.WriteError(c, err)
	}
	out := make([]dto.ProductResponse, 0, len(products))
	for i := range products {
		out = append(out, toProductResponse(&products[i]))
	}
	return response.OK(c, out)
}

func (h *ProductHandler) GetByID(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return response.WriteError(c, err)
	}
	p, err := h.svc.GetByID(c.UserContext(), id)
	if err != nil {
		return response.WriteError(c, err)
	}
	return response.OK(c, toProductResponse(p))
}

func (h *ProductHandler) Update(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return response.WriteError(c, err)
	}
	var req dto.UpdateProductRequest
	if err := c.BodyParser(&req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "invalid request body", err))
	}
	if err := h.validator.Struct(req); err != nil {
		return response.WriteError(c, apperr.Wrap(apperr.KindValidation, "validation failed", err))
	}
	p, err := h.svc.Update(c.UserContext(), id, req)
	if err != nil {
		return response.WriteError(c, err)
	}
	return response.OK(c, toProductResponse(p))
}

func (h *ProductHandler) Delete(c *fiber.Ctx) error {
	id, err := parseIDParam(c)
	if err != nil {
		return response.WriteError(c, err)
	}
	if err := h.svc.Delete(c.UserContext(), id); err != nil {
		return response.WriteError(c, err)
	}
	return response.NoContent(c)
}

func parseIDParam(c *fiber.Ctx) (uint64, error) {
	id, err := strconv.ParseUint(c.Params("id"), 10, 64)
	if err != nil || id == 0 {
		return 0, apperr.New(apperr.KindValidation, "invalid id parameter")
	}
	return id, nil
}

func toProductResponse(p *domain.Product) dto.ProductResponse {
	return dto.ProductResponse{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		Price:       p.Price,
		Stock:       p.Stock,
	}
}
