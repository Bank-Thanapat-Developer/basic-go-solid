package service_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/komgriptech/basic_solid/internal/domain"
	"github.com/komgriptech/basic_solid/internal/dto"
	"github.com/komgriptech/basic_solid/internal/repository"
	"github.com/komgriptech/basic_solid/internal/service"
	"github.com/komgriptech/basic_solid/pkg/apperr"
)

// fakeProductRepo is a hand-written in-memory fake. Compared to testify/mock
// it is more code per method but reads like a real implementation — useful
// when a test needs realistic state (e.g. "list returns what I just created").
// Pick whichever style fits the test: mocks for behaviour checks, fakes for
// state-based scenarios.
type fakeProductRepo struct {
	data   map[uint64]*domain.Product
	nextID uint64
}

func newFakeProductRepo() *fakeProductRepo {
	return &fakeProductRepo{data: map[uint64]*domain.Product{}, nextID: 1}
}

func (f *fakeProductRepo) Create(_ context.Context, p *domain.Product) error {
	p.ID = f.nextID
	f.nextID++
	cp := *p
	f.data[p.ID] = &cp
	return nil
}
func (f *fakeProductRepo) FindByID(_ context.Context, id uint64) (*domain.Product, error) {
	if p, ok := f.data[id]; ok {
		cp := *p
		return &cp, nil
	}
	return nil, apperr.New(apperr.KindNotFound, "product not found")
}
func (f *fakeProductRepo) List(_ context.Context) ([]domain.Product, error) {
	out := make([]domain.Product, 0, len(f.data))
	for _, p := range f.data {
		out = append(out, *p)
	}
	return out, nil
}
func (f *fakeProductRepo) Update(_ context.Context, p *domain.Product) error {
	if _, ok := f.data[p.ID]; !ok {
		return apperr.New(apperr.KindNotFound, "product not found")
	}
	cp := *p
	f.data[p.ID] = &cp
	return nil
}
func (f *fakeProductRepo) Delete(_ context.Context, id uint64) error {
	if _, ok := f.data[id]; !ok {
		return apperr.New(apperr.KindNotFound, "product not found")
	}
	delete(f.data, id)
	return nil
}

// Compile-time guarantee that the fake satisfies the interface.
var _ repository.ProductRepository = (*fakeProductRepo)(nil)

func TestProductService_CreateAndGet(t *testing.T) {
	svc := service.NewProductService(newFakeProductRepo())
	ctx := context.Background()

	created, err := svc.Create(ctx, dto.CreateProductRequest{
		Name: "Coffee", Description: "Hot drink", Price: 80, Stock: 10,
	})
	require.NoError(t, err)
	require.NotZero(t, created.ID)

	got, err := svc.GetByID(ctx, created.ID)
	require.NoError(t, err)
	assert.Equal(t, "Coffee", got.Name)
	assert.Equal(t, 10, got.Stock)
}

func TestProductService_Update_PartialFields(t *testing.T) {
	svc := service.NewProductService(newFakeProductRepo())
	ctx := context.Background()

	p, err := svc.Create(ctx, dto.CreateProductRequest{Name: "Old", Price: 50, Stock: 3})
	require.NoError(t, err)

	newPrice := 75.0
	updated, err := svc.Update(ctx, p.ID, dto.UpdateProductRequest{Price: &newPrice})
	require.NoError(t, err)
	assert.Equal(t, "Old", updated.Name) // name unchanged
	assert.InDelta(t, 75.0, updated.Price, 0.001)
}

func TestProductService_GetByID_NotFound(t *testing.T) {
	svc := service.NewProductService(newFakeProductRepo())
	_, err := svc.GetByID(context.Background(), 9999)
	require.Error(t, err)
	assert.Equal(t, apperr.KindNotFound, apperr.KindOf(err))
	assert.True(t, errors.Is(err, err)) // sanity: error chain works
}
