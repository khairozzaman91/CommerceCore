package service

import "Ecommerce/dto"

func (s *productService) GetProductByID(id uint) (*dto.ProductResponse, error) {
	product, err := s.repo.GetByID(id)
	if err != nil {
		return nil, err
	}

	imageURL := ""
	if product.ImageURL != nil {
		imageURL = *product.ImageURL
	}

	response := &dto.ProductResponse{
		ID:          product.ID,
		Name:        product.Name,
		Description: product.Description,
		Price:       product.Price,
		ImageURL:    imageURL,
	}

	return response, nil
}
