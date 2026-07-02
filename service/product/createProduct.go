package service

import (
	domain "Ecommerce/domain/product"
	"Ecommerce/dto"
)

func (s *productService) CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error) {
	product := &domain.Product{
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    &req.ImageURL,
	}

	if err := s.repo.Create(product); err != nil {
		return nil, err
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		ImageURL:    req.ImageURL,
	}

	return response, nil
}
