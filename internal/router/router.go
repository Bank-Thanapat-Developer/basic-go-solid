// Package router wires HTTP routes to handlers. Keeping this in its own
// package means main.go stays a tiny composition root, and adding a new
// route does not require touching the bootstrap code.
package router

import (
	"github.com/gofiber/fiber/v2"

	"github.com/komgriptech/basic_solid/internal/handler"
)

type Deps struct {
	Products *handler.ProductHandler
	Orders   *handler.OrderHandler
}

func Register(app *fiber.App, d Deps) {
	app.Get("/healthz", func(c *fiber.Ctx) error {
		return c.JSON(fiber.Map{"status": "ok"})
	})

	api := app.Group("/api/v1")

	products := api.Group("/products")
	products.Post("/", d.Products.Create)
	products.Get("/", d.Products.List)
	products.Get("/:id", d.Products.GetByID)
	products.Put("/:id", d.Products.Update)
	products.Delete("/:id", d.Products.Delete)

	orders := api.Group("/orders")
	orders.Post("/", d.Orders.Create)
	orders.Get("/:id", d.Orders.GetByID)
}
