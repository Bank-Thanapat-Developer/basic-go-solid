package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/service"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

// ---------------------------------------------------------------------------
// testify/mock implementations of the repo interfaces.
// These exist ONLY because the service depends on interfaces — that single
// design decision (DIP) is what makes this whole test file possible.
// ---------------------------------------------------------------------------

type mockProductRepo struct{ mock.Mock }

func (m *mockProductRepo) Create(ctx context.Context, p *domain.Product) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProductRepo) FindByID(ctx context.Context, id uint64) (*domain.Product, error) {
	args := m.Called(ctx, id)
	if p := args.Get(0); p != nil {
		return p.(*domain.Product), args.Error(1)
	}
	return nil, args.Error(1)
}
func (m *mockProductRepo) List(ctx context.Context) ([]domain.Product, error) {
	args := m.Called(ctx)
	return args.Get(0).([]domain.Product), args.Error(1)
}
func (m *mockProductRepo) Update(ctx context.Context, p *domain.Product) error {
	return m.Called(ctx, p).Error(0)
}
func (m *mockProductRepo) Delete(ctx context.Context, id uint64) error {
	return m.Called(ctx, id).Error(0)
}

type mockOrderRepo struct{ mock.Mock }

func (m *mockOrderRepo) CreateWithItems(ctx context.Context, o *domain.Order) error {
	return m.Called(ctx, o).Error(0)
}
func (m *mockOrderRepo) FindByID(ctx context.Context, id uint64) (*domain.Order, error) {
	args := m.Called(ctx, id)
	if o := args.Get(0); o != nil {
		return o.(*domain.Order), args.Error(1)
	}
	return nil, args.Error(1)
}

// ---------------------------------------------------------------------------
// Tests
// ---------------------------------------------------------------------------

func TestOrderService_Create_Success(t *testing.T) {
	ctx := context.Background()
	productRepo := new(mockProductRepo)
	orderRepo := new(mockOrderRepo)

	productRepo.On("FindByID", ctx, uint64(1)).
		Return(&domain.Product{ID: 1, Name: "Coffee", Price: 80, Stock: 10}, nil)
	productRepo.On("FindByID", ctx, uint64(2)).
		Return(&domain.Product{ID: 2, Name: "Cake", Price: 120, Stock: 5}, nil)

	orderRepo.On("CreateWithItems", ctx, mock.AnythingOfType("*domain.Order")).
		Run(func(args mock.Arguments) {
			o := args.Get(1).(*domain.Order)
			o.ID = 42
		}).
		Return(nil)

	svc := service.NewOrderService(orderRepo, productRepo)
	got, err := svc.Create(ctx, dto.CreateOrderRequest{
		UserID: 1,
		Items: []dto.CreateOrderItemRequest{
			{ProductID: 1, Quantity: 2},
			{ProductID: 2, Quantity: 1},
		},
	})

	require.NoError(t, err)
	assert.Equal(t, uint64(42), got.ID)
	assert.Equal(t, domain.OrderStatusConfirmed, got.Status)
	assert.InDelta(t, 80*2+120*1, got.TotalAmount, 0.001)
	assert.Len(t, got.Items, 2)
	assert.InDelta(t, 160.0, got.Items[0].Subtotal, 0.001)

	productRepo.AssertExpectations(t)
	orderRepo.AssertExpectations(t)
}

func TestOrderService_Create_InsufficientStock(t *testing.T) {
	ctx := context.Background()
	productRepo := new(mockProductRepo)
	orderRepo := new(mockOrderRepo)

	productRepo.On("FindByID", ctx, uint64(1)).
		Return(&domain.Product{ID: 1, Name: "Coffee", Price: 80, Stock: 1}, nil)

	svc := service.NewOrderService(orderRepo, productRepo)
	_, err := svc.Create(ctx, dto.CreateOrderRequest{
		UserID: 1,
		Items:  []dto.CreateOrderItemRequest{{ProductID: 1, Quantity: 5}},
	})

	require.Error(t, err)
	assert.Equal(t, apperr.KindConflict, apperr.KindOf(err))

	orderRepo.AssertNotCalled(t, "CreateWithItems", mock.Anything, mock.Anything)
	productRepo.AssertExpectations(t)
}

func TestOrderService_Create_ProductNotFound(t *testing.T) {
	ctx := context.Background()
	productRepo := new(mockProductRepo)
	orderRepo := new(mockOrderRepo)

	productRepo.On("FindByID", ctx, uint64(99)).
		Return(nil, apperr.New(apperr.KindNotFound, "product not found"))

	svc := service.NewOrderService(orderRepo, productRepo)
	_, err := svc.Create(ctx, dto.CreateOrderRequest{
		UserID: 1,
		Items:  []dto.CreateOrderItemRequest{{ProductID: 99, Quantity: 1}},
	})

	require.Error(t, err)
	assert.Equal(t, apperr.KindNotFound, apperr.KindOf(err))
}

func TestOrderService_Create_EmptyItems(t *testing.T) {
	svc := service.NewOrderService(new(mockOrderRepo), new(mockProductRepo))
	_, err := svc.Create(context.Background(), dto.CreateOrderRequest{UserID: 1})
	require.Error(t, err)
	assert.Equal(t, apperr.KindValidation, apperr.KindOf(err))
}
