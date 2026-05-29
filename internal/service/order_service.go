package service

import (
	"context"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/repository"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

type OrderService interface {
	Create(ctx context.Context, req dto.CreateOrderRequest) (*domain.Order, error)
	GetByID(ctx context.Context, id uint64) (*domain.Order, error)
}

type orderService struct {
	orderRepo   repository.OrderRepository
	productRepo repository.ProductRepository
}

func NewOrderService(orderRepo repository.OrderRepository, productRepo repository.ProductRepository) OrderService {
	return &orderService{orderRepo: orderRepo, productRepo: productRepo}
}

// Create implements the "place order" use case:
//
//  1. resolve each product (price + stock check)
//  2. build the order with snapshotted unit prices and subtotals
//  3. hand the assembled order to the repo, which decrements stock and
//     persists everything in a single transaction
//
// Note: the *final* race-safe stock check happens in the repository's
// conditional UPDATE. The early check here gives a fast, friendly 4xx for
// the common "not enough stock" case before we open a transaction.
func (s *orderService) Create(ctx context.Context, req dto.CreateOrderRequest) (*domain.Order, error) {
	if len(req.Items) == 0 {
		return nil, apperr.New(apperr.KindValidation, "order must contain at least one item")
	}

	order := &domain.Order{
		UserID: req.UserID,
		Status: domain.OrderStatusConfirmed,
		Items:  make([]domain.OrderItem, 0, len(req.Items)),
	}

	var total float64
	for _, it := range req.Items {
		product, err := s.productRepo.FindByID(ctx, it.ProductID)
		if err != nil {
			return nil, err
		}
		if !product.HasEnoughStock(it.Quantity) {
			return nil, apperr.New(apperr.KindConflict, "insufficient stock for product "+product.Name)
		}

		subtotal := product.Price * float64(it.Quantity)
		order.Items = append(order.Items, domain.OrderItem{
			ProductID: product.ID,
			Quantity:  it.Quantity,
			UnitPrice: product.Price,
			Subtotal:  subtotal,
		})
		total += subtotal
	}
	order.TotalAmount = total

	if err := s.orderRepo.CreateWithItems(ctx, order); err != nil {
		return nil, err
	}
	return order, nil
}

func (s *orderService) GetByID(ctx context.Context, id uint64) (*domain.Order, error) {
	return s.orderRepo.FindByID(ctx, id)
}
