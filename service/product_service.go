package service

import (
	"context"

	"my-product-service/domain"
)

type ProductRepository interface {
	Create(ctx context.Context, p domain.Product) (domain.Product, error)
	GetByID(ctx context.Context, id string) (domain.Product, error)
	Update(ctx context.Context, p domain.Product) error
}

type ProductService struct {
	repo ProductRepository
}

func NewProductService(repo ProductRepository) *ProductService {
	return &ProductService{repo: repo}
}

func (s *ProductService) CreateProduct(ctx context.Context, p domain.Product) (domain.Product, error) {
	if err := p.Validate(); err != nil {
		return domain.Product{}, err
	}
	return s.repo.Create(ctx, p)
}

func (s *ProductService) PatchProduct(ctx context.Context, id string, fields map[string]interface{}) error {
	existing, err := s.repo.GetByID(ctx, id)
	if err != nil {
		return err
	}

	if v, ok := fields["name"]; ok {
		existing.Name = v.(string)
	}
	if v, ok := fields["description"]; ok {
		if v == nil {
			existing.Description = nil
		} else {
			str := v.(string)
			existing.Description = &str
		}
	}
	if v, ok := fields["price"]; ok {
		existing.Price = v.(float64)
	}
	if v, ok := fields["sale_price"]; ok {
		if v == nil {
			existing.SalePrice = nil
		} else {
			num := v.(float64)
			existing.SalePrice = &num
		}
	}

	if err := existing.Validate(); err != nil {
		return err
	}

	return s.repo.Update(ctx, existing)
}
