package service

import (
	"context"

	"my-product-service/domain"
)

type testRepository struct {
	data      map[string]domain.Product
	createErr error
	getErr    error
	updateErr error
}

func newFakeRepository() *testRepository {
	return &testRepository{data: make(map[string]domain.Product)}
}

func (f *testRepository) Create(ctx context.Context, p domain.Product) (domain.Product, error) {
	if f.createErr != nil {
		return domain.Product{}, f.createErr
	}
	p.ID = "fake-id-1"
	f.data[p.ID] = p
	return p, nil
}

func (f *testRepository) GetByID(ctx context.Context, id string) (domain.Product, error) {
	if f.getErr != nil {
		return domain.Product{}, f.getErr
	}
	p, ok := f.data[id]
	if !ok {
		return domain.Product{}, domain.ErrProductNotFound
	}
	return p, nil
}

func (f *testRepository) Update(ctx context.Context, p domain.Product) error {
	if f.updateErr != nil {
		return f.updateErr
	}
	f.data[p.ID] = p
	return nil
}
