package domain

import "errors"


type Product struct {
	ID          string
	Name        string
	Description *string
	Price       float64
	SalePrice   *float64
}

var (
	ErrNameRequired      = errors.New("NAME_REQUIRED")
	ErrPriceInvalid      = errors.New("PRICE_INVALID")
	ErrSalePriceInvalid  = errors.New("SALE_PRICE_INVALID")
	ErrSalePriceTooHigh  = errors.New("SALE_PRICE_TOO_HIGH")
	ErrProductNotFound   = errors.New("PRODUCT_NOT_FOUND")
)


func (p Product) Validate() error {
	if p.Name == "" {
		return ErrNameRequired
	}
	if p.Price < 0 {
		return ErrPriceInvalid
	}
	if p.SalePrice != nil {
		if *p.SalePrice < 0 {
			return ErrSalePriceInvalid
		}
		if *p.SalePrice > p.Price {
			return ErrSalePriceTooHigh
		}
	}
	return nil
}
