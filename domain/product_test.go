package domain

import "testing"

func TestValidate_ValidProduct(t *testing.T) {
	p := Product{Name: "Coffee", Price: 100}
	if err := p.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestValidate_EmptyName(t *testing.T) {
	p := Product{Name: "", Price: 100}
	if err := p.Validate(); err != ErrNameRequired {
		t.Errorf("expected ErrNameRequired, got %v", err)
	}
}

func TestValidate_NegativePrice(t *testing.T) {
	p := Product{Name: "Coffee", Price: -10}
	if err := p.Validate(); err != ErrPriceInvalid {
		t.Errorf("expected ErrPriceInvalid, got %v", err)
	}
}

func TestValidate_SalePriceHigherThanPrice(t *testing.T) {
	salePrice := 150.0
	p := Product{Name: "Coffee", Price: 100, SalePrice: &salePrice}
	if err := p.Validate(); err != ErrSalePriceTooHigh {
		t.Errorf("expected ErrSalePriceTooHigh, got %v", err)
	}
}

func TestValidate_ValidSalePrice(t *testing.T) {
	salePrice := 80.0
	p := Product{Name: "Coffee", Price: 100, SalePrice: &salePrice}
	if err := p.Validate(); err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
