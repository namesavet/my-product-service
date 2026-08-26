package service

import (
	"context"
	"testing"

	"my-product-service/domain"
)


func TestCreateProduct_Success(t *testing.T) {
	repo := newFakeRepository()
	svc := NewProductService(repo)

	product, err := svc.CreateProduct(context.Background(), domain.Product{
		Name:  "Coffee",
		Price: 100,
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	if product.ID == "" {
		t.Error("expected product to have an ID after create")
	}
}

func TestCreateProduct_InvalidInput_DoesNotSaveToRepo(t *testing.T) {
	repo := newFakeRepository()
	svc := NewProductService(repo)

	_, err := svc.CreateProduct(context.Background(), domain.Product{
		Name:  "", //  name = invalid
		Price: 100,
	})

	if err != domain.ErrNameRequired {
		t.Fatalf("expected ErrNameRequired, got %v", err)
	}
	if len(repo.data) != 0 {
		t.Error("repo should not save anything when validation fails")
	}
}

func TestPatchProduct_OnlySentFieldChanges(t *testing.T) {
	repo := newFakeRepository()
	repo.data["p1"] = domain.Product{ID: "p1", Name: "Old name", Price: 50}
	svc := NewProductService(repo)

	// only have name the price should not change
	err := svc.PatchProduct(context.Background(), "p1", map[string]interface{}{
		"name": "New name",
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated := repo.data["p1"]
	if updated.Name != "New name" {
		t.Errorf("expected name to be updated, got %s", updated.Name)
	}
	if updated.Price != 50 {
		t.Errorf("expected price to stay 50, got %v (should not change if not sent)", updated.Price)
	}
}

func TestPatchProduct_NullClearsDescription(t *testing.T) {
	desc := "original description"
	repo := newFakeRepository()
	repo.data["p1"] = domain.Product{ID: "p1", Name: "Coffee", Description: &desc, Price: 50}
	svc := NewProductService(repo)

	err := svc.PatchProduct(context.Background(), "p1", map[string]interface{}{
		"description": nil, // description = null  
	})

	if err != nil {
		t.Fatalf("expected no error, got %v", err)
	}
	updated := repo.data["p1"]
	if updated.Description != nil {
		t.Error("expected description to be cleared (nil)")
	}
}

func TestPatchProduct_ProductNotFound(t *testing.T) {
	repo := newFakeRepository()
	svc := NewProductService(repo)

	err := svc.PatchProduct(context.Background(), "not-exist", map[string]interface{}{
		"name": "New name",
	})

	if err != domain.ErrProductNotFound {
		t.Fatalf("expected ErrProductNotFound, got %v", err)
	}
}

func TestPatchProduct_ResultInvalid_RejectsUpdate(t *testing.T) {
	repo := newFakeRepository()
	repo.data["p1"] = domain.Product{ID: "p1", Name: "Coffee", Price: 50}
	svc := NewProductService(repo)

	// sale_price 100  , price 50  will invalid
	err := svc.PatchProduct(context.Background(), "p1", map[string]interface{}{
		"sale_price": 100.0,
	})

	if err != domain.ErrSalePriceTooHigh {
		t.Fatalf("expected ErrSalePriceTooHigh, got %v", err)
	}
}
