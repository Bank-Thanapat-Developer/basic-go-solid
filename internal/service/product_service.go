// Package service holds business use cases. Services orchestrate domain
// entities and repositories but contain NO HTTP / Fiber / GORM imports
// — that purity is what lets us unit-test them with mocks (see
// order_service_test.go) and what makes them substitutable.
package service

import (
	"context"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/repository"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

type ProductService interface {
	Create(ctx context.Context, req dto.CreateProductRequest) (*domain.Product, error)
	GetByID(ctx context.Context, id uint64) (*domain.Product, error)
	List(ctx context.Context) ([]domain.Product, error)
	Update(ctx context.Context, id uint64, req dto.UpdateProductRequest) (*domain.Product, error)
	Delete(ctx context.Context, id uint64) error
}

type productService struct {
	repo repository.ProductRepository
}

// NewProductService takes the repo as an interface (DIP) so production wires
// the GORM repo and tests can wire a mock without changing this file.
func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}

func (s *productService) Create(ctx context.Context, req dto.CreateProductRequest) (*domain.Product, error) {
	p := &domain.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		Stock:       req.Stock,
	}
	if err := s.repo.Create(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *productService) GetByID(ctx context.Context, id uint64) (*domain.Product, error) {
	return s.repo.FindByID(ctx, id)
}

func (s *productService) List(ctx context.Context) ([]domain.Product, error) {
	return s.repo.List(ctx)
}

func (s *productService) Update(ctx context.Context, id uint64, req dto.UpdateProductRequest) (*domain.Product, error) {
	p, err := s.repo.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}

	if req.Name != nil {
		p.Name = *req.Name
	}
	if req.Description != nil {
		p.Description = *req.Description
	}
	if req.Price != nil {
		p.Price = *req.Price
	}
	if req.Stock != nil {
		if *req.Stock < 0 {
			return nil, apperr.New(apperr.KindValidation, "stock must be >= 0")
		}
		p.Stock = *req.Stock
	}

	if err := s.repo.Update(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (s *productService) Delete(ctx context.Context, id uint64) error {
	return s.repo.Delete(ctx, id)
}
