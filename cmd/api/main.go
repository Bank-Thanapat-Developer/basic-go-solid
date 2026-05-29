// Command api is the composition root. It is the *only* file allowed to know
// about EVERY layer (config, db, repo, service, handler, router). Everything
// else stays decoupled and depends only on its immediate neighbour via
// interfaces.
package main

import (
	"context"
	"errors"
	"log"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/fiber/v2/middleware/recover"

	"github.com/komgriptech/basic_solid/internal/config"
	"github.com/komgriptech/basic_solid/internal/database"
	"github.com/komgriptech/basic_solid/internal/handler"
	"github.com/komgriptech/basic_solid/internal/repository"
	"github.com/komgriptech/basic_solid/internal/router"
	"github.com/komgriptech/basic_solid/internal/service"
)

func main() {
	cfg := config.Load()

	db, err := database.NewPostgres(database.DefaultOptions(cfg.PostgresDSN()))
	if err != nil {
		log.Fatalf("database: %v", err)
	}

	// Wire dependencies — bottom up. Each layer receives the layer below as
	// an INTERFACE, not a concrete type. This is the DIP in practice.
	productRepo := repository.NewGormProductRepository(db)
	orderRepo := repository.NewGormOrderRepository(db)

	productSvc := service.NewProductService(productRepo)
	orderSvc := service.NewOrderService(orderRepo, productRepo)

	v := validator.New(validator.WithRequiredStructEnabled())
	productHandler := handler.NewProductHandler(productSvc, v)
	orderHandler := handler.NewOrderHandler(orderSvc, v)

	app := fiber.New(fiber.Config{
		AppName:      "basic_solid",
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	})
	app.Use(recover.New())
	app.Use(logger.New())
	app.Use(cors.New())

	router.Register(app, router.Deps{
		Products: productHandler,
		Orders:   orderHandler,
	})

	go func() {
		addr := ":" + cfg.AppPort
		log.Printf("listening on %s (env=%s)", addr, cfg.AppEnv)
		if err := app.Listen(addr); err != nil && !errors.Is(err, fiber.ErrServiceUnavailable) {
			log.Fatalf("listen: %v", err)
		}
	}()

	// Graceful shutdown — important so in-flight requests are allowed to
	// finish and DB connections are closed cleanly.
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, os.Interrupt, syscall.SIGTERM)
	<-quit
	log.Println("shutting down...")

	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := app.ShutdownWithContext(ctx); err != nil {
		log.Printf("shutdown: %v", err)
	}
	if sqlDB, err := db.DB(); err == nil {
		_ = sqlDB.Close()
	}
	log.Println("bye")
}
