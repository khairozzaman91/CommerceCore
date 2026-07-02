package product

import (
	"net/http"

	service "Ecommerce/service/product"
)

type ProductHandler interface {
	CreateProduct(w http.ResponseWriter, r *http.Request)
	GetAllProducts(w http.ResponseWriter, r *http.Request)
	GetProductByID(w http.ResponseWriter, r *http.Request)
	UpdateProduct(w http.ResponseWriter, r *http.Request)
	DeleteProduct(w http.ResponseWriter, r *http.Request)
}


type productHandler struct {
	service service.ProductService
}


func NewProductHandler(service service.ProductService) ProductHandler {
	return &productHandler{
		service: service,
	}
}
