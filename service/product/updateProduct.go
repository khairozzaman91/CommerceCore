package service

import (
	domain "Ecommerce/domain/product"
	"Ecommerce/dto"
)

func (s *productService) UpdateProduct(id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error) {
	product := &domain.Product{
		ID:          id,
		Name:        req.Name,
		Description: req.Description,
		Price:       req.Price,
		ImageURL:    &req.ImageURL,
	}

	if err := s.repo.Update(product); err != nil {
		return nil, err
	}

	imageURL := ""
	if product.ImageURL != nil {
		imageURL = *product.ImageURL
	}

	return &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		ImageURL:    imageURL,
	}, nil
}
