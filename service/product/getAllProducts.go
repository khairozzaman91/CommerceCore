package service

import "Ecommerce/dto"

func (s *productService) GetAllProducts(page, limit int) (*dto.ProductListResponse, error) {
	products, total, err := s.repo.GetAll(page, limit)
	if err != nil {
		return nil, err
	}

	var responses []dto.ProductResponse
	for _, p := range products {
		imageURL := ""
		if p.ImageURL != nil {
			imageURL = *p.ImageURL
		}

		responses = append(responses, dto.ProductResponse{
			ID:          p.ID,
			Name:        p.Name,
			Description: p.Description,
			Price:       p.Price,
			ImageURL:    imageURL,
		})
	}

	return &dto.ProductListResponse{
		Products: responses,
		Total:    total,
		Page:     page,
		Limit:    limit,
	}, nil
}
