// Package repository contains data-access interfaces (ports) AND their GORM
// implementations (adapters). The service layer depends only on the
// interfaces — never on the GORM types — which gives us:
//
//   - DIP: high-level services do not depend on a concrete DB driver.
//   - ISP: each interface is small and use-case focused.
//   - LSP: any struct implementing the interface (real GORM repo, an
//     in-memory fake, a mock) must be substitutable in the service.
package repository

import (
	"context"
	"errors"

	"gorm.io/gorm"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

// ProductRepository is the port the service depends on.
// Keep it intentionally small — only what the product use cases actually need.
type ProductRepository interface {
	Create(ctx context.Context, p *domain.Product) error
	FindByID(ctx context.Context, id uint64) (*domain.Product, error)
	List(ctx context.Context) ([]domain.Product, error)
	Update(ctx context.Context, p *domain.Product) error
	Delete(ctx context.Context, id uint64) error
}

// gormProductRepository is the GORM adapter. The service never sees this type
// directly — it is constructed in main.go and passed as a ProductRepository.
type gormProductRepository struct {
	db *gorm.DB
}

func NewGormProductRepository(db *gorm.DB) ProductRepository {
	return &gormProductRepository{db: db}
}

func (r *gormProductRepository) Create(ctx context.Context, p *domain.Product) error {
	if err := r.db.WithContext(ctx).Create(p).Error; err != nil {
		return apperr.Wrap(apperr.KindInternal, "create product", err)
	}
	return nil
}

func (r *gormProductRepository) FindByID(ctx context.Context, id uint64) (*domain.Product, error) {
	var p domain.Product
	err := r.db.WithContext(ctx).First(&p, id).Error
	if errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, apperr.New(apperr.KindNotFound, "product not found")
	}
	if err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "find product", err)
	}
	return &p, nil
}

func (r *gormProductRepository) List(ctx context.Context) ([]domain.Product, error) {
	var products []domain.Product
	if err := r.db.WithContext(ctx).Order("id DESC").Find(&products).Error; err != nil {
		return nil, apperr.Wrap(apperr.KindInternal, "list products", err)
	}
	return products, nil
}

func (r *gormProductRepository) Update(ctx context.Context, p *domain.Product) error {
	res := r.db.WithContext(ctx).Save(p)
	if res.Error != nil {
		return apperr.Wrap(apperr.KindInternal, "update product", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperr.New(apperr.KindNotFound, "product not found")
	}
	return nil
}

func (r *gormProductRepository) Delete(ctx context.Context, id uint64) error {
	res := r.db.WithContext(ctx).Delete(&domain.Product{}, id)
	if res.Error != nil {
		return apperr.Wrap(apperr.KindInternal, "delete product", res.Error)
	}
	if res.RowsAffected == 0 {
		return apperr.New(apperr.KindNotFound, "product not found")
	}
	return nil
}
