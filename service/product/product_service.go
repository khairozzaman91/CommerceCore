package service

import (
	"Ecommerce/dto"
	repository "Ecommerce/repository/product"
)

type ProductService interface {
	CreateProduct(req *dto.CreateProductRequest) (*dto.ProductResponse, error)
	GetAllProducts(page, limit int) (*dto.ProductListResponse, error)
	GetProductByID(id uint) (*dto.ProductResponse, error)
	UpdateProduct(id uint, req *dto.UpdateProductRequest) (*dto.ProductResponse, error)
	DeleteProduct(id uint) error
}

type productService struct {
	repo repository.ProductRepository
}

func NewProductService(repo repository.ProductRepository) ProductService {
	return &productService{repo: repo}
}
