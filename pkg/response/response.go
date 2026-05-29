// Package response standardises every JSON payload the API returns.
// Keeping this here (and not in handlers) prevents 10 different shapes of
// "success" / "error" objects from drifting across the codebase.
package response

import (
	"github.com/gofiber/fiber/v2"

	"github.com/komgriptech/basic_solid/pkg/apperr"
)

type Envelope struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

func OK(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusOK).JSON(Envelope{Success: true, Data: data})
}

func Created(c *fiber.Ctx, data any) error {
	return c.Status(fiber.StatusCreated).JSON(Envelope{Success: true, Data: data})
}

func NoContent(c *fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// WriteError converts any error into a consistent JSON shape.
// It is the *only* place we map domain errors to HTTP status codes.
func WriteError(c *fiber.Ctx, err error) error {
	status := fiber.StatusInternalServerError
	switch apperr.KindOf(err) {
	case apperr.KindValidation:
		status = fiber.StatusBadRequest
	case apperr.KindNotFound:
		status = fiber.StatusNotFound
	case apperr.KindConflict:
		status = fiber.StatusConflict
	case apperr.KindUnauthorized:
		status = fiber.StatusUnauthorized
	}
	return c.Status(status).JSON(Envelope{Success: false, Error: err.Error()})
}
