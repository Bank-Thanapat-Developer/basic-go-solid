package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

// OrderRepository exposes the persistence operations the order use cases need.
// CreateWithItems uses a transaction *and* atomically decrements product stock
// — that policy lives here (close to the SQL) so the service stays declarative
// about the business rule ("create order, then deduct stock"), not the
// mechanics ("BEGIN; UPDATE products SET stock = stock - $1 ...").
type OrderRepository interface {
	CreateWithItems(ctx context.Context, order *domain.Order) error
	FindByID(ctx context.Context, id uint64) (*domain.Order, error)
}

type gormOrderRepository struct {
	db *gorm.DB
}

func NewGormOrderRepository(db *gorm.DB) OrderRepository {
	return &gormOrderRepository{db: db}
}

func (r *gormOrderRepository) CreateWithItems(ctx context.Context, order *domain.Order) error {
	return r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		for i := range order.Items {
			item := &order.Items[i]

			// Conditional UPDATE: only decrement when there is enough stock.
			// Using a single SQL statement avoids a read-then-write race
			// condition between concurrent orders for the same product.
			res := tx.Model(&domain.Product{}).
				Where("id = ? AND stock >= ?", item.ProductID, item.Quantity).
				UpdateColumn("stock", gorm.Expr("stock - ?", item.Quantity))
			if res.Error != nil {
				return apperr.Wrap(apperr.KindInternal, "decrement stock", res.Error)
			}
			if res.RowsAffected == 0 {
				return apperr.New(apperr.KindConflict, "insufficient stock")
			}
		}

		if err := tx.Create(order).Error; err != nil {
			return apperr.Wrap(apperr.KindInternal, "create order", err)
		}
		return nil
	})
}

func (r *gormOrderRepository) FindByID(ctx context.Context, id uint64) (*domain.Order, error) {
	var o domain.Order
	err := r.db.WithContext(ctx).Preload("Items").First(&o, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.KindNotFound, "order not found")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "find order", err)
	}
	return &o, nil
}
